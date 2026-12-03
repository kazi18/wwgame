package core

import (
	"slices"
	"testing"
)

// week_test：S3 提示词指定的三项 + 周结算其余步骤。

// 裁员不赔：工会怒气 +40；所有名片意向度 −20，降到 0 的作废。
func TestFireUnpaid(t *testing.T) {
	c := loadTestConfig(t)
	s := morningState(t, c, wage(testDog(1, BreedTeddy, TraitChill, 1), 100), wage(testDog(2, BreedShiba, TraitChill, 1), 100))
	s.UnionRage = 5
	s.Cards = []Card{{Dog: testDog(20, BreedCorgi, TraitChill, 1), Intent: 15}, {Dog: testDog(21, BreedCorgi, TraitChill, 1), Intent: 50}}
	out := mustDo(t, c, s, Action{Type: ActFire, DogID: 1, Flag: false})
	if out.UnionRage != 45 {
		t.Errorf("工会怒气 = %d, want 45（+40）", out.UnionRage)
	}
	if len(out.Cards) != 1 || out.Cards[0].Dog.ID != 21 || out.Cards[0].Intent != 30 {
		t.Errorf("名片 = %+v，want 只剩 21（意向度 30）", out.Cards)
	}
	if out.Gold != s.Gold || len(out.Dogs) != 1 || !containsNote(out.Today.Notes, NoteFiredUnpaid) || !containsNote(out.Today.Notes, NoteCardExpired) {
		t.Errorf("不赔裁员：gold %v dogs %d notes %v", out.Gold, len(out.Dogs), out.Today.Notes)
	}
	s.UnionRage = 90
	if out := mustDo(t, c, s, Action{Type: ActFire, DogID: 1, Flag: false}); out.UnionRage != 100 {
		t.Errorf("怒气应截断到 100：%d", out.UnionRage)
	}
}

// 危机：周结算后 gold < 0 → 危机（2 周）；之后连续 2 次周结算仍为负 → ended / bankrupt；期间工资 ×0.85。
func TestCrisisToBankrupt(t *testing.T) {
	c := loadTestConfig(t)
	s := morningState(t, c, wage(testDog(1, BreedTeddy, TraitChill, 1), 1000), wage(testDog(2, BreedShiba, TraitChill, 1), 1000))
	s.Gold = 100
	s = advanceN(c, s, 7) // 第 1 周结算：100 + 营收 − 2000 < 0
	if s.CrisisWeeksLeft != 2 || s.Phase != PhaseMorning || s.Day != 8 {
		t.Fatalf("第 1 周结算后应进入危机：weeksLeft %d phase %s day %d gold %.1f", s.CrisisWeeksLeft, s.Phase, s.Day, s.Gold)
	}
	if !slices.ContainsFunc(s.Visitors, func(v Visitor) bool {
		return v.Kind == VisitorCrisis && v.DefaultOption == OptConfirm
	}) {
		t.Fatalf("第 8 天早晨应有会计访客：%+v", s.Visitors)
	}
	for _, d := range s.Dogs {
		if d.Loyalty != 55 { // 60 + 5（第 5 步：合同 ≥ 期望）− 10（第 9 步：进入危机）
			t.Errorf("危机后忠诚 = %d, want 55", d.Loyalty)
		}
	}
	if !containsNote(s.Yesterday.Notes, NoteCrisis) {
		t.Error("账本应记一笔进入危机")
	}
	if tm := Derive(&s, c).TrafficMul; tm != c.Balance.ShortHoursMul {
		t.Errorf("危机期间 trafficMul = %v", tm)
	}

	s = advanceN(c, s, 7) // 第 2 周结算：仍为负 → weeksLeft 1
	if s.CrisisWeeksLeft != 1 || s.Phase != PhaseMorning {
		t.Fatalf("第 2 周后 weeksLeft %d phase %s", s.CrisisWeeksLeft, s.Phase)
	}
	// 第 2 周里可能有销冠跳槽等访客让员工离职，工资按结算当周实际在册的狗计算。
	var contractWages float64
	for _, d := range s.Dogs {
		contractWages += d.ContractWage
	}
	near(t, "危机期间工资 ×0.85", s.History[1].Wages, contractWages*c.Balance.CrisisWageMul)

	s = advanceN(c, s, 7) // 第 3 周结算：仍为负 → 破产
	if s.Phase != PhaseEnded || s.Ending != EndingBankrupt || s.Day != 21 {
		t.Fatalf("应在第 21 天破产：phase %s ending %q day %d", s.Phase, s.Ending, s.Day)
	}
	if len(s.History) != 3 {
		t.Errorf("history %d 条", len(s.History))
	}
	if again := AdvanceDay(&s, c); string(ToJSON(&again)) != string(ToJSON(&s)) {
		t.Error("ended 后 AdvanceDay 应原样返回")
	}
}

