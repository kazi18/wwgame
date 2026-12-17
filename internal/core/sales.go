package core

import (
	"math"
	"slices"
)

// 单日营业（spec 3.6）：openShop 时一次算完并入账。随机数抽取顺序见 ASSUMPTIONS A79。

// runBusiness 计算今天的营业并写入 s.Today；直接修改 s（调用方已 Clone）。
func runBusiness(s *GameState, r *Rng, c *Config) {
	b := &c.Balance
	var shift []*Dog // 当班的狗，按 id 升序
	for i := range s.Dogs {
		if onShift(s, &s.Dogs[i]) {
			shift = append(shift, &s.Dogs[i])
		}
	}
	slices.SortStableFunc(shift, func(x, y *Dog) int { return cmpID(x.ID, y.ID) })
	ids := make([]uint32, 0, len(shift))
	for _, d := range shift {
		ids = append(ids, d.ID)
		d.Week.ShiftDays++
	}
	s.ShiftLog = append(s.ShiftLog, ids)

	n := int32(len(shift))
	attrs := make([]float64, len(shift))
	attrSum := 0.0
	for i, d := range shift {
		attrs[i] = attr(s, d, n, c)
		attrSum += attrs[i]
	}

	customers := int32(0)
	if s.StrikeDaysLeft > 0 {
		s.StrikeDaysLeft--
		s.Today.Notes = append(s.Today.Notes, NoteStrike)
	} else {
		expected := expectedTraffic(attrSum, trafficMul(s, c), c)
		whole := math.Floor(expected)
		customers = int32(whole)
		if r.Next01() < expected-whole { // E5：小数部分为 0 也抽一次
			customers++
		}
	}
	s.Today.Customers = customers
	capServed := int32(math.Ceil(float64(customers) * b.CapRatio))
	// v2.4 / S8-b：开启时按狗的最高星级取 dailyCupsByStar，替换 3.6 的统一 capServed。
	var cupCaps []int32
	if b.DailyCupsEnabled {
		cupCaps = make([]int32, len(shift))
		for i, d := range shift {
			cupCaps[i] = DailyCups(d, c)
		}
	}

	minutes := float64(b.DayMinutes)
	if s.CrisisWeeksLeft > 0 {
		minutes *= b.ShortHoursMul
	}
	left := make([]float64, len(shift))
	served := make([]int32, len(shift))
	dayRevenue := make([]float64, len(shift))
	for i := range shift {
		left[i] = minutes
	}

	menu := unlockedDrinks(s, c)
	weights := make([]float64, len(menu))
	for i, d := range menu {
		if def, ok := findDrink(c, d); ok {
			weights[i] = drinkOrderWeight(def, d, b) * effectsMul(s, effDemandMul, d, c)
		}
	}

	for k := int32(1); k <= customers; k++ {
		minute := b.DayMinutes * k / (customers + 1)
		pick := r.WeightedPick(weights)
		if pick < 0 {
			s.Today.LostNoSkill++
			s.Today.Timeline = append(s.Today.Timeline, Sale{Minute: minute, Lost: LostNoSkill})
			continue
		}
		drink := menu[pick]
		var able, free []int
		for i, d := range shift {
			if !dogKnows(d, drink) {
				continue
			}
			able = append(able, i)
			limit := capServed
			if cupCaps != nil && cupCaps[i] > 0 {
				limit = cupCaps[i]
			}
			if served[i] < limit && left[i] >= serveTime(s, d, drink, c) {
				free = append(free, i)
			}
		}
		if len(able) == 0 {
			s.Today.LostNoSkill++
			s.Today.Timeline = append(s.Today.Timeline, Sale{Minute: minute, Drink: drink, Lost: LostNoSkill})
			continue
		}
		if len(free) == 0 {
			s.Today.LostBusy++
			s.Today.Timeline = append(s.Today.Timeline, Sale{Minute: minute, Drink: drink, Lost: LostBusy})
			continue
		}
		who := -1
		if r.Chance(b.NominateRatio) {
			w := make([]float64, len(able))
			for j, i := range able {
				w[j] = attrs[i]
			}
			if j := r.WeightedPick(w); j >= 0 && slices.Contains(free, able[j]) {
				who = able[j]
			}
		}
		if who < 0 {
			who = free[r.NextInt(len(free))]
		}
		d := shift[who]
		def, _ := findDrink(c, drink)
		price := def.Price * priceMul(d, drink, c)
		cost := def.Cost * effectsMul(s, effCostMul, drink, c)
		di := DrinkIndex(drink)

		served[who]++
		left[who] -= serveTime(s, d, drink, c)
		d.Cups[di]++
		d.Week.Served++
		d.Week.Revenue += price
		d.Week.BoardRevenue += price
		dayRevenue[who] += price
		s.Today.Revenue += price
		s.Today.Cost += cost
		s.Gold += price - cost
		s.Today.Timeline = append(s.Today.Timeline, Sale{
			Minute: minute, DogID: d.ID, Drink: drink, Price: price,
			Guest: pickGuest(s, int32(len(s.Today.Timeline)), c), // 不消耗 rng()（v2.3、A160）
		})

		if st := starForCups(d.Cups[di], c); st > d.Stars[di] {
			d.Stars[di] = st
		}
		if d.Mood < b.LowMood && r.Chance(b.LowMoodComplaint) {
			complain(s, d, c)
		}
	}

	for i, d := range shift {
		s.Today.PerDog = append(s.Today.PerDog, DogDay{DogID: d.ID, Cups: served[i], Revenue: dayRevenue[i]})
	}
	settleMoods(s, c)
	recordShopMood(s, c)
}

// drinkOrderWeight 返回点单权重：正式玩家流程开启时优先取 liveOrderWeights，
// 默认路径（验收 / 对账 / AdvanceDay）仍用 drinks.json 的 orderWeight，逐位不变。
func drinkOrderWeight(def *DrinkDef, d Drink, b *Balance) float64 {
	if b.OrderWeightsLive && len(b.LiveOrderWeights) > 0 {
		if w, ok := b.LiveOrderWeights[d]; ok {
			return w
		}
	}
	return def.OrderWeight
}

// priceMul：品种特点的售价加成（长毛腊肠做摩卡、冷萃 ×1.1）。
func priceMul(d *Dog, drink Drink, c *Config) float64 {
	if b, ok := findBreed(c, d.Breed); ok {
		if v, ok := b.Perk.PriceByDrink[drink]; ok {
			return v
		}
	}
	return 1
}

// starForCups：按累计杯数对应的星级 = 1 + 达到的 starCups 阈值个数，上限 maxStar（3.4，Q3：取 max(当前, 此值)）。
func starForCups(cups int32, c *Config) int32 {
	st := int32(1)
	for _, t := range c.Balance.StarCups {
		if cups >= t {
			st++
		}
	}
	return clampI32(st, 1, c.Balance.MaxStar)
}

func cmpID(a, b uint32) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}
