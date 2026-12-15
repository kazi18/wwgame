package core

// S8-b / v2.4 的内核回归：新支路默认关闭时 3.6 原算法逐位不变，
// 开启后按预期生效；全部复用 day_test.go 的夹具。

import (
	"bytes"
	"testing"
)

func TestDailyCupsSkillTrait(t *testing.T) {
	c := loadTestConfig(t)
	d := testDog(1, BreedTianyuan, TraitChill, 1)
	if got := DailyCups(&d, c); got != 0 {
		t.Fatalf("默认关闭时 DailyCups = %d, want 0", got)
	}
	c.Balance.DailyCupsEnabled = true
	lo := DailyCups(&d, c)
	if lo != c.Balance.DailyCupsByStar[0] {
		t.Errorf("1★ 上限 = %d, want %d", lo, c.Balance.DailyCupsByStar[0])
	}
	hiDog := testDog(2, BreedTianyuan, TraitChill, c.Balance.MaxStar)
	hi := DailyCups(&hiDog, c)
	if hi != c.Balance.DailyCupsByStar[len(c.Balance.DailyCupsByStar)-1] {
		t.Errorf("满级上限 = %d, want %d", hi, c.Balance.DailyCupsByStar[len(c.Balance.DailyCupsByStar)-1])
	}
	if hi <= lo {
		t.Errorf("满级上限应高于 1★：%d <= %d", hi, lo)
	}
	state := morningState(t, c, hiDog)
	dd := deriveDog(&state, &state.Dogs[0], 0, 1, c)
	if dd.DailyCups != hi {
		t.Errorf("DogDerived.DailyCups = %d, want %d", dd.DailyCups, hi)
	}
}

func TestDailyCupsDisabledBitIdentical(t *testing.T) {
	c := loadTestConfig(t)
	fixedTraffic(c, 20)
	s := morningState(t, c, testDog(1, BreedTianyuan, TraitChill, 1))
	before := mustDo(t, c, s, Action{Type: ActOpenShop})
	after := mustDo(t, c, s.Clone(), Action{Type: ActOpenShop})
	if !bytes.Equal(ToJSON(&before), ToJSON(&after)) {
		t.Error("默认关闭时两次相同开局应逐字节一致")
	}
	if before.Today.PerDog[0].Cups != 8 || before.Today.LostBusy != 12 {
		t.Errorf("3.6 原 capRatio 语义应保持：cups=%d busy=%d",
			before.Today.PerDog[0].Cups, before.Today.LostBusy)
	}
}

// ⑥ 周五发周薪：默认 7 与原来的周结算第 1 步等价；设为 5 后第 5 天发薪、
// 第 7 天周结算不重复发，且周报工资仍是一份。
func TestPaydayWeekdayFive(t *testing.T) {
	c := loadTestConfig(t)
	baseline := CreateGame(7, c)
	weekWages := 0.0
	for i := range baseline.Dogs {
		weekWages += baseline.Dogs[i].ContractWage
	}
	daysPerWeek := int(c.Balance.DaysPerWeek)

	// 默认：发薪日之前不应扣工资
	def := baseline.Clone()
	for i := 1; i < daysPerWeek-1; i++ {
		def = AdvanceDay(&def, c)
	}
	if def.Yesterday.Wages != 0 {
		t.Errorf("默认 7 时第 %d 天不应发薪，wages = %v", def.Day-1, def.Yesterday.Wages)
	}

	c.Balance.PaydayWeekday = 5
	fri := CreateGame(7, c)
	for i := 1; i <= 5; i++ {
		fri = AdvanceDay(&fri, c)
	}
	if fri.Yesterday.Wages <= 0 {
		t.Fatalf("周五（第 5 天）应发周薪，wages = %v", fri.Yesterday.Wages)
	}
	near(t, "周五工资", fri.Yesterday.Wages, weekWages)
	for i := 6; i <= daysPerWeek; i++ {
		fri = AdvanceDay(&fri, c)
	}
	if len(fri.History) == 0 {
		t.Fatal("第 7 天应有周报")
	}
	last := fri.History[len(fri.History)-1]
	near(t, "周报工资（不应双发）", last.Wages, weekWages)
	near(t, "周结算当天工资", fri.Yesterday.Wages, 0)
}