func TestCrisisResolved(t *testing.T) {
	c := loadTestConfig(t)
	s := morningState(t, c, wage(testDog(1, BreedTeddy, TraitChill, 1), 1000))
	s.Gold = 100
	s = advanceN(c, s, 7)
	if s.CrisisWeeksLeft != 2 {
		t.Fatal("应进入危机")
	}
	s.Gold = 50000
	s = advanceN(c, s, 7)
	if s.CrisisWeeksLeft != 0 || s.Phase != PhaseMorning || !containsNote(s.Yesterday.Notes, NoteCrisisResolved) {
		t.Fatalf("gold ≥ 0 应解除危机：weeksLeft %d notes %v", s.CrisisWeeksLeft, s.Yesterday.Notes)
	}
}

func advanceN(c *Config, s GameState, n int) GameState {
	for i := 0; i < n; i++ {
		s = AdvanceDay(&s, c)
	}
	return s
}

// 工会硬扛：接下来 3 个营业日客流为 0，第 4 天恢复；怒气降到 50；名片意向度 −20。谈判：怒气清零、永久客流 ×1.1。
func TestUnionStrikeAndNegotiate(t *testing.T) {
	c := loadTestConfig(t)
	dogs := []Dog{
		wage(testDog(1, BreedTeddy, TraitWorkhorse, 1), 100), wage(testDog(2, BreedTianyuan, TraitChill, 1), 60),
		wage(testDog(3, BreedShiba, TraitEqHigh, 1), 120), wage(testDog(4, BreedDachsShort, TraitChill, 1), 80),
	}
	s := morningState(t, c, dogs...)
	s.UnionRage = 100
	s.Cards = []Card{{Dog: testDog(20, BreedCorgi, TraitChill, 1), Intent: 70}}
	s.Visitors = []Visitor{newVisitor(&s, VisitorUnion, SpriteUnionRep, LineUnion, nil, []string{OptUnionNegotiate, OptUnionResist})}
	if s.Visitors[0].DefaultOption != OptUnionResist {
		t.Fatal("工会代表的默认选项应为硬扛")
	}

	resist := mustDo(t, c, s, Action{Type: ActAnswer, VisitorID: s.Visitors[0].ID, Option: OptUnionResist})
	if resist.UnionRage != 50 || resist.StrikeDaysLeft != 3 || resist.Cards[0].Intent != 50 || resist.Flags[FlagStrike] != 1 {
		t.Fatalf("硬扛后 rage %d strike %d intent %d", resist.UnionRage, resist.StrikeDaysLeft, resist.Cards[0].Intent)
	}
	x := resist
	for day := 1; day <= 4; day++ {
		x = AdvanceDay(&x, c)
		got := x.Yesterday.Customers
		if day <= 3 && (got != 0 || !containsNote(x.Yesterday.Notes, NoteStrike)) {
			t.Errorf("罢工第 %d 天客人 = %d", day, got)
		}
		if day == 4 && got == 0 {
			t.Error("第 4 天应恢复营业")
		}
	}

	neg := mustDo(t, c, s, Action{Type: ActAnswer, VisitorID: s.Visitors[0].ID, Option: OptUnionNegotiate})
	if neg.UnionRage != 0 || neg.Flags[FlagGoodShop] != 1 || neg.StrikeDaysLeft != 0 {
		t.Fatalf("谈判后 rage %d flags %v", neg.UnionRage, neg.Flags)
	}
	for i := range neg.Dogs {
		d := &neg.Dogs[i]
		if d.ContractWage < expectedWage(&neg, d, 0, c)-1e-9 {
			t.Errorf("狗 %d 合同工资 %.2f 低于期望", d.ID, d.ContractWage)
		}
	}
	later := advanceN(c, neg, 30)
	near(t, "永久客流 ×1.1", Derive(&later, c).TrafficMul, 1.1)
}

// 周结算第 5、6 步：忠诚、工会怒气、加薪访客、销冠、工会代表。
func TestWeeklyLoyaltyRaiseTopSeller(t *testing.T) {
	c := loadTestConfig(t)
	fair := testDog(1, BreedTeddy, TraitChill, 1)
	low := testDog(2, BreedShiba, TraitChill, 1)
	s := morningState(t, c, fair, low)
	s.Dogs[0].ContractWage = expectedWage(&s, &s.Dogs[0], 0, c)
	s.Dogs[1].ContractWage = expectedWage(&s, &s.Dogs[1], 0, c) * 0.5
	s.UnionRage = 95
	setBreedNews(&s, BreedShiba, 1.5, 0, false, c)
	s.Day, s.Phase = 7, PhaseEvening
	s.Dogs[1].Week.Revenue = 500
	s.Dogs[0].Week.Revenue = 100
	out := mustDo(t, c, s, Action{Type: ActNextDay})
	f, l := findDogPtr(&out, 1), findDogPtr(&out, 2)
	if f.Loyalty != 65 || l.Loyalty != 50 {
		t.Errorf("忠诚 = %d / %d, want 65 / 50", f.Loyalty, l.Loyalty)
	}
	kinds := []string{}
	for _, v := range out.Visitors {
		kinds = append(kinds, v.Kind+":"+string(rune('0'+v.DogID)))
	}
	want := []string{VisitorRaise + ":2", VisitorTopSeller + ":2", VisitorUnion + ":0"}
	if len(kinds) < len(want) {
		t.Fatalf("第 8 天访客 = %v, want 前 3 位 %v", kinds, want)
	}
	for i := range want {
		if kinds[i] != want[i] {
			t.Errorf("第 8 天访客 = %v, want %v", kinds, want)
			break
		}
	}
	if out.UnionRage != 100 {
		t.Errorf("怒气 = %d（95 + 10 截断）", out.UnionRage)
	}
	// 加薪访客不重复生成
	again := out
	again.Visitors = []Visitor{}
	again.Queue = []Visitor{out.Visitors[0]}
	again.Day, again.Phase = 14, PhaseEvening
	again2 := mustDo(t, c, again, Action{Type: ActNextDay})
	n := 0
	for _, v := range again2.Visitors {
		if v.Kind == VisitorRaise && v.DogID == 2 {
			n++
		}
	}
	if n != 1 {
		t.Errorf("同一只狗的加薪访客出现 %d 次", n)
	}
}

