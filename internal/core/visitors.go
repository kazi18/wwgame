package core

import "slices"

// 柜台访客（spec 3.8、3.10）：队列、上限、顺延、非事件访客的答复。

func newVisitor(s *GameState, kind, sprite, line string, d *Dog, options []string) Visitor {
	v := Visitor{
		ID:            s.NextVisitorID,
		Kind:          kind,
		Mandatory:     true, // 早晨访客一律必答（A35）
		Sprite:        sprite,
		LineKey:       line,
		Vars:          map[string]string{},
		Options:       options,
		DefaultOption: options[len(options)-1], // 每组最后一个为默认（A35）
	}
	s.NextVisitorID++
	if d != nil {
		v.DogID = d.ID
		v.Vars[VarName] = d.Name
		if sprite == "" {
			v.Sprite = SpriteDogPrefix + string(d.Breed)
		}
	}
	return v
}

func applicantVisitorFor(s *GameState, a *Applicant) Visitor {
	v := newVisitor(s, VisitorApplicant, "", LineApplicant, &a.Dog, []string{OptHire, OptKeepCard, OptReject})
	v.ExpiresDay = s.Day
	v.Tell = a.Tell
	return v
}

// hasPendingVisitor：kind 类、关于 dogID 的访客已在今天的柜台或排队中（防重复，A84）。dogID = 0 时只看 kind。
func hasPendingVisitor(s *GameState, kind string, dogID uint32) bool {
	match := func(v Visitor) bool { return v.Kind == kind && (dogID == 0 || v.DogID == dogID) }
	return slices.ContainsFunc(s.Visitors, match) || slices.ContainsFunc(s.Queue, match)
}

// dogVisitorKinds 是和某只员工狗绑定的访客；狗离职后这些访客作废。
func dogBound(v Visitor) bool {
	switch v.Kind {
	case VisitorRaise, VisitorPoach, VisitorResign, VisitorTopSeller:
		return true
	}
	return false
}

// buildMorningVisitors：早晨第 ⑥ 步（3.8、3.10）。顺序 = 顺延的旧访客 → 周结算生成的访客（两者都在 Queue 中，
// 按入队顺序）→ 今天的面试者（0 或 1 位）→ 今天晨报抽到的事件访客。最多 ui.maxVisitors 位，多出的回到 Queue。
// 面试判定：第 1 天不判定（CreateGame 不调用本函数）；前两类已占满 maxVisitors 时不调用 rng；
// 否则 rng() < applicantChance → 生成 1 位面试者。面试者只在当天出现，不顺延（昨天的 Applicants 一律清空）。
func buildMorningVisitors(s *GameState, r *Rng, events []Visitor, c *Config) {
	var list []Visitor
	for _, v := range s.Queue {
		if dogBound(v) && findDogPtr(s, v.DogID) == nil {
			continue
		}
		if (v.Kind == VisitorEvent || v.Kind == VisitorScripted) && v.ExpiresDay < s.Day { // 顺延到过期：按 default 结算（3.10，A125）
			resolveVisitor(s, r, v, v.DefaultOption, 0, c)
			s.Today.Notes = append(s.Today.Notes, NoteEventExpired)
			continue
		}
		list = append(list, v)
	}
	s.Queue = []Visitor{}
	s.Applicants = []Applicant{}
	limit := int(c.UI.MaxVisitors)
	if s.Day > 1 && len(list) < limit && r.Chance(c.Balance.ApplicantChance) {
		a := newApplicant(s, r, c)
		s.Applicants = append(s.Applicants, a)
		list = append(list, applicantVisitorFor(s, &s.Applicants[0]))
	}
	list = append(list, events...)
	s.Visitors = []Visitor{}
	for i, v := range list {
		if i < limit {
			s.Visitors = append(s.Visitors, v)
		} else {
			s.Queue = append(s.Queue, v)
		}
	}
}

// pendingCount：还没答复的、当前阶段的必答访客数。
func pendingCount(s *GameState, evening bool) int {
	n := 0
	for _, v := range s.Visitors {
		if v.Evening == evening && (evening || v.Mandatory) {
			n++
		}
	}
	return n
}

// resolveVisitor：执行访客选项的效果，并把它从柜台移除（3.8、3.13）。面试者不走这里（用 hire / keepCard / rejectApplicant）。
func resolveVisitor(s *GameState, r *Rng, v Visitor, option string, dogID uint32, c *Config) {
	removeVisitor(s, v.ID)
	b := &c.Balance
	d := findDogPtr(s, v.DogID)
	switch v.Kind {
	case VisitorRaise:
		if d == nil {
			return
		}
		if option == OptRaiseAccept {
			d.ContractWage = expectedWage(s, d, weeksEmployed(s, d), c)
		} else {
			loyaltyRefuseRaise(s, r, d, c)
		}
	case VisitorPoach, VisitorResign:
		if d == nil {
			return
		}
		if option == OptPoachRetain {
			d.ContractWage *= 1 + b.PoachRetainRaise
			addLoyalty(d, b.PoachRetainLoyalty, c)
		} else {
			if v.Kind == VisitorPoach {
				poachPenalty(s, d, c)
			}
			removeDog(s, d.ID)
			s.Today.Notes = append(s.Today.Notes, NoteDogLeft)
		}
	case VisitorTopSeller:
		if d == nil {
			return
		}
		if option == OptTopKeep {
			d.ContractWage *= 1 + b.TopSellerRaise
		} else {
			poachPenalty(s, d, c)
			removeDog(s, d.ID)
			s.Today.Notes = append(s.Today.Notes, NoteDogLeft)
		}
	case VisitorUnion:
		if option == OptUnionNegotiate {
			unionNegotiate(s, c)
		} else {
			unionResist(s, c)
		}
	case VisitorEvent:
		resolveEvent(s, r, v, option, dogID, c)
	case VisitorScripted:
		scriptedResolveVisitor(s, v, option, c)
	case VisitorCrisis, VisitorNotice:
		// 危机的效果在周结算第 9 步已生效，会计只是来通知（A86）；事件结果通报只是通知
	}
}

// unionNegotiate：所有合同工资提到 ≥ 期望工资，怒气清零，永久客流 × unionTrafficMul，设 flag good_shop（3.8）。
func unionNegotiate(s *GameState, c *Config) {
	for i := range s.Dogs {
		d := &s.Dogs[i]
		if w := expectedWage(s, d, weeksEmployed(s, d), c); d.ContractWage < w {
			d.ContractWage = w
		}
	}
	s.UnionRage = 0
	clearFlag(s, FlagUnionFlyer)
	s.Effects = append(s.Effects, Effect{
		Type: effTrafficMul, Target: VisitorUnion, Value: c.Balance.UnionTrafficMul,
		DaysLeft: permanentDays, StartsDay: s.Day,
	})
	setFlag(s, FlagGoodShop)
}

// unionResist：接下来 strikeDays 个营业日罢工（客流为 0），怒气降到 rageAfterStrike，名片意向度丑闻（3.8、A87）。
func unionResist(s *GameState, c *Config) {
	s.StrikeDaysLeft = c.Balance.StrikeDays
	s.UnionRage = ClampStat(c.Balance.RageAfterStrike, c)
	setFlag(s, FlagStrike)
	cardsScandal(s, c)
}

// resolveDefault：按默认答复一位访客（AdvanceDay、过期处理）。面试者默认"请回"。
func resolveDefault(s *GameState, r *Rng, v Visitor, c *Config) {
	if v.Kind == VisitorApplicant {
		takeApplicant(s, v.DogID)
		return
	}
	resolveVisitor(s, r, v, v.DefaultOption, 0, c)
}
