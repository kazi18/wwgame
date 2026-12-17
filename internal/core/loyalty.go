package core

// v2.8 忠诚度规则：拒绝加薪、疲劳扣忠诚、周一主动离职、低忠诚分数惩罚、
// 放走违约金与 4 档涨薪。默认路径（LoyaltyEnabled=false）不触发。

import (
	"slices"
	"strconv"
)

const percentBase = 100

// loyaltyPenalty 低忠诚时咖啡分数扣 10 / 20（不叠加，取更严重档）。
func loyaltyPenalty(s *GameState, d *Dog, score float64, c *Config) float64 {
	if !c.Balance.LoyaltyEnabled {
		return score
	}
	b := &c.Balance
	switch {
	case d.Loyalty < b.LoyaltyScoreCritical:
		return score + b.LoyaltyScorePenaltyCrit
	case d.Loyalty < b.LoyaltyScoreLow:
		return score + b.LoyaltyScorePenaltyLow
	}
	return score
}

// loyaltyRefuseRaise：忠诚 > loyaltyStayAbove 一定不走，但有概率扣忠诚；
// 低忠诚时有概率离职，否则也扣忠诚（数值全在 balance.json）。
func loyaltyRefuseRaise(s *GameState, r *Rng, d *Dog, c *Config) {
	b := &c.Balance
	if !b.LoyaltyEnabled {
		addLoyalty(d, b.LoyaltyRefuseRaise, c)
		return
	}
	if d.Loyalty > b.LoyaltyStayAbove {
		if r.Chance(b.RaiseRefuseDropChance) {
			addLoyalty(d, b.LoyaltyRefuseRaise, c)
		}
		return
	}
	if r.Chance(b.RaiseRefuseLeaveChance) {
		removeDog(s, d.ID)
		s.Today.Notes = append(s.Today.Notes, NoteDogLeft)
		return
	}
	addLoyalty(d, b.LoyaltyRefuseRaise, c)
}

// weeklyLoyaltyQuit 每周一早晨：忠诚过低时按概率主动离职，至少保留 1 只狗。
func weeklyLoyaltyQuit(s *GameState, r *Rng, c *Config) {
	if !c.Balance.LoyaltyEnabled || (s.Day-1)%c.Balance.DaysPerWeek != 0 {
		return
	}
	b := &c.Balance
	var ids []uint32
	for i := range s.Dogs {
		if s.Dogs[i].Loyalty < b.LoyaltyQuitBelow {
			ids = append(ids, s.Dogs[i].ID)
		}
	}
	for _, id := range ids {
		if len(s.Dogs) <= 1 {
			break
		}
		if !r.Chance(b.LoyaltyQuitChance) {
			continue
		}
		removeDog(s, id)
		s.Today.Notes = append(s.Today.Notes, NoteDogLeft)
	}
}

// poachPenalty 玩家「接受」跳槽时，狗支付 2 周周薪的违约金给店。
func poachPenalty(s *GameState, d *Dog, c *Config) {
	if !c.Balance.LoyaltyEnabled {
		return
	}
	v := d.ContractWage * c.Balance.PoachPenaltyWeeks
	s.Gold += v
	s.Today.EventGold += v
	s.Today.Notes = append(s.Today.Notes, NotePoachPenalty)
}

func raisePercentKey(p float64) string {
	return strconv.Itoa(int(p))
}

func canRaiseChoice(s *GameState, a Action, c *Config) Reason {
	if !c.Balance.LoyaltyEnabled {
		return reason(ErrBadOption)
	}
	i := slices.IndexFunc(s.Visitors, func(v Visitor) bool { return v.ID == a.VisitorID })
	if i < 0 || s.Visitors[i].Evening || s.Visitors[i].Kind != VisitorRaise {
		return reason(ErrNoVisitor)
	}
	if !slices.Contains(c.Balance.RaisePercentOptions, a.RaisePercent) {
		return reason(ErrBadOption)
	}
	if findDogPtr(s, s.Visitors[i].DogID) == nil {
		return reason(ErrNoVisitor)
	}
	return Reason{}
}

func applyRaiseChoice(s *GameState, a Action, c *Config) {
	i := slices.IndexFunc(s.Visitors, func(v Visitor) bool { return v.ID == a.VisitorID })
	if i < 0 {
		return
	}
	id := s.Visitors[i].DogID
	removeVisitor(s, a.VisitorID)
	d := findDogPtr(s, id)
	if d == nil {
		return
	}
	d.ContractWage *= 1 + a.RaisePercent/percentBase
	addLoyalty(d, int32(c.Balance.RaiseLoyaltyByPercent[raisePercentKey(a.RaisePercent)]), c)
}
