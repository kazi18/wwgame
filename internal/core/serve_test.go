package core

import "testing"

// S7b 逐单指派与客人反馈（spec 3.6.1、A158–A168）。
// 这些测试同时承担"默认 / 自动指派路径逐位不变"的回归职责：验收 #08 / #10 / #18 之外，
// 这里显式断言默认单不受反馈污染、客人类型不消耗 rng()、serve 只改一单。

func serveTestState(t *testing.T) (*Config, GameState) {
	t.Helper()
	c := loadTestConfig(t)
	s := morningState(t, c,
		testDog(1, BreedTeddy, TraitChill, 1), // 拿铁 1★：不擅长
		testDog(2, BreedCorgi, TraitChill, 3), // 拿铁 3★：擅长
	)
	return c, s
}

// openOneOrder 开一天店，把第一条成功单固定成指定客人 + 拿铁，返回下标。
func openOneOrder(t *testing.T, c *Config, s GameState, guest string) (GameState, int) {
	t.Helper()
	out := mustDo(t, c, s, Action{Type: ActOpenShop})
	for i := range out.Today.Timeline {
		sale := &out.Today.Timeline[i]
		if sale.Lost == "" && sale.DogID != 0 {
			// 把这一单固定成拿铁，并同步把价格 / 营收 / 金币改回拿铁的默认结算值，
			// 这样 serve 前后的差额只来自 payMul，而不是饮品本身。
			def, _ := findDrink(c, DrinkLatte)
			defaultPrice := def.Price * priceMul(findDogPtr(&out, sale.DogID), DrinkLatte, c)
			delta := defaultPrice - sale.Price
			out.Today.Revenue += delta
			out.Gold += delta
			sale.Drink = DrinkLatte
			sale.Price = defaultPrice
			sale.Guest = guest
			return out, i
		}
	}
	t.Fatal("这一天没有成功单，无法测 serve")
	return out, 0
}

// 默认路径：成功单有客人类型，但没有任何反馈字段；结算价格不含 payMul。
func TestDefaultSalesHaveNoFeedback(t *testing.T) {
	c, s := serveTestState(t)
	out := mustDo(t, c, s, Action{Type: ActOpenShop})
	success := 0
	var sum float64
	for _, sale := range out.Today.Timeline {
		if sale.Lost != "" {
			if sale.Guest != "" || sale.Assigned || sale.PayMul != 0 || sale.FeedbackKey != "" {
				t.Errorf("流失单不应有反馈字段：%+v", sale)
			}
			continue
		}
		success++
		sum += sale.Price
		if sale.Guest == "" {
			t.Error("成功单应有客人类型")
		}
		if sale.PayMul != 0 || sale.FeedbackKey != "" || sale.Assigned {
			t.Errorf("默认单被反馈污染：%+v", sale)
		}
	}
	if success == 0 {
		t.Fatal("这一天没有成功单")
	}
	near(t, "默认营收 = 时间线价格之和", out.Today.Revenue, sum)
}

// 客人类型由 seed/day/orderIndex 决定，且不消耗 rng()。
func TestGuestPickDeterministicNoRng(t *testing.T) {
	c, s := serveTestState(t)
	before := s.RngState
	for _, idx := range []int32{0, 1, 7, 42} {
		a, b := pickGuest(&s, idx, c), pickGuest(&s, idx, c)
		if a == "" || a != b {
			t.Errorf("order %d：pickGuest = %q / %q", idx, a, b)
		}
		if findGuest(c, a) == nil {
			t.Errorf("order %d：%q 不在 guests.json", idx, a)
		}
	}
	if s.RngState != before {
		t.Error("pickGuest 不应改变 RngState")
	}
	s2 := s.Clone()
	s2.Day++
	if pickGuest(&s, 0, c) == "" || pickGuest(&s2, 0, c) == "" {
		t.Error("不同天也应能抽到客人类型")
	}
}

