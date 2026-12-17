package core

import (
	"slices"
	"strconv"
)

// CanDo / Apply（spec 2.5、3.2 阶段表、4.2 前置条件）。不允许时 Apply 返回 s.Clone() 与非空 Reason，不改状态。

func reason(key string) Reason { return Reason{Key: key} }

// phaseAllows：3.2 的阶段表。discardCard 在 morning / open / evening 都可用。
func phaseAllows(p Phase, t ActionType) bool {
	switch p {
	case PhaseMorning:
		switch t {
		case ActAnswer, ActHire, ActKeepCard, ActRejectApplicant, ActSetShift, ActInvestigate,
			ActFire, ActInviteCard, ActDiscardCard, ActOpenShop,
			ActT0Start, ActT0Hire, ActT0Skip, ActShopBuy,
			ActMenuInit, ActToggleMenu, ActOfferWage, ActReport, ActRaiseChoice:
			return true
		}
	case PhaseOpen:
		return t == ActFinishDay || t == ActDiscardCard || t == ActServe
	case PhaseEvening:
		return t == ActAnswer || t == ActDiscardCard || t == ActNextDay || t == ActShopBuy ||
			t == ActSetShift // v2.5：打烊后弹窗安排明天休息（A237）
	}
	return false
}

// CanDo 判断操作是否允许。
func CanDo(s *GameState, a Action, c *Config) Reason {
	if !phaseAllows(s.Phase, a.Type) {
		return reason(ErrWrongPhase)
	}
	switch a.Type {
	case ActAnswer:
		return canAnswer(s, a, c)
	case ActHire, ActKeepCard, ActRejectApplicant:
		if _, ok := applicantVisitor(s, a.ApplicantDogID); !ok {
			return reason(ErrNotToday)
		}
		if a.Type == ActHire && staffFull(s, c) {
			return reason(ErrStaffFull)
		}
		if a.Type == ActKeepCard && cardsFull(s, c) {
			return reason(ErrCardsFull)
		}
	case ActSetShift:
		d := findDogPtr(s, a.DogID)
		switch {
		case d == nil:
			return reason(ErrNoDog)
		case a.Flag && (d.OnLeave || d.Investigating):
			return reason(ErrOnLeave)
		case a.Flag && d.StartsDay > s.Day:
			return reason(ErrNotStarted)
		}
	case ActInvestigate:
		d := findDogPtr(s, a.DogID)
		if d == nil {
			return reason(ErrNoDog)
		}
		if d.Investigating || !hasEvidence(s, a.DogID, c) {
			return reason(ErrNoEvidence)
		}
	case ActFire:
		if findDogPtr(s, a.DogID) == nil {
			return reason(ErrNoDog)
		}
		if len(s.Dogs) <= 1 {
			return reason(ErrLastDog)
		}
	case ActInviteCard:
		if findCard(s, a.CardDogID) < 0 {
			return reason(ErrNoCard)
		}
		if staffFull(s, c) {
			return reason(ErrStaffFull)
		}
	case ActDiscardCard:
		if findCard(s, a.CardDogID) < 0 {
			return reason(ErrNoCard)
		}
	case ActOpenShop:
		if n := pendingCount(s, false); n > 0 {
			return pending(n)
		}
		if r := canOpenMenu(s, c); !r.OK() {
			return r
		}
		if shiftCount(s) == 0 && anyCanWork(s) { // Q1：没有一只狗能上班时允许空店营业
			return reason(ErrNoStaff)
		}
	case ActNextDay:
		if n := pendingCount(s, true); n > 0 {
			return pending(n)
		}
	case ActServe:
		return canServe(s, a, c)
	case ActT0Start:
		return canT0Start(s, c)
	case ActT0Hire, ActT0Skip:
		return canT0Choose(s, a, c)
	case ActShopBuy:
		return canBuyShop(s, a, c)
	case ActMenuInit:
		return canMenuInit(s, c)
	case ActToggleMenu:
		return canToggleMenu(s, a, c)
	case ActOfferWage:
		return canOffer(s, a, c)
	case ActReport:
		return canReport(s, a, c)
	case ActRaiseChoice:
		return canRaiseChoice(s, a, c)
	}
	return Reason{}
}

