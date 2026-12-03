package core

// 办公室恋情（spec 3.12；ASSUMPTIONS A131）。与 core 同包，见 spec 3.12 的 scripted 说明。

const romancePairSize = 2

// scriptedRomance 是 spec 3.12 规定的 scripted 入口（传入的 s 已是副本）：
// 晨报抽中 EVT_ROMANCE 时，在员工中等概率不放回抽 2 只，并挂起 romanceDays 天后的分手判定。
func scriptedRomance(s GameState, r *Rng, c *Config) GameState {
	if len(s.Dogs) < romancePairSize || s.Flags[FlagRomanceActive] != 0 {
		return s
	}
	n := len(s.Dogs)
	i := r.NextInt(n)
	j := r.NextInt(n - 1)
	if j >= i {
		j++
	}
	s.Scripted.RomanceA = s.Dogs[i].ID
	s.Scripted.RomanceB = s.Dogs[j].ID
	setFlagValue(&s, FlagRomanceActive, 1)
	s.Pending = append(s.Pending, Pending{
		Kind: PendRomance, EventID: EvtRomance, Day: s.Day + c.Balance.RomanceDays,
	})
	return s
}

// romanceSpeedMul：两只狗同一天都当班时，各自出品速度 ×romanceSpeedMul；否则 ×1。
func romanceSpeedMul(s *GameState, d *Dog, c *Config) float64 {
	a, b := s.Scripted.RomanceA, s.Scripted.RomanceB
	if a == 0 || b == 0 || s.Flags[FlagRomanceActive] == 0 || (d.ID != a && d.ID != b) {
		return 1
	}
	da, db := findDogPtr(s, a), findDogPtr(s, b)
	if da == nil || db == nil || !onShift(s, da) || !onShift(s, db) {
		return 1
	}
	return c.Balance.RomanceSpeedMul
}

// romanceDogLeft：任一方离职即解除关系。
func romanceDogLeft(s *GameState, id uint32) {
	if id == 0 || (id != s.Scripted.RomanceA && id != s.Scripted.RomanceB) {
		return
	}
	clearRomance(s)
}

func clearRomance(s *GameState) {
	s.Scripted.RomanceA, s.Scripted.RomanceB = 0, 0
	clearFlag(s, FlagRomanceActive)
}

// romancePending：romanceDays 天后判定一次分手（3.12）。命中则两只心情各 −40 并解除关系。
func romancePending(s *GameState, r *Rng, c *Config) {
	takeDue(s, PendRomance, func(p Pending) {
		if s.Scripted.RomanceA == 0 || s.Scripted.RomanceB == 0 {
			return
		}
		if !r.Chance(c.Balance.RomanceBreakup) {
			return
		}
		for _, id := range []uint32{s.Scripted.RomanceA, s.Scripted.RomanceB} {
			if d := findDogPtr(s, id); d != nil {
				addMood(d, c.Balance.RomanceBreakupMood, c)
			}
		}
		s.Today.Notes = append(s.Today.Notes, NoteRomanceBreakup)
		clearRomance(s)
	})
}
