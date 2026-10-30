package acceptance

import (
	"testing"

	"wwgame/internal/core"
)

// #13、#16、#17、#18：阶段状态机与访客队列（spec 3.2、3.10、4.2）。

// #13 open 阶段发 hire → 返回 err.wrong_phase，ToJSON 与调用前相同
func TestA13_WrongPhase(t *testing.T) {
	cfg := loadCfg(t)
	s := newGame(t, cfg, testSeed)
	s.Phase = core.PhaseOpen
	appID := uint32(1)
	if len(s.Applicants) > 0 {
		appID = s.Applicants[0].Dog.ID
	}
	before := mustJSON(t, s)
	a := core.Action{Type: core.ActHire, ApplicantDogID: appID}

	if r := core.CanDo(&s, a, cfg); r.Key != core.ErrWrongPhase {
		t.Errorf("CanDo = %q, want %q", r.Key, core.ErrWrongPhase)
	}
	next, r := core.Apply(&s, a, cfg)
	if r.Key != core.ErrWrongPhase {
		t.Fatalf("Apply = %q, want %q", r.Key, core.ErrWrongPhase)
	}
	sameJSON(t, "Apply 返回的状态", mustJSON(t, next), before)
	sameJSON(t, "入参不得被修改", mustJSON(t, s), before)
}

// #16 morning 还有必答访客时发 openShop；evening 还有晚间访客时发 nextDay
// → 都返回 err.visitors_pending，状态不变；答复完后成功
func TestA16_VisitorsPending(t *testing.T) {
	cfg := loadCfg(t)
	d1 := makeDog(1, core.BreedTeddy, core.TraitWorkhorse, 1)
	d1.ContractWage = 100
	d2 := makeDog(2, core.BreedTianyuan, core.TraitChill, 1)
	d2.ContractWage = 80
	s := baseState(t, cfg, d1, d2)

	// 早晨：1 位必答访客（加薪请求，3.8）。
	mid := s.NextVisitorID
	s.NextVisitorID++
	s.Visitors = []core.Visitor{{
		ID: mid, Kind: core.VisitorRaise, Mandatory: true, Sprite: "dog:teddy", DogID: 1,
		Options: []string{core.OptRaiseAccept, core.OptRaiseRefuse}, DefaultOption: core.OptRaiseRefuse,
	}}
	before := mustJSON(t, s)
	next, r := core.Apply(&s, core.Action{Type: core.ActOpenShop}, cfg)
	if r.Key != core.ErrVisitorsPending {
		t.Fatalf("早晨 openShop = %q, want %q", r.Key, core.ErrVisitorsPending)
	}
	if r.Vars[core.VarPendingCount] != "1" {
		t.Errorf("变量 n = %q, want \"1\"", r.Vars[core.VarPendingCount])
	}
	sameJSON(t, "被拒绝后返回的状态", mustJSON(t, next), before)
	sameJSON(t, "入参不得被修改", mustJSON(t, s), before)

	s = mustApply(t, cfg, s, core.Action{Type: core.ActAnswer, VisitorID: mid, Option: core.OptRaiseRefuse})
	for _, v := range s.Visitors {
		if v.ID == mid {
			t.Fatal("答复后访客仍在队列中")
		}
	}
	s = mustApply(t, cfg, s, core.Action{Type: core.ActOpenShop})
	if s.Phase != core.PhaseOpen {
		t.Fatalf("openShop 后应为 open，实际 %q", s.Phase)
	}
	s = mustApply(t, cfg, s, core.Action{Type: core.ActFinishDay})
	if s.Phase != core.PhaseEvening {
		t.Fatalf("finishDay 后应为 evening，实际 %q", s.Phase)
	}

	// 打烊：先按默认答复内核自己生成的晚间访客，再放入 1 位晚间访客（挖角递辞呈，3.8）。
	s = answerAll(t, cfg, s, true)
	eid := s.NextVisitorID
	s.NextVisitorID++
	s.Visitors = append(s.Visitors, core.Visitor{
		ID: eid, Kind: core.VisitorPoach, Evening: true, Mandatory: true, Sprite: "dog:tianyuan", DogID: 2,
		Options: []string{core.OptPoachRetain, core.OptPoachFarewell}, DefaultOption: core.OptPoachFarewell,
	})
	before = mustJSON(t, s)
	next, r = core.Apply(&s, core.Action{Type: core.ActNextDay}, cfg)
	if r.Key != core.ErrVisitorsPending {
		t.Fatalf("打烊 nextDay = %q, want %q", r.Key, core.ErrVisitorsPending)
	}
	sameJSON(t, "被拒绝后返回的状态", mustJSON(t, next), before)
	sameJSON(t, "入参不得被修改", mustJSON(t, s), before)

	s = mustApply(t, cfg, s, core.Action{Type: core.ActAnswer, VisitorID: eid, Option: core.OptPoachRetain})
	s = mustApply(t, cfg, s, core.Action{Type: core.ActNextDay})
	if s.Phase != core.PhaseMorning || s.Day != 2 {
		t.Fatalf("nextDay 后应为第 2 天 morning，实际 phase=%q day=%d", s.Phase, s.Day)
	}
}