// ⑤ T-0 招聘：默认路径零候选；开启支路后 3 人可确定性生成、选聘 / 跳过都收敛。
func TestT0RecruitBranch(t *testing.T) {
	c := loadTestConfig(t)
	s := CreateGame(7, c)
	if len(s.T0Candidates) != 0 || s.T0Done {
		t.Error("CreateGame 默认路径不应生成 T-0 候选")
	}
	if !CanDo(&s, Action{Type: ActT0Start}, c).OK() {
		t.Fatal("第 1 天早晨应允许 t0Start")
	}
	out := mustDo(t, c, s, Action{Type: ActT0Start})
	want := int(c.Balance.T0CandidateCount)
	if len(out.T0Candidates) != want || out.T0Done {
		t.Fatalf("候选数 = %d / done = %v, want %d / false", len(out.T0Candidates), out.T0Done, want)
	}
	again := mustDo(t, c, s, Action{Type: ActT0Start})
	if !bytes.Equal(ToJSON(&out), ToJSON(&again)) {
		t.Error("同 seed 的 T-0 候选应完全确定")
	}
	if CanDo(&out, Action{Type: ActT0Hire, DogID: 999999}, c).OK() {
		t.Error("不存在的候选不应可选")
	}
	if CanDo(&out, Action{Type: ActT0Start}, c).OK() {
		t.Error("已有候选时不应重复生成")
	}

	// S10-B / A233：录用一位后只移除该候选，可继续录用其余；全部处理完才 T0Done。
	id := out.T0Candidates[0].ID
	hired := mustDo(t, c, out, Action{Type: ActT0Hire, DogID: id})
	if len(hired.Dogs) != len(s.Dogs)+1 || hired.T0Done || len(hired.T0Candidates) != want-1 {
		t.Errorf("录用一位后 dogs=%d done=%v candidates=%d", len(hired.Dogs), hired.T0Done, len(hired.T0Candidates))
	}
	newDog := hired.Dogs[len(hired.Dogs)-1]
	if newDog.ID != id || newDog.StartsDay != hired.Day || !newDog.OnShift {
		t.Errorf("选聘的狗应当天上班：%d / %+v", id, newDog)
	}
	// 继续录用第二位与第三位，最后自动 T0Done
	cur := hired
	for i := 0; i < want-1; i++ {
		if len(cur.T0Candidates) == 0 {
			t.Fatalf("第 %d 位候选过早用完", i+2)
		}
		cur = mustDo(t, c, cur, Action{Type: ActT0Hire, DogID: cur.T0Candidates[0].ID})
	}
	if !cur.T0Done || len(cur.T0Candidates) != 0 || len(cur.Dogs) != len(s.Dogs)+want {
		t.Errorf("全部录用后 dogs=%d done=%v candidates=%d", len(cur.Dogs), cur.T0Done, len(cur.T0Candidates))
	}
	if CanDo(&cur, Action{Type: ActT0Hire, DogID: id}, c).OK() {
		t.Error("T-0 完成后不应再选聘")
	}

	skipped := mustDo(t, c, out, Action{Type: ActT0Skip})
	if len(skipped.Dogs) != len(s.Dogs) || !skipped.T0Done || len(skipped.T0Candidates) != 0 {
		t.Error("跳过不应改变员工名单")
	}
}

func TestDailyCupsEnabledRaisesSingleDogCap(t *testing.T) {
	c := loadTestConfig(t)
	fixedTraffic(c, 20)
	s := morningState(t, c, testDog(1, BreedTianyuan, TraitChill, 1))
	off := mustDo(t, c, s, Action{Type: ActOpenShop})
	c.Balance.DailyCupsEnabled = true
	s2 := morningState(t, c, testDog(1, BreedTianyuan, TraitChill, c.Balance.MaxStar))
	on := mustDo(t, c, s2, Action{Type: ActOpenShop})
	if on.Today.PerDog[0].Cups <= off.Today.PerDog[0].Cups {
		t.Errorf("满级狗的杯数上限应更高：%d <= %d", on.Today.PerDog[0].Cups, off.Today.PerDog[0].Cups)
	}
	if on.Today.LostBusy >= off.Today.LostBusy {
		t.Errorf("忙不过来的客人应减少：%d >= %d", on.Today.LostBusy, off.Today.LostBusy)
	}
	if on.Today.PerDog[0].Cups > c.Balance.DailyCupsByStar[len(c.Balance.DailyCupsByStar)-1] {
		t.Error("杯数不能超过配置上限")
	}
}
