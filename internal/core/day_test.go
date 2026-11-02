package core

import (
	"bytes"
	"testing"
)

// day_test：单日营业（3.6）、心情 / 请假 / 投诉（3.7）、调查（3.9）、序列化。

func onlyDrink(c *Config, keep Drink) {
	for i := range c.Drinks {
		if c.Drinks[i].ID != keep {
			c.Drinks[i].OrderWeight = 0
		}
	}
}

func fixedTraffic(c *Config, n float64) {
	c.Balance.BaseTraffic = n
	c.Balance.TrafficElasticity = 0
}

func TestBusinessCapAndBusy(t *testing.T) {
	c := loadTestConfig(t)
	fixedTraffic(c, 20)
	s := morningState(t, c, testDog(1, BreedTianyuan, TraitChill, 1))
	gold := s.Gold
	out := mustDo(t, c, s, Action{Type: ActOpenShop})
	td := out.Today
	if td.Customers != 20 {
		t.Fatalf("customers = %d", td.Customers)
	}
	if td.PerDog[0].Cups != 8 || td.LostBusy != 12 || td.LostNoSkill != 0 {
		t.Errorf("单狗上限 ceil(20×0.4) = 8：cups %d busy %d", td.PerDog[0].Cups, td.LostBusy)
	}
	sum := 0.0
	for _, sale := range td.Timeline {
		sum += sale.Price
		if sale.Minute < 0 || sale.Minute >= c.Balance.DayMinutes {
			t.Errorf("minute %d", sale.Minute)
		}
	}
	near(t, "timeline 营收", sum, td.Revenue)
	near(t, "gold += 营收 − 成本", out.Gold-gold, td.Revenue-td.Cost)
	near(t, "个人周营收", out.Dogs[0].Week.Revenue, td.Revenue)
	near(t, "排行榜营收", out.Dogs[0].Week.BoardRevenue, td.Revenue)
	if len(td.Timeline) != 20 || out.Dogs[0].Week.ShiftDays != 1 || len(out.ShiftLog) != 1 {
		t.Error("timeline / shiftDays / shiftLog 不对")
	}

	// 出品分钟耗尽：dayMinutes = 10，拿铁 6 分钟 → 只能做 1 杯
	c2 := loadTestConfig(t)
	fixedTraffic(c2, 5)
	onlyDrink(c2, DrinkLatte)
	c2.Balance.DayMinutes = 10
	s2 := morningState(t, c2, testDog(1, BreedTianyuan, TraitChill, 1))
	o2 := mustDo(t, c2, s2, Action{Type: ActOpenShop})
	if o2.Today.PerDog[0].Cups != 1 || o2.Today.LostBusy != 4 {
		t.Errorf("分钟上限：cups %d busy %d", o2.Today.PerDog[0].Cups, o2.Today.LostBusy)
	}
}

func TestStarUpAndPrice(t *testing.T) {
	c := loadTestConfig(t)
	fixedTraffic(c, 1)
	onlyDrink(c, DrinkLatte)
	d := testDog(1, BreedDachsLong, TraitChill, 1)
	d.Cups[DrinkIndex(DrinkLatte)] = 59
	s := morningState(t, c, d)
	out := mustDo(t, c, s, Action{Type: ActOpenShop})
	if out.Dogs[0].Stars[DrinkIndex(DrinkLatte)] != 2 || out.Dogs[0].Cups[DrinkIndex(DrinkLatte)] != 60 {
		t.Errorf("第 60 杯升 2★：stars %v cups %v", out.Dogs[0].Stars, out.Dogs[0].Cups)
	}
	near(t, "拿铁售价（长毛腊肠只对摩卡、冷萃加价）", out.Today.Revenue, 25)

	if starForCups(119, c) != 2 || starForCups(120, c) != 3 || starForCups(5000, c) != 3 || starForCups(0, c) != 1 {
		t.Error("starForCups 阈值不对")
	}
	// Q3：初始 2★ 的狗要到 120 杯才升 3★
	d2 := testDog(1, BreedTianyuan, TraitChill, 2)
	d2.Cups[DrinkIndex(DrinkLatte)] = 60
	s2 := morningState(t, c, d2)
	if o := mustDo(t, c, s2, Action{Type: ActOpenShop}); o.Dogs[0].Stars[DrinkIndex(DrinkLatte)] != 2 {
		t.Error("2★ 狗 61 杯不应升 3★")
	}

	cm := loadTestConfig(t)
	fixedTraffic(cm, 1)
	onlyDrink(cm, DrinkMocha)
	sm := morningState(t, cm, testDog(1, BreedDachsLong, TraitChill, 1, DrinkMocha))
	sm.Week = 4
	om := mustDo(t, cm, sm, Action{Type: ActOpenShop})
	near(t, "长毛腊肠做摩卡 ×1.1", om.Today.Revenue, 33)
}

