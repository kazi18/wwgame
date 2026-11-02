package core

import "math"

// 心情、忠诚、投诉、请假（spec 3.7）。所有修改后都截断到 [statMin, statMax]。

// addMood / addLoyalty 修改并截断。
func addMood(d *Dog, delta int32, c *Config)    { d.Mood = ClampStat(d.Mood+delta, c) }
func addLoyalty(d *Dog, delta int32, c *Config) { d.Loyalty = ClampStat(d.Loyalty+delta, c) }

// workMoodDelta：上班一天的心情变化 = moodWorkCost × 性格 moodCostMul × 品种 moodCostMul，
// 四舍五入（远离零，math.Round）：劳模 −7.5 → −8，田园犬 −3.5 → −4，两者相乘 −5.25 → −5（A77）。
func workMoodDelta(d *Dog, c *Config) int32 {
	mul := 1.0
	if t, ok := findTrait(c, d.Trait); ok {
		mul *= t.Effects.MoodCostMul
	}
	if b, ok := findBreed(c, d.Breed); ok {
		mul *= b.Perk.MoodCostMul
	}
	return int32(math.Round(float64(c.Balance.MoodWorkCost) * mul))
}

// complain：被投诉（3.7）。心情 + complaintMood（性格可覆盖：玻璃心 −30）；记录当天；
// 玻璃心累计被投诉 ≥ fragileRevealComplaints 次后自动揭穿（3.9）。
func complain(s *GameState, d *Dog, c *Config) {
	delta := c.Balance.ComplaintMood
	if t, ok := findTrait(c, d.Trait); ok && t.Effects.ComplaintMood != nil {
		delta = *t.Effects.ComplaintMood
	}
	addMood(d, delta, c)
	d.ComplaintsLog = append(d.ComplaintsLog, s.Day)
	if d.Trait == TraitFragile && int32(len(d.ComplaintsLog)) >= c.Balance.FragileRevealComplaints {
		d.Shown = Shown(d.Trait)
	}
}

// leaveChance：心情 < lowMood 时的请假概率（玻璃心 30%，其余 leaveChance）。
func leaveChance(d *Dog, c *Config) float64 {
	if t, ok := findTrait(c, d.Trait); ok && t.Effects.LeaveChance != nil {
		return *t.Effects.LeaveChance
	}
	return c.Balance.LeaveChance
}

// rollLeaves：早晨第 ⑤ 步。已到上班日、不在调查中的狗，心情 < lowMood 时按概率请假（按狗的顺序抽）。
// 请假当天不能排班，计入 today.leaves；排班本身保留（A76）。
func rollLeaves(s *GameState, r *Rng, c *Config) {
	for i := range s.Dogs {
		d := &s.Dogs[i]
		d.OnLeave = false
		if d.StartsDay > s.Day || d.Investigating || d.Mood >= c.Balance.LowMood {
			continue
		}
		if r.Chance(leaveChance(d, c)) {
			d.OnLeave = true
			s.Today.Leaves = append(s.Today.Leaves, d.ID)
		}
	}
}

// settleMoods：营业结束后（3.6 末尾、3.7）。上班的狗扣心情，同班有高情商（不含自己）再 +eqAura（不叠加）；
// 休息的狗（排了休息、未请假、不在调查中、已到上班日）+moodRestGain；请假 / 调查 / 未到上班日的不变（A78）。
func settleMoods(s *GameState, c *Config) {
	auraIDs := 0
	var auraDog uint32
	for i := range s.Dogs {
		d := &s.Dogs[i]
		if onShift(s, d) && hasAura(d, c) {
			auraIDs++
			auraDog = d.ID
		}
	}
	for i := range s.Dogs {
		d := &s.Dogs[i]
		switch {
		case onShift(s, d):
			delta := workMoodDelta(d, c)
			if auraIDs > 1 || (auraIDs == 1 && auraDog != d.ID) {
				delta += c.Balance.EqAura
			}
			addMood(d, delta, c)
		case canWork(s, d):
			addMood(d, c.Balance.MoodRestGain, c)
		}
	}
}

func hasAura(d *Dog, c *Config) bool {
	t, ok := findTrait(c, d.Trait)
	return ok && t.Effects.Aura
}

// recordShopMood：营业后记录全店平均心情（前兆 ②），只保留最近 evidenceMoodDays + 1 天。
func recordShopMood(s *GameState, c *Config) {
	if len(s.Dogs) == 0 {
		return
	}
	sum := 0.0
	for i := range s.Dogs {
		sum += float64(s.Dogs[i].Mood)
	}
	s.MoodLog = append(s.MoodLog, sum/float64(len(s.Dogs)))
	if keep := int(c.Balance.EvidenceMoodDays) + 1; len(s.MoodLog) > keep {
		s.MoodLog = append([]float64(nil), s.MoodLog[len(s.MoodLog)-keep:]...)
	}
}

// weeklyLoyalty：周结算第 5 步的忠诚与工会怒气（3.7）。expected 为重算后的期望工资。
func weeklyLoyalty(s *GameState, d *Dog, expected float64, c *Config) {
	b := &c.Balance
	switch {
	case d.ContractWage >= expected:
		addLoyalty(d, b.LoyaltyFairPay, c)
	case d.ContractWage < expected*b.UnderpayRatio:
		addLoyalty(d, b.LoyaltyUnderpay, c)
		s.UnionRage = ClampStat(s.UnionRage+b.RageUnderpay, c)
	}
}
