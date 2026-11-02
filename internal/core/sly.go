package core

// 阴险狗（spec 3.9）：抢功、挑拨、前兆与调查。

// SlySteal 周结算第 2 步的"抢功"转移部分（3.9）：把 victim 本周 Week.Revenue 的 slySteal
// 从 victim.Week.BoardRevenue 移到 sly.Week.BoardRevenue。只改排行榜数字，不改营收和金币。
// 选谁做 victim 由周结算决定；本函数导出给验收用例 #11（ASSUMPTIONS A32）。不修改 *s。
func SlySteal(s *GameState, slyID, victimID uint32, c *Config) GameState {
	out := s.Clone()
	slySteal(&out, slyID, victimID, c)
	return out
}

func slySteal(s *GameState, slyID, victimID uint32, c *Config) {
	sly, victim := findDogPtr(s, slyID), findDogPtr(s, victimID)
	if sly == nil || victim == nil || slyID == victimID {
		return
	}
	amount := victim.Week.Revenue * c.Balance.SlySteal
	victim.Week.BoardRevenue -= amount
	sly.Week.BoardRevenue += amount
}

// stealVictim：本周和 sly 同班天数最多的同事（并列取 id 小的）；最多为 0 天时没有（A83）。
func stealVictim(s *GameState, slyID uint32) (uint32, bool) {
	best, bestDays := uint32(0), 0
	for i := range s.Dogs {
		id := s.Dogs[i].ID
		if id == slyID {
			continue
		}
		days := 0
		for _, day := range s.ShiftLog {
			if containsID(day, slyID) && containsID(day, id) {
				days++
			}
		}
		if days > bestDays || (days == bestDays && days > 0 && id < best) {
			best, bestDays = id, days
		}
	}
	return best, bestDays > 0
}

// weeklySly：周结算第 2 步。按狗的顺序，每只阴险狗先抢功，再以 slyIncite 概率挑拨（随机一只同事被投诉）。
func weeklySly(s *GameState, r *Rng, c *Config) {
	var slyIDs []uint32
	for i := range s.Dogs {
		if s.Dogs[i].Trait == TraitSly {
			slyIDs = append(slyIDs, s.Dogs[i].ID)
		}
	}
	for _, id := range slyIDs {
		if victim, ok := stealVictim(s, id); ok {
			slySteal(s, id, victim, c)
		}
		if !r.Chance(c.Balance.SlyIncite) {
			continue
		}
		var mates []int
		for i := range s.Dogs {
			if s.Dogs[i].ID != id {
				mates = append(mates, i)
			}
		}
		if len(mates) > 0 {
			complain(s, &s.Dogs[mates[r.NextInt(len(mates))]], c)
		}
	}
}

// hasEvidence：对 dogID 的三个前兆都满足（3.9）：
// ① 某同事近 evidenceComplaintDays 天被投诉 ≥ evidenceComplaints 次；
// ② 全店平均心情连续 evidenceMoodDays 天下降；
// ③ 上周（history 最后一条）它的排行榜营收比实际营收高 evidenceBoardRatio 以上。
func hasEvidence(s *GameState, dogID uint32, c *Config) bool {
	b := &c.Balance
	if findDogPtr(s, dogID) == nil {
		return false
	}
	mate := false
	for i := range s.Dogs {
		d := &s.Dogs[i]
		if d.ID == dogID {
			continue
		}
		n := int32(0)
		for _, day := range d.ComplaintsLog {
			if s.Day-day < b.EvidenceComplaintDays {
				n++
			}
		}
		if n >= b.EvidenceComplaints {
			mate = true
			break
		}
	}
	if !mate {
		return false
	}
	need := int(b.EvidenceMoodDays) + 1
	if len(s.MoodLog) < need {
		return false
	}
	log := s.MoodLog[len(s.MoodLog)-need:]
	for i := 1; i < len(log); i++ {
		if log[i] >= log[i-1] {
			return false
		}
	}
	if len(s.History) == 0 {
		return false
	}
	for _, w := range s.History[len(s.History)-1].PerDog {
		if w.DogID == dogID {
			return w.Board > w.Revenue*(1+b.EvidenceBoardRatio)
		}
	}
	return false
}

func containsID(ids []uint32, id uint32) bool {
	for _, x := range ids {
		if x == id {
			return true
		}
	}
	return false
}
