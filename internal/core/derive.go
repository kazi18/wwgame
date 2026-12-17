package core

import (
	"math"
	"slices"
)

// 派生数值（spec 3.5）：每次读取时实时计算，不缓存进 GameState。

// DogDerived 一只狗的派生数值。
type DogDerived struct {
	DogID         uint32  `json:"dogId"`
	AvgStar       float64 `json:"avgStar"`
	SkillCoef     float64 `json:"skillCoef"`
	P             float64 `json:"p"` // 当前人气 p0 × m
	Attr          float64 `json:"attr"`
	ExpectedWage  float64 `json:"expectedWage"`
	WeeksEmployed int32   `json:"weeksEmployed"`
	// ServeTime[i] = 做 AllDrinks[i] 的出品分钟；不会做的为 0。
	ServeTime   [DrinkCount]float64 `json:"serveTime"`
	WeekRevenue float64             `json:"weekRevenue"` // 个人看板：本周出品营收
	// Efficiency = 本周营收 ÷ contractWage；contractWage = 0 时 HasEfficiency = false（界面显示 "—"）。
	Efficiency    float64 `json:"efficiency"`
	HasEfficiency bool    `json:"hasEfficiency"`
	EfficiencyLow bool    `json:"efficiencyLow"` // 人效比 < ui.effWarn，界面标红
	DailyCups     int32   `json:"dailyCups"`     // v2.4 / S8-b：每日杯数上限技能特性（关闭时为 0）
}

// PayrollEntry 是发薪日一只狗的应发周薪（已乘经营危机的 wage 系数）。
type PayrollEntry struct {
	DogID uint32  `json:"dogId"`
	Wage  float64 `json:"wage"`
}

// PenaltyEntry 是放走一只狗时可获得的违约金（v2.8）。
type PenaltyEntry struct {
	DogID  uint32  `json:"dogId"`
	Amount float64 `json:"amount"`
}

// Derived 界面需要的派生数值。Dogs 按 DogID 升序；Applicants / Cards 与 GameState 中的顺序一一对应，
// 按在职 0 周计算（简历卡、名片夹显示的期望周薪，ASSUMPTIONS A70）。
type Derived struct {
	Dogs            []DogDerived   `json:"dogs"`
	Applicants      []DogDerived   `json:"applicants"`
	Cards           []DogDerived   `json:"cards"`
	ShiftCount      int32          `json:"shiftCount"`      // 当班（上班且未请假的）狗数
	ShiftAttrSum    float64        `json:"shiftAttrSum"`    // 当班狗的 Σattr
	TrafficMul      float64        `json:"trafficMul"`      // 当前全部客流乘数之积（含缩短营业）
	ExpectedTraffic float64        `json:"expectedTraffic"` // 3.6 的期望日客流 expected
	Payroll         []PayrollEntry `json:"payroll"`         // 发薪日明细（按 Dogs 顺序）
	PayrollTotal    float64        `json:"payrollTotal"`    // 发薪日合计
	PoachPenalty    []PenaltyEntry `json:"poachPenalty"`    // 放走每只狗的违约金（正式流程展示用）
}

// Derive 计算界面需要的全部派生数值。
func Derive(s *GameState, c *Config) Derived {
	shift := shiftCount(s)
	out := Derived{ShiftCount: shift, TrafficMul: trafficMul(s, c)}
	for i := range s.Dogs {
		d := &s.Dogs[i]
		dd := deriveDog(s, d, weeksEmployed(s, d), shift, c)
		dd.WeekRevenue = d.Week.Revenue
		if d.ContractWage > 0 {
			dd.HasEfficiency = true
			dd.Efficiency = d.Week.Revenue / d.ContractWage
			dd.EfficiencyLow = dd.Efficiency < c.UI.EffWarn
		}
		out.Dogs = append(out.Dogs, dd)
		if onShift(s, d) {
			out.ShiftAttrSum += dd.Attr
		}
	}
	slices.SortStableFunc(out.Dogs, func(a, b DogDerived) int {
		switch {
		case a.DogID < b.DogID:
			return -1
		case a.DogID > b.DogID:
			return 1
		}
		return 0
	})
	for i := range s.Applicants {
		out.Applicants = append(out.Applicants, deriveDog(s, &s.Applicants[i].Dog, 0, shift, c))
	}
	for i := range s.Cards {
		out.Cards = append(out.Cards, deriveDog(s, &s.Cards[i].Dog, 0, shift, c))
	}
	out.ExpectedTraffic = expectedTraffic(out.ShiftAttrSum, out.TrafficMul, c)
	wageMul := 1.0
	if s.CrisisWeeksLeft > 0 {
		wageMul = c.Balance.CrisisWageMul
	}
	for i := range s.Dogs {
		w := s.Dogs[i].ContractWage * wageMul
		out.Payroll = append(out.Payroll, PayrollEntry{DogID: s.Dogs[i].ID, Wage: w})
		out.PayrollTotal += w
		out.PoachPenalty = append(out.PoachPenalty, PenaltyEntry{
			DogID: s.Dogs[i].ID, Amount: s.Dogs[i].ContractWage * c.Balance.PoachPenaltyWeeks,
		})
	}
	return out
}

