package core

// 期望值模式（spec 3.14）：只用于和 Excel 对账。

// FixtureDog 夹具中的开局狗（6.2）。Star 为所会饮品的初始星级。
type FixtureDog struct {
	ID        uint32  `json:"id"`
	Name      string  `json:"name"`
	Breed     Breed   `json:"breed"`
	Trait     Trait   `json:"trait"`
	Shown     Shown   `json:"shown"`
	Drinks    []Drink `json:"drinks"`
	Star      int32   `json:"star"`
	Mood      int32   `json:"mood"`
	Loyalty   int32   `json:"loyalty"`
	HiredWeek int32   `json:"hiredWeek"`
}

// FixtureEffect 夹具排入的效果，字段同 3.12 的效果参数。
type FixtureEffect struct {
	Type     string  `json:"type"`
	Breed    Breed   `json:"breed,omitempty"`
	Value    float64 `json:"value"`
	Days     int32   `json:"days,omitempty"`
	HoldDays int32   `json:"holdDays,omitempty"`
}

// FixtureEvent 在第 Week 周第 1 天生效的效果。
type FixtureEvent struct {
	Week   int32         `json:"week"`
	Note   string        `json:"note"`
	Effect FixtureEffect `json:"effect"`
}

// ExpectedWeek 一周（或合计）的账。合计行的 Week、GoldEnd 为 0。
type ExpectedWeek struct {
	Week    int32   `json:"week,omitempty"`
	Revenue float64 `json:"revenue"`
	Cost    float64 `json:"cost"`
	Wages   float64 `json:"wages"`
	Net     float64 `json:"net"`
	GoldEnd float64 `json:"goldEnd,omitempty"`
}

// ExpectedReport 是 RunExpected 的输出，也是夹具里的期望值。百分比字段为百分数（23.9 = 23.9%）。
type ExpectedReport struct {
	Weeks        []ExpectedWeek `json:"weeks"`
	Total        ExpectedWeek   `json:"total"`
	NetMarginPct float64        `json:"netMarginPct"`
	WageRatioPct float64        `json:"wageRatioPct"`
}

// Fixture 对账夹具（tests/fixtures/excel_8w.json，6.2）。
type Fixture struct {
	Name         string         `json:"name"`
	Source       string         `json:"source"`
	Weeks        int32          `json:"weeks"`
	StartGold    float64        `json:"startGold"`
	BaseTraffic  float64        `json:"baseTraffic"`
	CalendarNews bool           `json:"calendarNews"`
	LockedDrinks []Drink        `json:"lockedDrinks"` // 始终不解锁的饮品（3.14；对账夹具为 coldbrew）
	AllOnShift   bool           `json:"allOnShift"`
	StartDogs    []FixtureDog   `json:"startDogs"`
	Schedule     []FixtureEvent `json:"schedule"`
	Tolerance    float64        `json:"tolerance"`
	Expected     ExpectedReport `json:"expected"`
}

const (
	percent       = 100
	fxBreedM      = "breedM"
	fxTrafficMul  = "trafficMul"
	expectedLabel = "expected"
)

// RunExpected 期望值模式（3.14）：不掷骰子、不触发随机事件、杯数可为小数。
// 与正常模式的差别只有 3.14 列出的几条，吸引力 / 期望工资 / 客流 / 客流乘数 / 新闻回落都复用正常模式的函数。
// 夹具不合法（未知效果类型、allOnShift = false、没有狗）时返回空报告（ASSUMPTIONS A105–A109）。
func RunExpected(c *Config, f Fixture) ExpectedReport {
	if !fixtureSupported(f) {
		return ExpectedReport{}
	}
	cc := *c // 只覆盖值类型字段，不修改正式配置
	cc.Balance.BaseTraffic = f.BaseTraffic
	cfg := &cc
	b := &cfg.Balance

	s := GameState{Gold: f.StartGold, BreedM: map[Breed]BreedNews{}, Effects: []Effect{}}
	initial := make([]int32, 0, len(f.StartDogs))
	for _, fd := range f.StartDogs {
		s.Dogs = append(s.Dogs, fixtureDog(fd))
		initial = append(initial, fd.Star)
	}
	cumCups := make([]float64, len(s.Dogs))

	var rep ExpectedReport
	for w := int32(1); w <= f.Weeks; w++ {
		s.Week = w
		s.Day = (w-1)*b.DaysPerWeek + 1
		// 星级 = 初始星级 + 截至上周的累计杯数达到的阈值个数，所有饮品同一星级
		for i := range s.Dogs {
			setAllStars(&s.Dogs[i], expectedStar(initial[i], cumCups[i], cfg))
		}
		for _, ev := range f.Schedule {
			if ev.Week == w {
				applyFixtureEffect(&s, ev.Effect, cfg)
			}
		}

		n := int32(len(s.Dogs))
		attrs := make([]float64, n)
		attrSum := 0.0
		for i := range s.Dogs {
			attrs[i] = attr(&s, &s.Dogs[i], n, cfg)
			attrSum += attrs[i]
		}
		weekCustomers := expectedTraffic(attrSum, trafficMul(&s, cfg), cfg) * float64(b.DaysPerWeek)
		price, cost := menuAverages(&s, f.LockedDrinks, cfg)
		cups := splitCups(weekCustomers, attrs, attrSum, cfg)

		wages := 0.0
		for i := range s.Dogs {
			wages += expectedWage(&s, &s.Dogs[i], weeksEmployed(&s, &s.Dogs[i]), cfg)
			cumCups[i] += cups[i]
		}
		week := ExpectedWeek{Week: w, Revenue: weekCustomers * price, Cost: weekCustomers * cost, Wages: wages}
		week.Net = week.Revenue - week.Cost - week.Wages
		s.Gold += week.Net
		week.GoldEnd = s.Gold
		rep.Weeks = append(rep.Weeks, week)
		rep.Total.Revenue += week.Revenue
		rep.Total.Cost += week.Cost
		rep.Total.Wages += week.Wages
		rep.Total.Net += week.Net

		endExpectedWeek(&s, cfg)
	}
	if rep.Total.Revenue > 0 {
		rep.NetMarginPct = rep.Total.Net / rep.Total.Revenue * percent
		rep.WageRatioPct = rep.Total.Wages / rep.Total.Revenue * percent
	}
	return rep
}