func TestMoodAfterBusiness(t *testing.T) {
	c := loadTestConfig(t)
	fixedTraffic(c, 0)
	dogs := []Dog{ // 编制上限 5（3.8）
		testDog(1, BreedTeddy, TraitWorkhorse, 1), // −7.5 → −8
		testDog(2, BreedTianyuan, TraitChill, 1),  // −3.5 → −4
		testDog(4, BreedShiba, TraitChill, 1),     // 休息 +15
		testDog(5, BreedShiba, TraitChill, 1),     // 请假 不变
		testDog(6, BreedGolden, TraitEqHigh, 1),   // 上班 −5，自己不吃光环
	}
	s := morningState(t, c, dogs...)
	s.Dogs[2].OnShift = false
	s.Dogs[3].OnLeave = true
	out := mustDo(t, c, s, Action{Type: ActOpenShop})
	want := []int32{70 - 8 + 2, 70 - 4 + 2, 85, 70, 65}
	for i, w := range want {
		if out.Dogs[i].Mood != w {
			t.Errorf("狗 %d 心情 = %d, want %d", out.Dogs[i].ID, out.Dogs[i].Mood, w)
		}
	}
	if d := testDog(3, BreedTianyuan, TraitWorkhorse, 1); workMoodDelta(&d, c) != -5 {
		t.Errorf("劳模田园犬 −5.25 应取整为 −5，实际 %d", workMoodDelta(&d, c))
	}
	// 两只高情商互相加成，不叠加
	s2 := morningState(t, c, testDog(1, BreedGolden, TraitEqHigh, 1), testDog(2, BreedGolden, TraitEqHigh, 1), testDog(3, BreedTeddy, TraitChill, 1))
	o2 := mustDo(t, c, s2, Action{Type: ActOpenShop})
	if o2.Dogs[0].Mood != 67 || o2.Dogs[2].Mood != 67 {
		t.Errorf("高情商光环：%d %d, want 67 67", o2.Dogs[0].Mood, o2.Dogs[2].Mood)
	}
	if len(o2.MoodLog) != 1 {
		t.Error("营业后应记录全店平均心情")
	}
}

func TestComplaintLeaveAndReveal(t *testing.T) {
	c := loadTestConfig(t)
	fixedTraffic(c, 3)
	c.Balance.LowMoodComplaint = 1
	d := testDog(1, BreedTianyuan, TraitFragile, 1)
	d.Shown = ShownRefined
	d.Mood = 29
	s := morningState(t, c, d, testDog(2, BreedTianyuan, TraitChill, 1))
	out := mustDo(t, c, s, Action{Type: ActOpenShop})
	f := findDogPtr(&out, 1)
	if len(f.ComplaintsLog) == 0 || f.ComplaintsLog[0] != 1 {
		t.Fatalf("心情 < 30 出品后应被投诉：%v（cups %v）", f.ComplaintsLog, out.Today.PerDog)
	}
	if f.Mood != 0 {
		t.Errorf("玻璃心被投诉 −30：mood %d", f.Mood)
	}
	if len(f.ComplaintsLog) >= 2 && f.Shown != ShownRefined && f.Shown != Shown(TraitFragile) {
		t.Error("shown 异常")
	}
	two := *f
	two.ComplaintsLog = nil
	tmp := GameState{Day: 3}
	complain(&tmp, &two, c)
	complain(&tmp, &two, c)
	if two.Shown != Shown(TraitFragile) {
		t.Error("玻璃心被投诉 2 次后应自动揭穿")
	}

	// 请假：心情 < 30 时按概率（这里设为 1）
	c.Balance.LeaveChance = 1
	low := morningState(t, c, func() Dog { x := testDog(1, BreedTeddy, TraitChill, 1); x.Mood = 10; return x }(), testDog(2, BreedTeddy, TraitChill, 1))
	next := AdvanceDay(&low, c)
	if !next.Dogs[0].OnLeave || len(next.Today.Leaves) != 1 || next.Today.Leaves[0] != 1 {
		t.Fatalf("应请假：%+v leaves %v", next.Dogs[0], next.Today.Leaves)
	}
	wantReason(t, c, next, Action{Type: ActSetShift, DogID: 1, Flag: true}, ErrOnLeave)
	if !next.Dogs[0].OnShift {
		t.Error("请假不改排班（A76）")
	}
}