func deriveDog(s *GameState, d *Dog, weeks int32, shift int32, c *Config) DogDerived {
	avg := avgStar(d)
	dd := DogDerived{
		DogID:         d.ID,
		AvgStar:       avg,
		SkillCoef:     skillCoef(avg, c),
		P:             popularity(s, d.Breed, c),
		Attr:          attr(s, d, shift, c),
		ExpectedWage:  expectedWage(s, d, weeks, c),
		WeeksEmployed: weeks,
		DailyCups:     DailyCups(d, c),
	}
	for i, drink := range AllDrinks {
		dd.ServeTime[i] = serveTime(s, d, drink, c)
	}
	return dd
}

// DailyCups 是 v2.4 / S8-b 的「每日杯数上限」技能特性（spec 3.6、5.3）：
// 关闭时返回 0，调用方沿用 3.6 的 ceil(customers × capRatio)；开启时按该狗最高星级
// 查 balance.dailyCupsByStar（1★ 至少 3 杯、满级 10 杯）。不写进 Dog 结构，只做派生。
func DailyCups(d *Dog, c *Config) int32 {
	b := &c.Balance
	if !b.DailyCupsEnabled || len(b.DailyCupsByStar) == 0 {
		return 0
	}
	star := int32(0)
	for i := range d.Stars {
		if d.Stars[i] > star {
			star = d.Stars[i]
		}
	}
	if star <= 0 {
		star = 1
	}
	idx := star - 1
	if int(idx) >= len(b.DailyCupsByStar) {
		idx = int32(len(b.DailyCupsByStar) - 1)
	}
	return b.DailyCupsByStar[idx]
}

// onShift：当班 = 排了班、未请假、不在调查中、已到上班日（3.6、3.9；ASSUMPTIONS A76）。
func onShift(s *GameState, d *Dog) bool {
	return d.OnShift && canWork(s, d)
}

// canWork：今天能上班（未请假、不在调查中、已到上班日）。
func canWork(s *GameState, d *Dog) bool {
	return !d.OnLeave && !d.Investigating && d.StartsDay <= s.Day
}

func shiftCount(s *GameState) int32 {
	var n int32
	for i := range s.Dogs {
		if onShift(s, &s.Dogs[i]) {
			n++
		}
	}
	return n
}

// weeksEmployed = week − hiredWeek，不小于 0（3.2）。
func weeksEmployed(s *GameState, d *Dog) int32 {
	if w := s.Week - d.HiredWeek; w > 0 {
		return w
	}
	return 0
}

// avgStar = 会做饮品的星级均值；一款都不会时按 1★（ASSUMPTIONS A67）。
func avgStar(d *Dog) float64 {
	n, sum := 0, 0.0
	for _, drink := range d.Drinks {
		if i := DrinkIndex(drink); i >= 0 {
			sum += float64(d.Stars[i])
			n++
		}
	}
	if n == 0 {
		return 1
	}
	return sum / float64(n)
}

// skillCoef = 1 + skillStep × (avgStar − 1)。
func skillCoef(avg float64, c *Config) float64 {
	return 1 + c.Balance.SkillStep*(avg-1)
}

// popularity = p0 × m[breed]。
func popularity(s *GameState, b Breed, c *Config) float64 {
	def, ok := findBreed(c, b)
	if !ok {
		return 0
	}
	return def.P0 * breedM(s, b)
}

// attr = p0 × m × c[trait] × skillCoef × Π(attrMods)（3.5）。
// attrMods：品种特点 attrMul（柯基 1.15）；狗身上的 AttrMods（走红等事件）；阴险狗单独上班 slySoloAttrMul（A68）。
func attr(s *GameState, d *Dog, shift int32, c *Config) float64 {
	breed, ok := findBreed(c, d.Breed)
	trait, ok2 := findTrait(c, d.Trait)
	if !ok || !ok2 {
		return 0
	}
	a := breed.P0 * breedM(s, d.Breed) * trait.C * skillCoef(avgStar(d), c) * breed.Perk.AttrMul
	for _, m := range d.AttrMods {
		a *= m.Mul
	}
	if d.Trait == TraitSly && onShift(s, d) && shift == 1 {
		a *= c.Balance.SlySoloAttrMul
	}
	return a
}