// 周结算第 2 步：抢功选本周同班天数最多的同事；周报 PerDog 写入抢功后的排行榜。
func TestWeeklySlyStealAndHistory(t *testing.T) {
	c := loadTestConfig(t)
	s := morningState(t, c, testDog(1, BreedDachsShort, TraitSly, 1), testDog(2, BreedTeddy, TraitChill, 1), testDog(3, BreedTianyuan, TraitChill, 1))
	s.ShiftLog = [][]uint32{{1, 2, 3}, {1, 3}, {1, 3}, {2, 3}}
	if v, ok := stealVictim(&s, 1); !ok || v != 3 {
		t.Fatalf("抢功对象 = %d, want 3", v)
	}
	s.ShiftLog = [][]uint32{{1, 2}, {1, 3}}
	if v, _ := stealVictim(&s, 1); v != 2 {
		t.Errorf("并列时取 id 小的：%d", v)
	}
	s.ShiftLog = [][]uint32{{2, 3}}
	if _, ok := stealVictim(&s, 1); ok {
		t.Error("没同过班时不抢功")
	}

	s.ShiftLog = [][]uint32{{1, 2, 3}, {1, 2}}
	for i := range s.Dogs {
		s.Dogs[i].Week = WeekStat{Revenue: 1000, BoardRevenue: 1000}
	}
	s.Day, s.Phase = 7, PhaseEvening
	s.WeekAcc = WeekReport{Revenue: 600, Cost: 200, EventGold: -50}
	s.Today.Revenue, s.Today.Cost = 100, 30
	gold := s.Gold
	out := mustDo(t, c, s, Action{Type: ActNextDay})
	h := out.History[0]
	if h.Week != 1 || len(h.PerDog) != 3 || h.PerDog[0].DogID != 1 {
		t.Fatalf("周报 = %+v", h)
	}
	near(t, "阴险狗排行榜 +10%", h.PerDog[0].Board, 1100)
	near(t, "被抢的同事 −10%", h.PerDog[1].Board, 900)
	near(t, "实际营收不变", h.PerDog[0].Revenue+h.PerDog[1].Revenue+h.PerDog[2].Revenue, 3000)
	near(t, "周报营收", h.Revenue, 700)
	near(t, "周报成本", h.Cost, 230)
	near(t, "周报工资", h.Wages, out.Yesterday.Wages)
	near(t, "周报净利", h.Net, 700-230-50-h.Wages)
	near(t, "期末资金", h.GoldEnd, gold-h.Wages)
	for _, d := range out.Dogs {
		if d.Week != (WeekStat{}) {
			t.Error("新的一周应清零周统计")
		}
	}
	if len(out.ShiftLog) != 0 || out.WeekAcc.Revenue != 0 {
		t.Error("新的一周应清零 ShiftLog / WeekAcc")
	}
}

// 第 8 周结算后结局为 complete；8 条周报。
func TestFullGameComplete(t *testing.T) {
	c := loadTestConfig(t)
	complete := 0
	for seed := uint32(1); seed <= 20; seed++ {
		s := CreateGame(seed, c)
		s = advanceN(c, s, 56)
		if s.Phase != PhaseEnded {
			t.Fatalf("seed %d 56 天后未结束", seed)
		}
		if s.Ending == EndingComplete {
			complete++
			if len(s.History) != 8 || s.Day != 56 {
				t.Errorf("seed %d complete 但 history %d day %d", seed, len(s.History), s.Day)
			}
		}
		last := s.History[len(s.History)-1]
		t.Logf("seed %2d %-8s gold %8.1f dogs %d last week rev %.1f wages %.1f", seed, s.Ending, s.Gold, len(s.Dogs), last.Revenue, last.Wages)
	}
	if complete == 0 {
		t.Error("20 局没有一局正常结束")
	}
}
