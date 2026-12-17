package core

import "slices"

// 人事（spec 3.8）：编制与名片夹（全程固定 5）、唯一入职函数 joinDog、名片 = 完整档案、事件招人兜底。

func findDogPtr(s *GameState, id uint32) *Dog {
	for i := range s.Dogs {
		if s.Dogs[i].ID == id {
			return &s.Dogs[i]
		}
	}
	return nil
}

// staffCap / cardCap 只从 config 读（3.8，S3 提示词 5c）。
func staffCap(c *Config) int { return int(c.Balance.StaffCap) }
func cardCap(c *Config) int  { return int(c.Balance.CardCap) }

// staffFull：v2.5 / S10-B 老王商店的「扩编」只在正式流程支路放宽；
// ExtraStaff 默认 0，core 的 staffCap=5 不变式与 #21–#25 全部保持（A217）。
func staffFull(s *GameState, c *Config) bool {
	cap := staffCap(c)
	// 正式流程用老王商店的扩编上限（4→5→6→7→8）；默认路径 ReputationEnabled=false，
	// 仍用 staffCap=5，不变式与 #21–#25 全部保持（A217、A228）。
	if c.Balance.ReputationEnabled && s.StaffCapLive > 0 {
		cap = int(s.StaffCapLive)
	}
	return len(s.Dogs) >= cap
}
func cardsFull(s *GameState, c *Config) bool { return len(s.Cards) >= cardCap(c) }

// findCard 按名片里狗的 ID 定位（不用下标，3.8）。
func findCard(s *GameState, dogID uint32) int {
	return slices.IndexFunc(s.Cards, func(card Card) bool { return card.Dog.ID == dogID })
}

// joinDog 是唯一的入职函数（3.8）：录用、邀请名片、事件招人都必须调用它。前置：len(Dogs) < staffCap。
// 重置：心情 / 忠诚为开局值，合同工资 = 当时的期望工资，hiredWeek = 本周，startsDay = 次日，杯数清零，周统计清零；
// 另外清空投诉记录与临时修正，默认排班（ASSUMPTIONS A76、A96）。
// 保留：ID、Name、Breed、Trait、Shown、Drinks、Stars、Tell。
func joinDog(s *GameState, d Dog, c *Config) {
	joinDogAtWage(s, d, expectedWage(s, &d, 0, c), c)
}

// joinDogAtWage 是唯一的入职实现，合同工资可由议价支路指定（默认仍等于期望工资）。
func joinDogAtWage(s *GameState, d Dog, wage float64, c *Config) {
	b := &c.Balance
	d.Mood = b.StartMood
	d.Loyalty = b.StartLoyalty
	d.HiredWeek = s.Week
	d.StartsDay = s.Day + 1
	d.Cups = [DrinkCount]int32{}
	d.Week = WeekStat{}
	d.OnShift = true
	d.OnLeave = false
	d.Investigating = false
	d.ComplaintsLog = []int32{}
	d.AttrMods = []Mod{}
	d.SpeedMods = []Mod{}
	d.ContractWage = wage
	s.Dogs = append(s.Dogs, d)
}

// keepCard 把狗的完整记录收成名片，排在名片夹末尾（3.8）。前置：len(Cards) < cardCap。
func keepCard(s *GameState, d Dog, c *Config) {
	s.Cards = append(s.Cards, Card{Dog: d, Intent: c.Balance.IntentKeep, KeptDay: s.Day})
}

// recruitFromEvent 事件招人（door_shiba、越狱狗自首后归来）编制已满时的兜底（3.8）：
// 员工 < 5 → joinDog；员工 = 5 且名片 < 5 → 自动收成名片（Intent = 100，记一笔）；两者都满 → 它离开（记一笔）。
// 返回是否入职。S5 的 scripted 事件调用。
func recruitFromEvent(s *GameState, d Dog, c *Config) bool {
	switch {
	case !staffFull(s, c):
		joinDog(s, d, c)
		return true
	case !cardsFull(s, c):
		keepCard(s, d, c)
		s.Today.Notes = append(s.Today.Notes, NoteRecruitToCard)
	default:
		s.Today.Notes = append(s.Today.Notes, NoteRecruitLeft)
	}
	return false
}

// removeDog：离职 / 裁员，编制当场空出。同时移除它相关的访客（今天的和排队中的）。
func removeDog(s *GameState, id uint32) {
	romanceDogLeft(s, id)
	s.Dogs = slices.DeleteFunc(s.Dogs, func(d Dog) bool { return d.ID == id })
	notFor := func(v Visitor) bool { return v.DogID == id && v.Kind != VisitorApplicant }
	s.Visitors = slices.DeleteFunc(s.Visitors, notFor)
	s.Queue = slices.DeleteFunc(s.Queue, notFor)
}

func removeVisitor(s *GameState, id uint32) {
	s.Visitors = slices.DeleteFunc(s.Visitors, func(v Visitor) bool { return v.ID == id })
}