// expectedWage = B × sqrt(p / wageRefP) × s[trait] × (1 + wageStarStep × (avgStar − 1)) × slyRaise（3.5）。
// slyRaise = 阴险狗 (1 + slyRaiseRate) ^ floor(weeksEmployed / slyRaiseEvery)，整数次幂用循环乘。用真实性格计算。
func expectedWage(s *GameState, d *Dog, weeks int32, c *Config) float64 {
	breed, ok := findBreed(c, d.Breed)
	trait, ok2 := findTrait(c, d.Trait)
	b := &c.Balance
	if !ok || !ok2 || b.WageRefP <= 0 {
		return 0
	}
	p := breed.P0 * breedM(s, d.Breed)
	if p < 0 {
		p = 0
	}
	w := breed.BaseWage * math.Sqrt(p/b.WageRefP) * trait.S * (1 + b.WageStarStep*(avgStar(d)-1))
	if d.Trait == TraitSly && b.SlyRaiseEvery > 0 {
		for i := int32(0); i < weeks/b.SlyRaiseEvery; i++ {
			w *= 1 + b.SlyRaiseRate
		}
	}
	if s.Scripted.JailbreakDogID != 0 && d.ID == s.Scripted.JailbreakDogID {
		w *= b.JailbreakWageMul // 越狱狗的期望工资 ×0.4（3.12、A133）
	}
	return w
}

// serveTime(dog, d) = baseTime[d] × (1 − serveStarStep × (stars[d] − 1)) / speedMul（3.5）。不会做的饮品返回 0。
// speedMul = 性格 speedMul（劳模 1.2）× 品种 speedMul（柯基 0.9）× 品种按饮品（短毛腊肠）
//
//	× 心情 < lowMood 时 lowMoodSpeedMul × Π SpeedMods（松鼠等事件）。
func serveTime(s *GameState, d *Dog, drink Drink, c *Config) float64 {
	i := DrinkIndex(drink)
	def, ok := findDrink(c, drink)
	if i < 0 || !ok || !dogKnows(d, drink) {
		return 0
	}
	mul := speedMul(s, d, drink, c)
	if mul <= 0 {
		return 0
	}
	t := def.BaseTime * (1 - c.Balance.ServeStarStep*float64(d.Stars[i]-1)) / mul
	// v2.5 / S10-B（A237）：疲劳值 ≥ fatigueWarn 时出品时间 × fatigueSlowMul；
	// 默认路径 fatigueEnabled=false 且 Fatigue 恒 0，不触发。
	if c.Balance.FatigueEnabled && d.Fatigue >= c.Balance.FatigueWarn {
		t *= c.Balance.FatigueSlowMul
	}
	return t
}

func speedMul(s *GameState, d *Dog, drink Drink, c *Config) float64 {
	mul := 1.0
	if t, ok := findTrait(c, d.Trait); ok {
		mul *= t.Effects.SpeedMul
	}
	if b, ok := findBreed(c, d.Breed); ok {
		mul *= b.Perk.SpeedMul
		if v, ok := b.Perk.SpeedByDrink[drink]; ok {
			mul *= v
		}
	}
	if d.Mood < c.Balance.LowMood {
		mul *= c.Balance.LowMoodSpeedMul
	}
	for _, m := range d.SpeedMods {
		mul *= m.Mul
	}
	mul *= romanceSpeedMul(s, d, c) // 两只狗同班时 ×romanceSpeedMul（3.12、A131）
	return mul
}

// trafficMul = 当前生效的全部 trafficMul 效果相乘；经营危机期间（缩短营业）再 × shortHoursMul（3.6，A69）。
func trafficMul(s *GameState, c *Config) float64 {
	mul := 1.0
	for _, e := range s.Effects {
		if e.Type == effTrafficMul && effectActive(&e, s.Day) {
			mul *= e.Value
		}
	}
	if s.CrisisWeeksLeft > 0 {
		mul *= c.Balance.ShortHoursMul
	}
	return mul
}

// effectActive：已到生效日，且剩余天数 > 0 或为永久（permanentDays，如工会谈判的客流 ×1.1，A85）。
func effectActive(e *Effect, day int32) bool {
	return e.StartsDay <= day && (e.DaysLeft > 0 || e.DaysLeft == permanentDays)
}

// effectsMul 返回 typ 类效果中、目标覆盖饮品 d 的全部生效效果之积（demandMul / costMul，3.12）。
// Target：空 = 全部饮品；饮品 id；或 balance.drinkGroups 的组名（hot / milk）。
func effectsMul(s *GameState, typ string, d Drink, c *Config) float64 {
	mul := 1.0
	for i := range s.Effects {
		e := &s.Effects[i]
		if e.Type == typ && effectActive(e, s.Day) && targetsDrink(e.Target, d, c) {
			mul *= e.Value
		}
	}
	return mul
}

func targetsDrink(target string, d Drink, c *Config) bool {
	if target == "" || target == string(d) {
		return true
	}
	return slices.Contains(c.Balance.DrinkGroups[target], d)
}

// expectedTraffic = baseTraffic × DetPow(Σattr / refAttr, trafficElasticity) × trafficMul（3.6）。
func expectedTraffic(attrSum, mul float64, c *Config) float64 {
	b := &c.Balance
	if b.RefAttr <= 0 {
		return 0
	}
	return b.BaseTraffic * DetPow(attrSum/b.RefAttr, b.TrafficElasticity) * mul
}

const (
	effTrafficMul = "trafficMul"
	effDemandMul  = "demandMul"
	effCostMul    = "costMul"
	permanentDays = -1 // Effect.DaysLeft / Mod.DaysLeft = -1：永久，不递减
)
