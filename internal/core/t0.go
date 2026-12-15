package core

// S8-b / v2.4 的 T-0 开局招聘（spec 3.8、7.5）：新局第一天开张前随机 3 只狗应聘，
// 玩家可选聘 1 只或跳过。候选放在 GameState 的独立字段，不占 Applicants / Visitors
// （maxApplicants=1 不变式、ui.maxVisitors=3）；只由 ActT0Start 触发，
// CreateGame 默认状态与 RNG 抽取次数完全不变（A158 双路径范式、A196）。

func canT0Start(s *GameState, c *Config) Reason {
	if s.Day != 1 {
		return reason(ErrWrongPhase)
	}
	if s.T0Done || len(s.T0Candidates) > 0 {
		return reason(ErrBadOption)
	}
	if c.Balance.T0CandidateCount <= 0 {
		return reason(ErrBadOption)
	}
	return Reason{}
}

func canT0Choose(s *GameState, a Action, c *Config) Reason {
	if s.Day != 1 {
		return reason(ErrWrongPhase)
	}
	if s.T0Done || len(s.T0Candidates) == 0 {
		return reason(ErrBadOption)
	}
	if a.Type == ActT0Hire {
		if findT0Candidate(s, a.DogID) == nil {
			return reason(ErrBadOption)
		}
		if staffFull(s, c) {
			return reason(ErrStaffFull)
		}
	}
	return Reason{}
}

func findT0Candidate(s *GameState, id uint32) *Dog {
	for i := range s.T0Candidates {
		if s.T0Candidates[i].ID == id {
			return &s.T0Candidates[i]
		}
	}
	return nil
}

// applyT0Start 用既有 newApplicant 的抽取顺序生成候选（品种 → 性格 → 名字 → 技能 → 星级 → 线索），
// 只消耗本次 Apply 的 Rng，不影响默认路径。
func applyT0Start(s *GameState, r *Rng, c *Config) {
	n := int(c.Balance.T0CandidateCount)
	s.T0Candidates = make([]Dog, 0, n)
	for i := 0; i < n; i++ {
		a := newApplicant(s, r, c)
		s.T0Candidates = append(s.T0Candidates, a.Dog)
	}
}

// applyT0Hire 录用一位候选：移除该候选、其余继续保留，可继续看可继续录（A233）。
// 只有全部候选用完（或玩家点「完成」发 ActT0Skip）才置 T0Done。
func applyT0Hire(s *GameState, a Action, c *Config) {
	idx := -1
	for i := range s.T0Candidates {
		if s.T0Candidates[i].ID == a.DogID {
			idx = i
			break
		}
	}
	if idx < 0 {
		return
	}
	joinDog(s, s.T0Candidates[idx], c)
	// T-0 在第 1 天开张前选聘，让它当天就能上班（joinDog 默认次日上班）。
	s.Dogs[len(s.Dogs)-1].StartsDay = s.Day
	s.T0Candidates = append(s.T0Candidates[:idx], s.T0Candidates[idx+1:]...)
	if len(s.T0Candidates) == 0 {
		s.T0Done = true
	}
}

func applyT0Skip(s *GameState) { finishT0(s) }

// T0Attr 返回候选的吸引力（展示用派生值，不写进状态、不消耗 rng）。
func T0Attr(s *GameState, id uint32, c *Config) float64 {
	d := findT0Candidate(s, id)
	if d == nil {
		return 0
	}
	return deriveDog(s, d, 0, shiftCount(s), c).Attr
}

// T0Wage 返回候选的期望周薪（展示用派生值，不写进状态、不消耗 rng）。
func T0Wage(s *GameState, id uint32, c *Config) float64 {
	d := findT0Candidate(s, id)
	if d == nil {
		return 0
	}
	return deriveDog(s, d, 0, shiftCount(s), c).ExpectedWage
}

func finishT0(s *GameState) {
	s.T0Candidates = []Dog{}
	s.T0Done = true
}