func TestInvestigate(t *testing.T) {
	c := loadTestConfig(t)
	sly := testDog(1, BreedDachsShort, TraitSly, 1)
	sly.Shown = ShownShrewd
	mate := testDog(2, BreedTeddy, TraitChill, 1)
	s := morningState(t, c, sly, mate)
	s.Day = 10
	wantReason(t, c, s, Action{Type: ActInvestigate, DogID: 9}, ErrNoDog)
	wantReason(t, c, s, Action{Type: ActInvestigate, DogID: 1}, ErrNoEvidence)

	s.Dogs[1].ComplaintsLog = []int32{3, 5, 9} // 近 7 天 2 次（5、9）
	s.MoodLog = []float64{70, 65, 60, 55}
	s.History = []WeekReport{{Week: 1, PerDog: []DogWeek{{DogID: 1, Revenue: 1000, Board: 1060}}}}
	if !hasEvidence(&s, 1, c) {
		t.Fatal("三个前兆都满足")
	}
	for _, broken := range []func(x *GameState){
		func(x *GameState) { x.Dogs[1].ComplaintsLog = []int32{2, 9} },
		func(x *GameState) { x.MoodLog = []float64{70, 65, 66, 55} },
		func(x *GameState) { x.History[0].PerDog[0].Board = 1040 },
	} {
		x := s.Clone()
		broken(&x)
		if hasEvidence(&x, 1, c) {
			t.Error("缺一个前兆时不应满足")
		}
	}
	inv := mustDo(t, c, s, Action{Type: ActInvestigate, DogID: 1})
	if onShift(&inv, findDogPtr(&inv, 1)) {
		t.Error("调查当天不能上班")
	}
	wantReason(t, c, inv, Action{Type: ActSetShift, DogID: 1, Flag: true}, ErrOnLeave)
	next := AdvanceDay(&inv, c)
	d := findDogPtr(&next, 1)
	if d.Shown != Shown(TraitSly) || d.Investigating || next.Flags[FlagSlyRevealed] != 1 {
		t.Errorf("次日应揭穿：shown %s flags %v", d.Shown, next.Flags)
	}
}

func TestSerialize(t *testing.T) {
	c := loadTestConfig(t)
	s := advanceN(c, CreateGame(7, c), 10)
	b := ToJSON(&s)
	for i, ch := range b {
		if ch >= 0x80 {
			t.Fatalf("第 %d 字节不是 ASCII", i)
		}
	}
	if !bytes.Contains(b, []byte(`\u`)) {
		t.Error("狗名应被转义为 \\uXXXX")
	}
	r, err := FromJSON(b)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(ToJSON(&r), b) {
		t.Error("往返后 JSON 不同")
	}
	if r.Dogs[0].Name != s.Dogs[0].Name {
		t.Errorf("中文名往返后 = %q, want %q", r.Dogs[0].Name, s.Dogs[0].Name)
	}
	if StateHash(&r) != StateHash(&s) {
		t.Error("相同状态的 StateHash 不同")
	}
	r.Gold++
	if StateHash(&r) == StateHash(&s) {
		t.Error("不同状态的 StateHash 相同")
	}
	if _, err := FromJSON([]byte("{bad")); err == nil {
		t.Error("坏 JSON 应报错")
	}
	if got := string(asciiEscape([]byte("{\"a\":\"喵😀\"}"))); got != `{"a":"\u55b5\ud83d\ude00"}` {
		t.Errorf("asciiEscape = %s", got)
	}
}

// AdvanceDay 可以从 open / evening 接着走。
func TestAdvanceDayFromAnyPhase(t *testing.T) {
	c := loadTestConfig(t)
	s := CreateGame(3, c)
	open := mustDo(t, c, s, Action{Type: ActOpenShop})
	a := AdvanceDay(&open, c)
	b := AdvanceDay(&s, c)
	if a.Day != 2 || a.Phase != PhaseMorning || !bytes.Equal(ToJSON(&a), ToJSON(&b)) {
		t.Error("从 open 继续应与从 morning 跑完一天相同")
	}
	ev := mustDo(t, c, open, Action{Type: ActFinishDay})
	if e := AdvanceDay(&ev, c); !bytes.Equal(ToJSON(&e), ToJSON(&b)) {
		t.Error("从 evening 继续应与从 morning 跑完一天相同")
	}
}
