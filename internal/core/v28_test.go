package core

import "testing"

func v28Config(t *testing.T) *Config {
	t.Helper()
	c := loadTestConfig(t)
	c.Balance.LoyaltyEnabled = true
	c.Balance.CareerEnabled = true
	return c
}

func v28Visitor(s *GameState, kind string, d *Dog, options []string) Visitor {
	v := newVisitor(s, kind, "", LineRaise, d, options)
	s.Visitors = append(s.Visitors, v)
	return v
}

func TestV28LoyaltyRefuseRaise(t *testing.T) {
	c := v28Config(t)
	c.Balance.RaiseRefuseDropChance = 1
	c.Balance.RaiseRefuseLeaveChance = 1
	s := CreateGame(1, c)
	d := &s.Dogs[0]
	d.Loyalty = 90
	v := v28Visitor(&s, VisitorRaise, d, []string{OptRaiseAccept, OptRaiseRefuse})
	out, r := Apply(&s, Action{Type: ActAnswer, VisitorID: v.ID, Option: OptRaiseRefuse}, c)
	if !r.OK() || len(out.Dogs) != 1 || out.Dogs[0].Loyalty != 75 {
		t.Fatalf("高忠诚拒绝应留任并扣 15：%v %+v", r, out.Dogs)
	}
	s2 := out
	s2.Dogs[0].Loyalty = 50
	v2 := v28Visitor(&s2, VisitorRaise, &s2.Dogs[0], []string{OptRaiseAccept, OptRaiseRefuse})
	out2, r2 := Apply(&s2, Action{Type: ActAnswer, VisitorID: v2.ID, Option: OptRaiseRefuse}, c)
	if !r2.OK() || len(out2.Dogs) != 0 {
		t.Fatalf("低忠诚拒绝可能离职：%v dogs=%d", r2, len(out2.Dogs))
	}
	if !slicesContains(out2.Today.Notes, NoteDogLeft) {
		t.Errorf("离职应记 note：%v", out2.Today.Notes)
	}
}

func TestV28PoachPenaltyAndRaiseChoice(t *testing.T) {
	c := v28Config(t)
	s := CreateGame(4, c)
	d := &s.Dogs[0]
	wage := d.ContractWage
	v := v28Visitor(&s, VisitorPoach, d, []string{OptPoachRetain, OptPoachFarewell})
	out, r := Apply(&s, Action{Type: ActAnswer, VisitorID: v.ID, Option: OptPoachFarewell}, c)
	if !r.OK() || len(out.Dogs) != 0 {
		t.Fatalf("接受跳槽应放走：%v dogs=%d", r, len(out.Dogs))
	}
	want := wage * c.Balance.PoachPenaltyWeeks
	if out.Gold != s.Gold+want || out.Today.EventGold != want {
		t.Errorf("违约金应为 %v：gold=%v eventGold=%v", want, out.Gold, out.Today.EventGold)
	}
	if !slicesContains(out.Today.Notes, NotePoachPenalty) {
		t.Errorf("违约金应记 note：%v", out.Today.Notes)
	}

	// 4 档涨薪：工资按比例、忠诚按配置增量。
	s2 := CreateGame(4, c)
	d2 := &s2.Dogs[0]
	before := d2.ContractWage
	rv := v28Visitor(&s2, VisitorRaise, d2, []string{OptRaiseAccept, OptRaiseRefuse})
	if got := CanDo(&s2, Action{Type: ActRaiseChoice, VisitorID: rv.ID, RaisePercent: 15}, c); got.Key != ErrBadOption {
		t.Errorf("未知涨幅应拒绝：%v", got)
	}
	out2, r2 := Apply(&s2, Action{Type: ActRaiseChoice, VisitorID: rv.ID, RaisePercent: 30}, c)
	if !r2.OK() || len(out2.Visitors) != 0 {
		t.Fatalf("涨薪应答复掉访客：%v", r2)
	}
	if out2.Dogs[0].ContractWage != before*1.3 || out2.Dogs[0].Loyalty != 100 {
		t.Errorf("30%% 应 +30%% 工资且 +50 忠诚：wage=%v loyalty=%d",
			out2.Dogs[0].ContractWage, out2.Dogs[0].Loyalty)
	}
}