// 挑剔客 × 1★ 少给钱；大方的熟客 × 1★ 照给甚至多给；普通客不变。
func TestServePayMulByGuestAndStar(t *testing.T) {
	c, s := serveTestState(t)
	cases := []struct {
		guest string
		dogID uint32
	}{
		{"picky", 1},
		{"rich", 1},
		{"regular", 1},
		{"picky", 2},
	}
	for _, tc := range cases {
		out, idx := openOneOrder(t, c, s, tc.guest)
		g := findGuest(c, tc.guest)
		dog := findDogPtr(&out, tc.dogID)
		star := int(dog.Stars[DrinkIndex(DrinkLatte)]) - 1
		if star < 0 || star >= len(g.PayMulByStar) {
			t.Fatalf("%s：星级下标 %d", tc.guest, star)
		}
		oldPrice := out.Today.Timeline[idx].Price
		oldRevenue, oldGold := out.Today.Revenue, out.Gold
		res := mustDo(t, c, out, Action{Type: ActServe, OrderIndex: int32(idx), DogID: tc.dogID})
		sale := res.Today.Timeline[idx]
		def, _ := findDrink(c, DrinkLatte)
		want := roundPrice(def.Price * priceMul(findDogPtr(&res, tc.dogID), DrinkLatte, c) * g.PayMulByStar[star])
		near(t, tc.guest+" 当单价格", sale.Price, want)
		if !sale.Assigned || sale.FeedbackKey != g.FeedbackKeys[star] || sale.DogID != tc.dogID {
			t.Errorf("%s：反馈字段 = %+v", tc.guest, sale)
		}
		near(t, tc.guest+" 营收差额", res.Today.Revenue-oldRevenue, want-oldPrice)
		near(t, tc.guest+" 金币差额", res.Gold-oldGold, want-oldPrice)
		if tc.guest == "picky" && tc.dogID == 1 && sale.Price >= oldPrice {
			t.Error("挑剔客遇到 1★ 拿铁应少给钱")
		}
		if tc.guest == "rich" && tc.dogID == 1 && sale.Price <= oldPrice {
			t.Error("大方的熟客遇到 1★ 拿铁也应给足")
		}
		if tc.guest == "regular" && sale.Price != oldPrice {
			t.Error("普通客不应改变价格")
		}
	}
}

// serve 只改指定订单，其它营业结果不动。
func TestServeOnlyChangesOneSale(t *testing.T) {
	c, s := serveTestState(t)
	out, idx := openOneOrder(t, c, s, "picky")
	res := mustDo(t, c, out, Action{Type: ActServe, OrderIndex: int32(idx), DogID: 1})
	if res.Today.Customers != out.Today.Customers || res.Today.LostNoSkill != out.Today.LostNoSkill ||
		res.Today.LostBusy != out.Today.LostBusy || res.Today.Cost != out.Today.Cost ||
		res.Today.Wages != out.Today.Wages || len(res.Today.Timeline) != len(out.Today.Timeline) ||
		res.RngState != out.RngState {
		t.Error("serve 不应改变客流 / 流失 / 成本 / 工资 / 时间线长度 / RngState")
	}
	for i := range res.Today.PerDog {
		if res.Today.PerDog[i] != out.Today.PerDog[i] {
			t.Errorf("PerDog[%d] 不应改变", i)
		}
	}
	for i := range res.Today.Timeline {
		if i == idx {
			continue
		}
		if res.Today.Timeline[i] != out.Today.Timeline[i] {
			t.Errorf("订单 %d 不应改变", i)
		}
	}
}

// CanDo(serve) 的前置条件。
func TestServeCanDoPreconditions(t *testing.T) {
	c, s := serveTestState(t)
	if r := CanDo(&s, Action{Type: ActServe}, c); r.Key != ErrWrongPhase {
		t.Errorf("早晨阶段应返回 %s，实际 %s", ErrWrongPhase, r.Key)
	}
	out, idx := openOneOrder(t, c, s, "picky")

	check := func(name string, a Action, want string) {
		t.Helper()
		if r := CanDo(&out, a, c); r.Key != want {
			t.Errorf("%s：Reason = %q, want %q", name, r.Key, want)
		}
	}
	check("越界", Action{Type: ActServe, OrderIndex: int32(len(out.Today.Timeline)) + 1, DogID: 1}, ErrBadOption)
	check("不会做的狗", Action{Type: ActServe, OrderIndex: int32(idx), DogID: 999}, ErrNoSkill)

	lost := out.Clone()
	lost.Today.Timeline[idx].Lost = LostNoSkill
	if r := CanDo(&lost, Action{Type: ActServe, OrderIndex: int32(idx), DogID: 1}, c); r.Key != ErrBadOption {
		t.Errorf("流失单应返回 %s，实际 %s", ErrBadOption, r.Key)
	}
	done := mustDo(t, c, out, Action{Type: ActServe, OrderIndex: int32(idx), DogID: 1})
	if r := CanDo(&done, Action{Type: ActServe, OrderIndex: int32(idx), DogID: 1}, c); r.Key != ErrBadOption {
		t.Errorf("已指派单应返回 %s，实际 %s", ErrBadOption, r.Key)
	}
	noSkill := out.Clone()
	noSkill.Dogs[0].Drinks = []Drink{DrinkEspresso}
	if r := CanDo(&noSkill, Action{Type: ActServe, OrderIndex: int32(idx), DogID: 1}, c); r.Key != ErrNoSkill {
		t.Errorf("不会做拿铁应返回 %s，实际 %s", ErrNoSkill, r.Key)
	}
	off := out.Clone()
	off.Dogs[0].OnShift = false
	if r := CanDo(&off, Action{Type: ActServe, OrderIndex: int32(idx), DogID: 1}, c); r.Key != ErrNoSkill {
		t.Errorf("不当班应返回 %s，实际 %s", ErrNoSkill, r.Key)
	}
	if r := CanDo(&out, Action{Type: ActServe, OrderIndex: int32(idx), DogID: 1}, c); r.OK() != true {
		t.Errorf("合法指派应被允许：%+v", r)
	}
}