// #17 从第 1 天跑到第 7 天 evening，发 nextDay → 进入第 8 天 morning；
// yesterday.wages = 第 1 周 Σ contractWage；gold 已扣；history 多 1 条
func TestA17_WeeklyPayday(t *testing.T) {
	cfg := loadCfg(t)
	s := advance(cfg, newGame(t, cfg, testSeed), 6)
	if s.Phase != core.PhaseMorning || s.Day != 7 {
		t.Fatalf("6 次 AdvanceDay 后应为第 7 天 morning，实际 phase=%q day=%d", s.Phase, s.Day)
	}
	s = playToEvening(t, cfg, s)
	s = answerAll(t, cfg, s, true)

	var wages float64
	for _, d := range s.Dogs {
		wages += d.ContractWage
	}
	if wages <= 0 {
		t.Fatalf("第 1 周 Σ contractWage = %v，应 > 0", wages)
	}
	gold := s.Gold
	hist := len(s.History)

	s = mustApply(t, cfg, s, core.Action{Type: core.ActNextDay})
	if s.Phase != core.PhaseMorning || s.Day != 8 || s.Week != 2 {
		t.Fatalf("应进入第 2 周第 8 天 morning，实际 phase=%q day=%d week=%d", s.Phase, s.Day, s.Week)
	}
	if !s.HasYesterday {
		t.Error("hasYesterday 应为 true")
	}
	approx(t, s.Yesterday.Wages, wages)
	approx(t, s.Gold, gold-wages+s.Today.EventGold)
	if len(s.History) != hist+1 {
		t.Fatalf("history 条数 = %d, want %d", len(s.History), hist+1)
	}
	last := s.History[len(s.History)-1]
	if last.Week != 1 {
		t.Errorf("history 最后一条 week = %d, want 1", last.Week)
	}
	approx(t, last.Wages, wages)
}

// #18 某面试者 arrivalDay = 3 → 只在第 3 天早晨出现在 visitors；rejectApplicant 后之后都不出现；
// 任何一天早晨 when=morning 的访客 ≤ 3
func TestA18_ApplicantArrival(t *testing.T) {
	cfg := loadCfg(t)
	const maxMorning = 3

	countMorning := func(s core.GameState) int {
		n := 0
		for _, v := range s.Visitors {
			if !v.Evening {
				n++
			}
		}
		return n
	}
	hasApplicant := func(s core.GameState, id uint32) bool {
		for _, v := range s.Visitors {
			if v.Kind == core.VisitorApplicant && v.DogID == id {
				return true
			}
		}
		return false
	}

	t.Run("arrival_day_3", func(t *testing.T) {
		s := newGame(t, cfg, testSeed)
		id := s.NextDogID
		s.NextDogID++
		app := makeDog(id, core.BreedCorgi, core.TraitChill, 1)
		app.Name = "TestApp"
		app.OnShift = false
		app.StartsDay = 0
		app.HiredWeek = 0
		s.Applicants = []core.Applicant{{Dog: app, ArrivalDay: 3}}

		for day := int32(1); day <= 2; day++ {
			if s.Day != day {
				t.Fatalf("应为第 %d 天，实际 %d", day, s.Day)
			}
			if hasApplicant(s, id) {
				t.Fatalf("第 %d 天早晨不应出现该面试者", day)
			}
			s = advance(cfg, s, 1)
		}
		if s.Day != 3 || s.Phase != core.PhaseMorning {
			t.Fatalf("应为第 3 天 morning，实际 phase=%q day=%d", s.Phase, s.Day)
		}
		if !hasApplicant(s, id) {
			t.Fatal("第 3 天早晨该面试者应出现在 visitors")
		}
		s = mustApply(t, cfg, s, core.Action{Type: core.ActRejectApplicant, ApplicantDogID: id})
		if hasApplicant(s, id) {
			t.Fatal("rejectApplicant 后该面试者仍在 visitors")
		}
		for _, a := range s.Applicants {
			if a.Dog.ID == id {
				t.Fatal("rejectApplicant 后该面试者仍在 applicants")
			}
		}
		for i := 0; i < maxDays && s.Phase != core.PhaseEnded; i++ {
			s = core.AdvanceDay(&s, cfg)
			if s.Phase == core.PhaseMorning && hasApplicant(s, id) {
				t.Fatalf("第 %d 天早晨被请回的面试者又出现了", s.Day)
			}
		}
		requireEnded(t, s)
	})

	t.Run("max_morning_visitors", func(t *testing.T) {
		for seed := uint32(1); seed <= 5; seed++ {
			s := newGame(t, cfg, seed)
			for i := 0; i <= maxDays && s.Phase != core.PhaseEnded; i++ {
				if s.Phase == core.PhaseMorning && countMorning(s) > maxMorning {
					t.Fatalf("seed %d 第 %d 天早晨访客 %d 位，超过 %d", seed, s.Day, countMorning(s), maxMorning)
				}
				s = core.AdvanceDay(&s, cfg)
			}
			requireEnded(t, s)
		}
	})
}