func pending(n int) Reason {
	return Reason{Key: ErrVisitorsPending, Vars: map[string]string{VarPendingCount: strconv.Itoa(n)}}
}

func anyCanWork(s *GameState) bool {
	return slices.ContainsFunc(s.Dogs, func(d Dog) bool { return canWork(s, &d) })
}

// canAnswer：访客存在且属于当前阶段（err.no_visitor）；面试者只能用 hire / keepCard / rejectApplicant，
// 选项必须在 Options 中（err.bad_option）；事件的 needDog 选项要带 dogId，且该狗今天能上班（err.need_dog，A124）。
func canAnswer(s *GameState, a Action, c *Config) Reason {
	i := slices.IndexFunc(s.Visitors, func(v Visitor) bool { return v.ID == a.VisitorID })
	if i < 0 || s.Visitors[i].Evening != (s.Phase == PhaseEvening) {
		return reason(ErrNoVisitor)
	}
	v := s.Visitors[i]
	if v.Kind == VisitorApplicant || !slices.Contains(v.Options, a.Option) {
		return reason(ErrBadOption)
	}
	if v.Kind == VisitorEvent && optionNeedsDog(v.EventID, a.Option, c) {
		if d := findDogPtr(s, a.DogID); d == nil || !canWork(s, d) {
			return reason(ErrNeedDog)
		}
	}
	return Reason{}
}

func optionNeedsDog(eventID, option string, c *Config) bool {
	ev, ok := findEvent(c, eventID)
	if !ok {
		return false
	}
	i := slices.IndexFunc(ev.Options, func(o EventOption) bool { return o.LabelKey == option })
	return i >= 0 && ev.Options[i].NeedDog
}

// Apply 执行操作；不修改 *s，返回深拷贝后的新状态。
func Apply(s *GameState, a Action, c *Config) (GameState, Reason) {
	if r := CanDo(s, a, c); !r.OK() {
		return s.Clone(), r
	}
	out := s.Clone()
	ns := &out
	r := Rng{State: ns.RngState}
	switch a.Type {
	case ActAnswer:
		i := slices.IndexFunc(ns.Visitors, func(v Visitor) bool { return v.ID == a.VisitorID })
		resolveVisitor(ns, &r, ns.Visitors[i], a.Option, a.DogID, c)
	case ActHire:
		doHire(ns, a, &r, c)
	case ActKeepCard:
		doKeepCard(ns, a, c)
	case ActRejectApplicant:
		doReject(ns, a)
	case ActSetShift:
		findDogPtr(ns, a.DogID).OnShift = a.Flag
	case ActInvestigate:
		doInvestigate(ns, a)
	case ActFire:
		doFire(ns, a, c)
	case ActInviteCard:
		doInvite(ns, a, &r, c)
	case ActDiscardCard:
		doDiscard(ns, a)
	case ActOpenShop:
		openShop(ns, &r, c)
	case ActFinishDay:
		finishDay(ns, &r, c)
	case ActNextDay:
		nextDay(ns, &r, c)
	case ActServe:
		applyServe(ns, a, c)
	case ActT0Start:
		applyT0Start(ns, &r, c)
	case ActT0Hire:
		applyT0Hire(ns, a, c)
	case ActT0Skip:
		applyT0Skip(ns)
	case ActShopBuy:
		applyBuyShop(ns, a, c)
	case ActMenuInit:
		applyMenuInit(ns, c)
	case ActToggleMenu:
		doToggleMenu(ns, a, c)
	case ActOfferWage:
		doOffer(ns, a, &r, c)
	case ActReport:
		doReport(ns, a, c)
	case ActRaiseChoice:
		applyRaiseChoice(ns, a, c)
	}
	ns.RngState = r.State
	debugAssertInvariants(ns, c)
	return out, Reason{}
}
