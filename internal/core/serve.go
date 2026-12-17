package core

// S7b 逐单指派与客人反馈（spec 3.6.1、ASSUMPTIONS A158–A168）。
//
// 默认 / 自动指派路径（runBusiness → ActOpenShop → AdvanceDay → RunExpected）不调用本文件的
// 结算逻辑，算法、数值与 rng() 抽取顺序逐位不变；客人类型由 seed / day / orderIndex 的确定性
// 整数哈希抽取，同样不消耗 rng()。applyServe 只覆盖指定订单的售价差额与 Timeline 记录。

const (
	guestHashMulA  = 2654435761
	guestHashMulB  = 2246822519
	guestHashShift = 16
	guestHashUnit  = 65536
	guestRoundHalf = 0.5
)

// pickGuest 按 guests.json 的权重抽客人类型；纯整数哈希，不调用 rng()（A160）。
func pickGuest(s *GameState, orderIndex int32, c *Config) string {
	if len(c.Guests) == 0 {
		return ""
	}
	h := uint32(s.Seed) ^ uint32(s.Day)*guestHashMulA ^ uint32(orderIndex)*guestHashMulB
	h ^= h >> guestHashShift
	h *= guestHashMulB
	h ^= h >> guestHashShift
	total := float64(0)
	for i := range c.Guests {
		total += c.Guests[i].Weight
	}
	if total <= 0 {
		return ""
	}
	x := float64(h%guestHashUnit) / guestHashUnit * total
	for i := range c.Guests {
		x -= c.Guests[i].Weight
		if x < 0 {
			return c.Guests[i].ID
		}
	}
	return c.Guests[len(c.Guests)-1].ID
}

func findGuest(c *Config, id string) *GuestDef {
	for i := range c.Guests {
		if c.Guests[i].ID == id {
			return &c.Guests[i]
		}
	}
	return nil
}

// canServe 是 ActServe 的前置条件（4.2、A162）：阶段由 phaseAllows 保证，这里检查订单与狗。
func canServe(s *GameState, a Action, c *Config) Reason {
	idx := int(a.OrderIndex)
	if idx < 0 || idx >= len(s.Today.Timeline) {
		return reason(ErrBadOption)
	}
	sale := &s.Today.Timeline[idx]
	if sale.Lost != "" || sale.Assigned || findGuest(c, sale.Guest) == nil {
		return reason(ErrBadOption)
	}
	d := findDogPtr(s, a.DogID)
	if d == nil || !d.OnShift || d.OnLeave || d.Investigating {
		return reason(ErrNoSkill)
	}
	if DrinkIndex(sale.Drink) < 0 {
		return reason(ErrNoSkill)
	}
	if c.Balance.MenuEnabled && sale.CoffeeID != "" {
		if coffeeStarForDog(d, sale.CoffeeID, c) <= 0 {
			return reason(ErrNoSkill)
		}
	} else if !dogKnows(d, sale.Drink) {
		return reason(ErrNoSkill)
	}
	// v2.5 / S10-B：正式流程支路的「今日剩余制作次数」，关闭时完全不校验（双路径 A196）。
	if cap := DailyCups(d, c); cap > 0 && LiveCupsUsed(s, a.DogID) >= cap {
		return reason(ErrNoCups)
	}
	return Reason{}
}

// LiveCupsUsed 是正式流程里该狗今天已被玩家指派的杯数（从 Timeline 派生，不新增状态字段）。
func LiveCupsUsed(s *GameState, dogID uint32) int32 {
	used := int32(0)
	for i := range s.Today.Timeline {
		if s.Today.Timeline[i].Assigned && s.Today.Timeline[i].DogID == dogID {
			used++
		}
	}
	return used
}

// LiveCupsLeft 返回今日剩余制作次数；支路关闭时返回 0 表示"不启用"。
func LiveCupsLeft(s *GameState, dogID uint32, c *Config) int32 {
	if !c.Balance.DailyCupsEnabled {
		return 0
	}
	d := findDogPtr(s, dogID)
	if d == nil {
		return 0
	}
	left := DailyCups(d, c) - LiveCupsUsed(s, dogID)
	if left < 0 {
		left = 0
	}
	return left
}

// applyServe 重算指定订单：price = round(售价 × priceMul(狗, 饮品) × payMulByStar[星级])。
// 只用差额覆盖 Today.Revenue / Gold / Timeline[idx]；cost 与其它订单不变（A161）。
func applyServe(s *GameState, a Action, c *Config) {
	idx := int(a.OrderIndex)
	if idx < 0 || idx >= len(s.Today.Timeline) {
		return
	}
	sale := &s.Today.Timeline[idx]
	g := findGuest(c, sale.Guest)
	d := findDogPtr(s, a.DogID)
	if g == nil || d == nil || DrinkIndex(sale.Drink) < 0 {
		return
	}
	si := int(serveStar(d, sale, c)) - 1
	if si < 0 {
		return
	}
	payIdx := si
	if payIdx >= len(g.PayMulByStar) || payIdx >= len(g.FeedbackKeys) {
		payIdx = len(g.PayMulByStar) - 1
	}
	if payIdx < 0 || payIdx >= len(g.FeedbackKeys) {
		return
	}
	payMul := g.PayMulByStar[payIdx]
	base := saleBasePrice(sale, c) * priceMul(d, sale.Drink, c)
	basePrice := roundPrice(base) // v2.5：咖啡基础价
	// v2.5 / S10-B（A227）：正式流程按咖啡师对该饮品的星级算 0..100 好喝分数，
	// 分 5 档决定小费 / 退款 / 评价；默认路径（ReputationEnabled=false）完全走原公式。
	tipMul, grade, score := 1.0, gradeNormal, 0.0
	if c.Balance.ReputationEnabled {
		score = coffeeScoreForSale(s, idx, d, sale, c)
		grade = coffeeGrade(score, c)
		tipMul = coffeeTipMul(grade, c)
	}
	newPrice := roundPrice(base * payMul * tipMul)
	delta := newPrice - sale.Price
	s.Today.Revenue += delta
	s.Gold += delta
	sale.Price = newPrice
	sale.DogID = a.DogID
	sale.PayMul = payMul
	sale.Assigned = true
	// 一杯收入 = 基础价 + 小费（小费归老板；糟糕咖啡可全额退款）。
	sale.Tip = newPrice - basePrice
	if c.Balance.ReputationEnabled {
		sale.CoffeeScore = int32(score)
		sale.CoffeeGrade = int32(grade)
		sale.FeedbackKey = coffeeGradeKey(grade)
		applyCoffeeReview(s, grade, g.ID, idx, c)
	} else {
		sale.FeedbackKey = g.FeedbackKeys[payIdx]
	}
	if jailbreakSpot(s, idx, a.DogID, c) {
		applyJailbreakSpot(s, idx, c)
	}
}

func roundPrice(v float64) float64 {
	if v < 0 {
		return 0
	}
	return float64(int64(v + guestRoundHalf))
}
