package core

import "slices"

// 每日步骤（spec 3.2）：早晨 ①–⑥、openShop、finishDay、nextDay；以及脚本用的 AdvanceDay（2.5）。

// morning：nextDay 进入新的一天（第 1 天由 CreateGame 完成）。
func morning(s *GameState, r *Rng, c *Config) {
	b := &c.Balance
	// ① day += 1
	s.Day++
	s.Week = (s.Day-1)/b.DaysPerWeek + 1
	s.Phase = PhaseMorning
	// ② yesterday = today，today 清零（GoldAfter 已在 nextDay 记下，E16）
	s.Yesterday = s.Today
	s.HasYesterday = true
	s.Today = DayReport{Day: s.Day}
	if (s.Day-1)%b.DaysPerWeek == 0 {
		startWeek(s)
	}
	startDay(s)
	// ③ 紧张度
	s.Tension = ClampStat(s.Tension+b.TensionDaily, c)
	// ④ 延时效果、剩余天数、冷却、新闻持续天数
	tickEffects(s)
	tickBreedNews(s)
	resolveMorningPending(s, r, c)
	scriptedMorningPending(s, r, c)
	// ⑤ 请假
	rollLeaves(s, r, c)
	// v2.5 / S10-B（A237）：疲劳值——今天上班的累积、今天休息的恢复。
	tickFatigue(s, c)
	// v2.8：低忠诚的狗狗周一可能主动离职（只在正式流程支路消耗 rng）。
	weeklyLoyaltyQuit(s, r, c)
	// ⑥ 晨报与访客队列（晨报先抽，面试判定在后，A122）
	events := buildNewspaper(s, r, c)
	resolveReviewNews(s) // v2.5 / S10-B：次日晨报的好评 / 差评，不消耗 rng()
	events = append(events, scriptedNewsVisitors(s, r, c)...)
	buildMorningVisitors(s, r, events, c)
	scriptedAfterVisitors(s, r, c)
	// v2.7：正式流程早晨校验菜单并刷新大电视新闻（不消耗 rng）。
	menuValidate(s, c)
	buildTVNews(s, c)
}

// startWeek：每周第 1 天早晨清零周统计（boardRevenue 每周初 = revenue = 0，3.9）。
func startWeek(s *GameState) {
	for i := range s.Dogs {
		s.Dogs[i].Week = WeekStat{}
	}
	s.ShiftLog = [][]uint32{}
	s.WarningsThisWeek = 0
}

// startDay：昨天的调查出结果（3.9）。
func startDay(s *GameState) {
	for i := range s.Dogs {
		d := &s.Dogs[i]
		if d.Investigating {
			d.Investigating = false
			d.Shown = Shown(d.Trait)
			if d.Trait == TraitSly {
				setFlag(s, FlagSlyRevealed)
			}
			s.Today.Notes = append(s.Today.Notes, NoteSlyRevealed)
		}
	}
}

// tickEffects：已开始生效的效果剩余天数 −1，到 0 移除；永久效果不变；狗身上的修正同理；冷却 −1（A85）。
func tickEffects(s *GameState) {
	for i := range s.Effects {
		e := &s.Effects[i]
		if e.StartsDay < s.Day && e.DaysLeft > 0 {
			e.DaysLeft--
		}
	}
	s.Effects = slices.DeleteFunc(s.Effects, func(e Effect) bool { return e.DaysLeft == 0 })
	for i := range s.Dogs {
		d := &s.Dogs[i]
		d.AttrMods = tickMods(d.AttrMods)
		d.SpeedMods = tickMods(d.SpeedMods)
	}
	for _, k := range sortedKeys(s.Cooldowns) {
		if s.Cooldowns[k]--; s.Cooldowns[k] <= 0 {
			delete(s.Cooldowns, k)
		}
	}
}

func tickMods(mods []Mod) []Mod {
	for i := range mods {
		if mods[i].DaysLeft > 0 {
			mods[i].DaysLeft--
		}
	}
	return slices.DeleteFunc(mods, func(m Mod) bool { return m.DaysLeft == 0 })
}

// openShop：按 3.6 一次算完全天营业并入账，进入 open。
func openShop(s *GameState, r *Rng, c *Config) {
	menuValidate(s, c)
	buildTVNews(s, c)
	runBusiness(s, r, c)
	s.Phase = PhaseOpen
}

// finishDay：进入 evening；生成晚间访客（挖角辞呈、事件结果通报，A115、A117）。
func finishDay(s *GameState, r *Rng, c *Config) {
	// v2.8：按最终 Timeline 统一结算成长杯数（不消耗 rng）。
	settleCareer(s, c)
	s.Phase = PhaseEvening
	resolveEveningPending(s, r, c)
}

// paydayWeekday / isPayday：v2.4 / S8-b 的「每周五发周薪」。
// 默认 paydayWeekday = daysPerWeek(7)，等价于原来的「周结算第 1 步发薪」，逐位不变；
// 正式流程把它设为 5，则第 5 天单独发薪、第 7 天周结算不再重复发。
func paydayWeekday(c *Config) int32 {
	w := c.Balance.PaydayWeekday
	if w <= 0 || w > c.Balance.DaysPerWeek {
		w = c.Balance.DaysPerWeek
	}
	return w
}

func isPayday(s *GameState, c *Config) bool {
	w := paydayWeekday(c)
	day := s.Day % c.Balance.DaysPerWeek
	if w == c.Balance.DaysPerWeek {
		return day == 0
	}
	return day == w
}

// nextDay：若当天是每周第 7 天，先做周结算；记下当天结束时的金币；未结束则执行"早晨"。
func nextDay(s *GameState, r *Rng, c *Config) {
	weekly := s.Day%c.Balance.DaysPerWeek == 0
	if weekly {
		weeklySettlement(s, r, c)
	} else {
		if isPayday(s, c) {
			step01PayWages(s, c)
		}
		addDay(&s.WeekAcc, &s.Today)
	}
	s.Today.GoldAfter = s.Gold
	if s.Phase == PhaseEnded {
		s.Visitors = []Visitor{}
		s.Queue = []Visitor{}
		return
	}
	morning(s, r, c)
}

// AdvanceDay 脚本用（2.5）：访客全选 default（面试者请回）、能上班的狗全部上班，
// openShop → finishDay → 晚间访客全选 default → nextDay。从 open / evening 进入时从当前步骤接着走；ended 原样返回。
func AdvanceDay(s *GameState, c *Config) GameState {
	out := s.Clone()
	ns := &out
	r := Rng{State: ns.RngState}
	if ns.Phase == PhaseMorning {
		answerAllDefault(ns, &r, false, c)
		for i := range ns.Dogs {
			if canWork(ns, &ns.Dogs[i]) {
				ns.Dogs[i].OnShift = true
			}
		}
		openShop(ns, &r, c)
	}
	if ns.Phase == PhaseOpen {
		finishDay(ns, &r, c)
	}
	if ns.Phase == PhaseEvening {
		answerAllDefault(ns, &r, true, c)
		nextDay(ns, &r, c)
	}
	ns.RngState = r.State
	debugAssertInvariants(ns, c)
	return out
}

// answerAllDefault：按默认答复所有 evening == wantEvening 的访客。
func answerAllDefault(s *GameState, r *Rng, wantEvening bool, c *Config) {
	for guard := len(s.Visitors) + 1; guard > 0; guard-- {
		i := slices.IndexFunc(s.Visitors, func(v Visitor) bool { return v.Evening == wantEvening })
		if i < 0 {
			return
		}
		resolveDefault(s, r, s.Visitors[i], c)
	}
}