func TestV28FatigueLoyaltyAndWeeklyQuit(t *testing.T) {
	c := v28Config(t)
	c.Balance.FatigueEnabled = true
	c.Balance.FatiguePerDay = 100
	c.Balance.FatigueLoyaltyStreak = 1
	c.Balance.FatigueLoyaltyLoss = -5
	s := CreateGame(2, c)
	tickFatigue(&s, c)
	tickFatigue(&s, c)
	if got := s.Dogs[0].Loyalty; got != 70 || s.Dogs[0].FatigueHighDays != 2 {
		t.Errorf("连续高疲劳应扣忠诚：%d / %d", got, s.Dogs[0].FatigueHighDays)
	}
	if businessServeTime(&s, &s.Dogs[0], DrinkLatte, c) <= 0 {
		t.Error("高疲劳仍应能工作（只变慢）")
	}

	c.Balance.LoyaltyQuitChance = 1
	s2 := CreateGame(2, c)
	s2.Dogs = append(s2.Dogs, s2.Dogs[0])
	s2.Dogs[1].ID = 7
	s2.Dogs[0].Loyalty, s2.Dogs[1].Loyalty = 20, 20
	s2.Day = 8 // 第 2 周周一
	weeklyLoyaltyQuit(&s2, &Rng{State: 1}, c)
	if len(s2.Dogs) != 1 {
		t.Errorf("周一离职后应至少保留 1 只：%d", len(s2.Dogs))
	}
	if !slicesContains(s2.Today.Notes, NoteDogLeft) {
		t.Errorf("离职应记 note：%v", s2.Today.Notes)
	}
}

func TestV28LoyaltyScorePenalty(t *testing.T) {
	c := v28Config(t)
	s := CreateGame(3, c)
	d := &s.Dogs[0]
	d.Loyalty = 35
	if got := loyaltyPenalty(&s, d, 80, c); got != 70 {
		t.Errorf("忠诚 <40 应 -10：%v", got)
	}
	d.Loyalty = 5
	if got := loyaltyPenalty(&s, d, 80, c); got != 60 {
		t.Errorf("忠诚 <10 应 -20：%v", got)
	}
}

func TestV28CareerStarThresholds(t *testing.T) {
	c := v28Config(t)
	s := CreateGame(5, c)
	careerInit(&s, c)
	d := &s.Dogs[0]
	e := careerEntry(d, "latte")
	if e == nil || e.Star != 1 {
		t.Fatalf("生涯记录未初始化：%+v", e)
	}
	add := func(n int) {
		for i := 0; i < n; i++ {
			careerAddCup(d, "latte", c)
		}
	}
	add(10)
	if e.Star != 2 || e.LevelCups != 0 || e.CareerCups != 10 {
		t.Fatalf("10 杯应升 2 星：%+v", e)
	}
	add(20)
	if e.Star != 3 || e.CareerCups != 30 {
		t.Errorf("再 20 杯应升 3 星：%+v", e)
	}
	add(40)
	add(60)
	if e.Star != c.Balance.CareerMaxStar || e.CareerCups != 130 {
		t.Errorf("40+60 杯应升 5 星且生涯杯数不清零：%+v", e)
	}
	add(10)
	if e.Star != c.Balance.CareerMaxStar {
		t.Error("5 星不应再升")
	}
	if got := careerStar(d, "latte", c); got != c.Balance.CareerMaxStar {
		t.Errorf("careerStar = %d", got)
	}
}

func TestV28CareerSkillCap(t *testing.T) {
	c := v28Config(t)
	c.Balance.MenuEnabled = true
	s := CreateGame(7, c)
	applyT0Start(&s, &Rng{State: 99}, c)
	for i := range s.T0Candidates {
		d := &s.T0Candidates[i]
		ids := careerIDs(d, c)
		if int32(len(ids)) > c.Balance.CareerSkillCap {
			t.Errorf("候选 %s 会做 %d 种咖啡，超过上限 %d", d.Name, len(ids), c.Balance.CareerSkillCap)
		}
	}
}
