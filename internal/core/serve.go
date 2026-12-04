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
	if DrinkIndex(sale.Drink) < 0 || !dogKnows(d, sale.Drink) {
		return reason(ErrNoSkill)
	}
	return Reason{}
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
	def, ok := findDrink(c, sale.Drink)
	di := DrinkIndex(sale.Drink)
	if g == nil || d == nil || !ok || di < 0 {
		return
	}
	si := int(d.Stars[di]) - 1
	if si < 0 || si >= len(g.PayMulByStar) || si >= len(g.FeedbackKeys) {
		return
	}
	payMul := g.PayMulByStar[si]
	newPrice := roundPrice(def.Price * priceMul(d, sale.Drink, c) * payMul)
	delta := newPrice - sale.Price
	s.Today.Revenue += delta
	s.Gold += delta
	sale.Price = newPrice
	sale.DogID = a.DogID
	sale.PayMul = payMul
	sale.FeedbackKey = g.FeedbackKeys[si]
	sale.Assigned = true
}

func roundPrice(v float64) float64 {
	if v < 0 {
		return 0
	}
	return float64(int64(v + guestRoundHalf))
}