func fixtureSupported(f Fixture) bool {
	if !f.AllOnShift || len(f.StartDogs) == 0 || f.Weeks <= 0 {
		return false
	}
	for _, ev := range f.Schedule {
		if ev.Effect.Type != fxBreedM && ev.Effect.Type != fxTrafficMul {
			return false
		}
	}
	return true
}

// fixtureDog：夹具狗 → 全员每天上班的 Dog（不套用品种特点，6.2）。饮品按 AllDrinks 顺序。
func fixtureDog(fd FixtureDog) Dog {
	d := Dog{
		ID: fd.ID, Name: fd.Name, Breed: fd.Breed, Trait: fd.Trait, Shown: fd.Shown,
		Mood: fd.Mood, Loyalty: fd.Loyalty, HiredWeek: fd.HiredWeek, OnShift: true, StartsDay: 1,
		Drinks: []Drink{}, ComplaintsLog: []int32{}, AttrMods: []Mod{}, SpeedMods: []Mod{},
	}
	for _, x := range AllDrinks {
		for _, y := range fd.Drinks {
			if x == y {
				d.Drinks = append(d.Drinks, x)
			}
		}
	}
	return d
}

// expectedStar：initial + 累计杯数（小数）达到的 starCups 阈值个数，上限 maxStar（3.14，A106）。
func expectedStar(initial int32, cum float64, c *Config) int32 {
	st := initial
	for _, t := range c.Balance.StarCups {
		if cum >= float64(t) {
			st++
		}
	}
	return clampI32(st, 1, c.Balance.MaxStar)
}

func setAllStars(d *Dog, star int32) {
	for _, x := range d.Drinks {
		d.Stars[DrinkIndex(x)] = star
	}
}

// applyFixtureEffect：夹具在该周第 1 天排入的新闻 / 客流效果。
func applyFixtureEffect(s *GameState, e FixtureEffect, c *Config) {
	switch e.Type {
	case fxBreedM:
		setBreedNews(s, e.Breed, e.Value, e.HoldDays, false, c)
	case fxTrafficMul:
		s.Effects = append(s.Effects, Effect{Type: effTrafficMul, Target: expectedLabel, Value: e.Value, DaysLeft: e.Days, StartsDay: s.Day})
	}
}

// menuAverages：已解锁且不在 lockedDrinks 中的饮品，按 orderWeight 加权的平均售价、平均成本（3.14，A107）。
func menuAverages(s *GameState, locked []Drink, c *Config) (price, cost float64) {
	wsum := 0.0
	for _, d := range unlockedDrinks(s, c) {
		if containsDrink(locked, d) {
			continue
		}
		def, _ := findDrink(c, d)
		wsum += def.OrderWeight
		price += def.OrderWeight * def.Price
		cost += def.OrderWeight * def.Cost
	}
	if wsum <= 0 {
		return 0, 0
	}
	return price / wsum, cost / wsum
}

func containsDrink(ds []Drink, d Drink) bool {
	for _, x := range ds {
		if x == d {
			return true
		}
	}
	return false
}

// splitCups：个人周杯数 = 周客流 × (nominateRatio × attr / Σattr + (1 − nominateRatio) / 当班数)；
// 超过 周客流 × capRatio 的部分截掉，平摊给未超限的狗，只平摊一轮（3.14）。
func splitCups(weekCustomers float64, attrs []float64, attrSum float64, c *Config) []float64 {
	b := &c.Balance
	n := len(attrs)
	cups := make([]float64, n)
	if n == 0 || attrSum <= 0 {
		return cups
	}
	for i, a := range attrs {
		cups[i] = weekCustomers * (b.NominateRatio*a/attrSum + (1-b.NominateRatio)/float64(n))
	}
	limit := weekCustomers * b.CapRatio
	excess := 0.0
	var under []int
	for i := range cups {
		if cups[i] > limit {
			excess += cups[i] - limit
			cups[i] = limit
		} else {
			under = append(under, i)
		}
	}
	if excess > 0 && len(under) > 0 {
		share := excess / float64(len(under))
		for _, i := range under {
			cups[i] += share
		}
	}
	return cups
}

// endExpectedWeek：本周结算。效果与新闻持续天数一次减 daysPerWeek（不逐日递减），到期的效果移除，
// holdDaysLeft ≤ 0 的品种按 DecayBreedNews 回落（A105）。
func endExpectedWeek(s *GameState, c *Config) {
	days := c.Balance.DaysPerWeek
	kept := s.Effects[:0]
	for _, e := range s.Effects {
		if e.DaysLeft -= days; e.DaysLeft > 0 {
			kept = append(kept, e)
		}
	}
	s.Effects = kept
	for _, br := range sortedKeys(s.BreedM) {
		n := s.BreedM[br]
		if n.HoldDaysLeft -= days; n.HoldDaysLeft < 0 {
			n.HoldDaysLeft = 0
		}
		s.BreedM[br] = n
	}
	weeklyBreedDecay(s, c)
}