// applicantVisitor：今天在柜台前的该面试者访客。
func applicantVisitor(s *GameState, dogID uint32) (Visitor, bool) {
	for _, v := range s.Visitors {
		if v.Kind == VisitorApplicant && v.DogID == dogID {
			return v, true
		}
	}
	return Visitor{}, false
}

// takeApplicant：答复面试者访客（录用 / 收名片 / 请回都会答复掉它），从 Applicants 移除并返回它的 Dog。
func takeApplicant(s *GameState, dogID uint32) (Dog, bool) {
	v, ok := applicantVisitor(s, dogID)
	if !ok {
		return Dog{}, false
	}
	removeVisitor(s, v.ID)
	i := slices.IndexFunc(s.Applicants, func(a Applicant) bool { return a.Dog.ID == dogID })
	if i < 0 {
		return Dog{}, false
	}
	d := s.Applicants[i].Dog
	if t := s.Applicants[i].Tell; t != "" && !slices.Contains(s.SeenTells, t) {
		s.SeenTells = append(s.SeenTells, t) // 点亮识狗手册（3.9）
	}
	s.Applicants = slices.Delete(s.Applicants, i, i+1)
	return d, true
}

// cardsScandal：罢工或"裁员不赔"时所有名片意向度一次性 + intentScandal（负数），降到 0 的作废（3.8）。
func cardsScandal(s *GameState, c *Config) {
	for i := range s.Cards {
		s.Cards[i].Intent = ClampStat(s.Cards[i].Intent+c.Balance.IntentScandal, c)
	}
	dropExpiredCards(s)
}

// dropExpiredCards：意向度降到 0 的名片作废，账本 notes 记一笔。
func dropExpiredCards(s *GameState) {
	n := len(s.Cards)
	s.Cards = slices.DeleteFunc(s.Cards, func(card Card) bool {
		if card.Intent <= 0 {
			jailbreakCardLost(s, card.Dog.ID)
			return true
		}
		return false
	})
	if len(s.Cards) < n {
		s.Today.Notes = append(s.Today.Notes, NoteCardExpired)
	}
}

// ---------------------------------------------------------------- 操作的执行（前置条件已由 CanDo 检查）

func doHire(s *GameState, a Action, r *Rng, c *Config) {
	if d, ok := takeApplicant(s, a.ApplicantDogID); ok {
		joinDog(s, d, c)
		jailbreakOnJoin(s, d.ID, r, c)
	}
}

func doKeepCard(s *GameState, a Action, c *Config) {
	if d, ok := takeApplicant(s, a.ApplicantDogID); ok {
		keepCard(s, d, c)
	}
}

func doReject(s *GameState, a Action) {
	takeApplicant(s, a.ApplicantDogID)
}

// doInvite：名片移除；rng() × statMax < intent → joinDog（同一只狗）；否则它拒绝，名片作废（3.8）。
func doInvite(s *GameState, a Action, r *Rng, c *Config) {
	i := findCard(s, a.CardDogID)
	card := s.Cards[i]
	s.Cards = slices.Delete(s.Cards, i, i+1)
	if r.Next01()*float64(c.Balance.StatMax) < float64(card.Intent) {
		joinDog(s, card.Dog, c)
		jailbreakOnJoin(s, card.Dog.ID, r, c)
	} else {
		s.Today.Notes = append(s.Today.Notes, NoteCardDeclined)
		jailbreakCardLost(s, card.Dog.ID)
	}
}

// doDiscard：直接移除该名片，无任何其他影响（3.8）。
func doDiscard(s *GameState, a Action) {
	i := findCard(s, a.CardDogID)
	s.Cards = slices.Delete(s.Cards, i, i+1)
	jailbreakCardLost(s, a.CardDogID)
}

// doFire：pay = true 扣 firePayMul × contractWage（记入 today.eventGold，A82）；
// pay = false → 工会怒气 + rageFireNoPay，名片意向度丑闻。当场生效，编制当场空出（3.8）。
func doFire(s *GameState, a Action, c *Config) {
	d := findDogPtr(s, a.DogID)
	if d == nil {
		return
	}
	if a.Flag {
		pay := c.Balance.FirePayMul * d.ContractWage
		s.Gold -= pay
		s.Today.EventGold -= pay
		s.Today.Notes = append(s.Today.Notes, NoteFiredPaid)
	} else {
		s.UnionRage = ClampStat(s.UnionRage+c.Balance.RageFireNoPay, c)
		s.Today.Notes = append(s.Today.Notes, NoteFiredUnpaid)
		cardsScandal(s, c)
	}
	removeDog(s, a.DogID)
}

// doInvestigate：当天它不能上班，次日早晨 shownTrait = trait（3.9）。
func doInvestigate(s *GameState, a Action) {
	if d := findDogPtr(s, a.DogID); d != nil {
		d.Investigating = true
	}
}

func setFlag(s *GameState, key string) {
	if s.Flags == nil {
		s.Flags = map[string]int32{}
	}
	s.Flags[key] = 1
}
