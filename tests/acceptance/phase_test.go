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

// #18（v2.2 重写）固定种子 1–20，每天对面试者选"请回"，跑满 56 天：
// 第 1 天没有面试者；每天早晨面试者 ≤ 1 位；面试者只在当天出现、次日 Applicants 为空；
// 任何一天早晨 when=morning 的访客 ≤ 3；在"顺延 + 周结算访客 < 3"的天数里，出现面试者的比例在 0.5 ± 0.05
func TestA18_ApplicantArrival(t *testing.T) {
	cfg := loadCfg(t)
	const maxMorning = 3
	eligible, withApplicant := 0, 0

	for seed := uint32(1); seed <= 20; seed++ {
		s := newGame(t, cfg, seed)
		var prevApplicant uint32
		for day := 1; day <= maxDays && s.Phase != core.PhaseEnded; day++ {
			if s.Phase != core.PhaseMorning || s.Day != int32(day) {
				t.Fatalf("seed %d：应为第 %d 天 morning，实际 phase=%q day=%d", seed, day, s.Phase, s.Day)
			}
			morning, applicants, others := 0, 0, 0
			var appID uint32
			for _, v := range s.Visitors {
				if v.Evening {
					continue
				}
				morning++
				if v.Kind == core.VisitorApplicant {
					applicants++
					appID = v.DogID
				} else {
					others++
				}
			}
			if morning > maxMorning {
				t.Fatalf("seed %d 第 %d 天早晨访客 %d 位，超过 %d", seed, day, morning, maxMorning)
			}
			if applicants > 1 || len(s.Applicants) > 1 {
				t.Fatalf("seed %d 第 %d 天面试者 %d 位（applicants %d），每天最多 1 位", seed, day, applicants, len(s.Applicants))
			}
			if len(s.Applicants) != applicants {
				t.Fatalf("seed %d 第 %d 天 Applicants %d 个，但面试者访客 %d 位", seed, day, len(s.Applicants), applicants)
			}
			if day == 1 && applicants != 0 {
				t.Fatalf("seed %d：第 1 天不应有面试者", seed)
			}
			if prevApplicant != 0 && appID == prevApplicant {
				t.Fatalf("seed %d 第 %d 天：昨天的面试者 %d 又出现了", seed, day, appID)
			}
			if day >= 2 && others < maxMorning {
				eligible++
				if applicants == 1 {
					withApplicant++
				}
			}

			// 早晨：面试者一律请回，其余访客按默认；然后跑完这一天
			s = playToEvening(t, cfg, s)
			if len(s.Applicants) != 0 {
				t.Fatalf("seed %d 第 %d 天：请回后 Applicants 应为空", seed, day)
			}
			s = finishEvening(t, cfg, s)
			if s.Phase != core.PhaseEnded && len(s.Applicants) > 1 {
				t.Fatalf("seed %d 第 %d 天早晨 Applicants = %d", seed, s.Day, len(s.Applicants))
			}
			prevApplicant = appID
		}
		requireEnded(t, s)
	}
	if eligible == 0 {
		t.Fatal("没有可统计的天数")
	}
	ratio := float64(withApplicant) / float64(eligible)
	if ratio < 0.45 || ratio > 0.55 {
		t.Errorf("面试者出现比例 %.3f（%d / %d 天），应在 0.5 ± 0.05", ratio, withApplicant, eligible)
	}
}
