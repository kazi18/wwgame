package core

import "slices"

// 事件的触发、答复与延时结算（spec 3.10、3.12；ASSUMPTIONS A113–A118）。

const (
	TagInfo        = "info"
	TagOpportunity = "opportunity"
	TagWarning     = "warning"

	EvtNone   = "EVT_NONE"
	EvtPoach  = "EVT_POACH" // 3.8 的挖角：触发后 poachDelayDays 天的打烊时递辞呈（Q3，A117）
	SpriteDog = "dog"       // visitor.sprite = "dog"：随机选一只员工上门（狗狗生日，A116）

	BranchDefault = "default"
	BranchOption  = "option"
	BranchPass    = "pass"
	BranchFail    = "fail"

	PendEffects  = "effects"
	PendCheck    = "check"
	PendPoach    = "poach"
	PendFade     = "fade"
	PendRomance  = "romance"
	PendJBCaught = "jbCaught"
	PendJBReturn = "jbReturn"

	ScriptedJailbreak = "jailbreak"
	ScriptedUnion     = "union"
	ScriptedRomance   = "romance"
	ScriptedDoorShiba = "door_shiba"

	ChainDoorShiba = "door_shiba"       // Visitor.EventID：第 7 天的神秘柴犬
	ChainJBPolice  = "jailbreak_police" // Visitor.EventID：警犬上门

	EvtDoorShiba = "EVT_DOOR_SHIBA"
	EvtRomance   = "EVT_ROMANCE"

	CheckAttr         = "attr"
	CheckAvgStar      = "avgStar"
	CheckShiftAvgStar = "shiftAvgStar"
)

func findEvent(c *Config, id string) (*EventDef, bool) {
	for i := range c.Events {
		if c.Events[i].ID == id {
			return &c.Events[i], true
		}
	}
	return nil, false
}

// eventEligible：满足条件且不在冷却中。
func eventEligible(s *GameState, ev *EventDef, c *Config) bool {
	return s.Cooldowns[ev.ID] <= 0 && conditionHolds(s, ev.Condition, c)
}

// ---------------------------------------------------------------- scripted 事件链（spec 3.12、ASSUMPTIONS A130–A135）
//
// 4 个 scripted_<名字>.go 各自导出符合 3.12 接口的入口函数；scriptedCall 传入的 s 已是 Clone 出来的副本。
// 事件链产生的访客先追加到 s.Queue，再由 scriptedNewsVisitors 取出，交给 buildMorningVisitors
// 排在面试者之后（3.10 的队列顺序）。

func setCooldown(s *GameState, id string, days int32) {
	if days <= 0 {
		return
	}
	if s.Cooldowns == nil {
		s.Cooldowns = map[string]int32{}
	}
	s.Cooldowns[id] = days
}

func setFlagValue(s *GameState, key string, v int32) {
	if s.Flags == nil {
		s.Flags = map[string]int32{}
	}
	s.Flags[key] = v
}

func clearFlag(s *GameState, key string) { delete(s.Flags, key) }

func scriptedCall(name string, s *GameState, r *Rng, c *Config) {
	cp := s.Clone()
	switch name {
	case ScriptedJailbreak:
		cp = scriptedJailbreak(cp, r, c)
	case ScriptedUnion:
		cp = scriptedUnion(cp, r, c)
	case ScriptedRomance:
		cp = scriptedRomance(cp, r, c)
	case ScriptedDoorShiba:
		cp = scriptedDoorShiba(cp, r, c)
	}
	*s = cp
}

// scriptedTrigger：晨报抽中 scripted 事件。链自己决定能否落地；未落地时不上晨报、不进冷却。
func scriptedTrigger(s *GameState, r *Rng, ev *EventDef, c *Config) (Visitor, bool) {
	scriptedCall(ev.Scripted, s, r, c)
	ok := false
	switch ev.Scripted {
	case ScriptedRomance:
		ok = s.Scripted.RomanceA != 0
	case ScriptedDoorShiba:
		ok = s.Scripted.DoorShibaDay != 0
	}
	if !ok {
		return Visitor{}, false
	}
	setCooldown(s, ev.ID, ev.CooldownDays)
	appendNews(s, ev.ID, ev.Tag, "")
	return Visitor{}, false
}

func appendNews(s *GameState, id, tag, name string) {
	n := NewsItem{ID: id, Tag: tag, Vars: map[string]string{}}
	if name != "" {
		n.Vars[VarName] = name
	}
	s.Newspaper = append(s.Newspaper, n)
}

func scriptedVisitor(s *GameState, chain, sprite, line string, opts []string, def string) Visitor {
	v := Visitor{
		ID: s.NextVisitorID, Kind: VisitorScripted, Mandatory: true,
		Sprite: sprite, LineKey: line, Vars: map[string]string{},
		EventID: chain, Options: opts, DefaultOption: def, ExpiresDay: s.Day,
	}
	s.NextVisitorID++
	return v
}

// scriptedNewsVisitors：早晨第 ⑥ 步，在 buildNewspaper 之后、buildMorningVisitors 之前调用。
func scriptedNewsVisitors(s *GameState, r *Rng, c *Config) []Visitor {
	n := len(s.Queue)
	scriptedCall(ScriptedUnion, s, r, c)
	doorShibaDaily(s, c)
	jailbreakPoliceDaily(s)
	out := append([]Visitor(nil), s.Queue[n:]...)
	s.Queue = s.Queue[:n:n]
	return out
}

// scriptedMorningPending：早晨第 ④ 步，处理恋情分手、包庇被查、自首归来。
func scriptedMorningPending(s *GameState, r *Rng, c *Config) {
	romancePending(s, r, c)
	jailbreakPending(s, r, c)
}

// scriptedAfterVisitors：早晨第 ⑥ 步，访客队列生成完毕之后（越狱狗要替换今天的面试者）。
func scriptedAfterVisitors(s *GameState, r *Rng, c *Config) {
	scriptedCall(ScriptedJailbreak, s, r, c)
}

func scriptedResolveVisitor(s *GameState, v Visitor, option string, c *Config) {
	switch v.EventID {
	case ChainDoorShiba:
		doorShibaAnswer(s, option, c)
	case ChainJBPolice:
		jailbreakPoliceAnswer(s, option, c)
	}
}

// triggerEvent 事件被晨报抽中（3.10、3.12）：进入冷却、上晨报；按事件形态
//   - 有选项：生成访客（返回 ok = true），expiresDay = 今天 + delayDays
//   - EVT_POACH：选一只忠诚 < poachLoyaltyLt 的狗（等概率），挂起 poachDelayDays 天后打烊时的辞呈判定
//   - 顶层 check（EVT_CRITIC）：挂起 delayDays 天后打烊时的判定
//   - 其余：执行 default 效果（有 delayDays 时挂起）
func triggerEvent(s *GameState, r *Rng, ev *EventDef, c *Config) (Visitor, bool) {
	if ev.Scripted != "" {
		return scriptedTrigger(s, r, ev, c)
	}
	setCooldown(s, ev.ID, ev.CooldownDays)
	item := NewsItem{ID: ev.ID, Tag: ev.Tag, Vars: map[string]string{}}
	defer func() { s.Newspaper = append(s.Newspaper, item) }()

	switch {
	case ev.ID == EvtPoach:
		var cand []int
		for i := range s.Dogs {
			if s.Dogs[i].Loyalty < c.Balance.PoachLoyaltyLt {
				cand = append(cand, i)
			}
		}
		if len(cand) == 0 {
			return Visitor{}, false
		}
		d := &s.Dogs[cand[r.NextInt(len(cand))]]
		item.Vars[VarName] = d.Name
		s.Pending = append(s.Pending, Pending{Kind: PendPoach, EventID: ev.ID, DogID: d.ID,
			Day: s.Day + c.Balance.PoachDelayDays, Value: d.ContractWage})
	case len(ev.Options) > 0:
		return eventVisitor(s, r, ev, c, &item), true
	case ev.Check != nil:
		s.Pending = append(s.Pending, Pending{Kind: PendCheck, EventID: ev.ID, Day: s.Day + ev.DelayDays})
	default:
		scheduleBranch(s, r, ev, BranchDefault, 0, 0, s.Day+ev.DelayDays, c)
	}
	return Visitor{}, false
}

// eventVisitor：带选项的事件上门。选项键为 labelKey，默认为 isDefault 的那项。
func eventVisitor(s *GameState, r *Rng, ev *EventDef, c *Config, item *NewsItem) Visitor {
	var opts []string
	def := ""
	for _, o := range ev.Options {
		opts = append(opts, o.LabelKey)
		if o.IsDefault {
			def = o.LabelKey
		}
	}
	v := Visitor{
		ID: s.NextVisitorID, Kind: VisitorEvent, Mandatory: true, EventID: ev.ID,
		Sprite: ev.Visitor.Sprite, LineKey: ev.Visitor.LineKey, Vars: map[string]string{},
		Options: opts, DefaultOption: def, ExpiresDay: s.Day + ev.DelayDays,
	}
	s.NextVisitorID++
	if ev.Visitor.Sprite == SpriteDog {
		if i := pickDogIndex(s, r, false, c); i >= 0 {
			d := &s.Dogs[i]
			v.DogID = d.ID
			v.Sprite = SpriteDogPrefix + string(d.Breed)
			v.Vars[VarName] = d.Name
			item.Vars[VarName] = d.Name
		}
	}
	return v
}

// resolveEvent 答复事件访客（3.12）：
//   - 默认选项：事件 default 效果（有 delayDays 时在 expiresDay 早晨生效）+ 该选项自己的效果（立即）
//   - 其他选项：扣 cost；有 check 时判定 pass / fail，否则执行 effects（立即）；机会事件 tension + tensionOppAccept
//
// dogID：needDog 选项选的狗；为 0 时用访客本身绑定的狗（生日）。
func resolveEvent(s *GameState, r *Rng, v Visitor, option string, dogID uint32, c *Config) {
	ev, ok := findEvent(c, v.EventID)
	if !ok {
		return
	}
	idx := slices.IndexFunc(ev.Options, func(o EventOption) bool { return o.LabelKey == option })
	if idx < 0 {
		return
	}
	o := &ev.Options[idx]
	if dogID == 0 {
		dogID = v.DogID
	}
	ctx := effCtx{source: ev.ID, dogID: dogID, viral: ev.Viral, startDay: s.Day}
	if o.Cost != 0 {
		s.Gold -= o.Cost
		s.Today.EventGold -= o.Cost
	}
	if o.IsDefault {
		due := v.ExpiresDay
		if ev.DelayDays <= 0 || due < s.Day {
			due = s.Day
		}
		scheduleBranch(s, r, ev, BranchDefault, 0, dogID, due, c)
		applyEffects(s, r, o.Effects, ctx, c)
		return
	}
	if ev.Tag == TagOpportunity {
		s.Tension = ClampStat(s.Tension+c.Balance.TensionOppAccept, c)
	}
	if o.Check != nil {
		if checkPasses(s, o.Check, dogID, c) {
			applyEffects(s, r, o.Pass, ctx, c)
		} else {
			applyEffects(s, r, o.Fail, ctx, c)
		}
		return
	}
	applyEffects(s, r, o.Effects, ctx, c)
}

// scheduleBranch：due ≤ 今天立即执行，否则挂起到 due 那天早晨（第 ④ 步）。
func scheduleBranch(s *GameState, r *Rng, ev *EventDef, branch string, option int32, dogID uint32, due int32, c *Config) {
	if due > s.Day {
		s.Pending = append(s.Pending, Pending{Kind: PendEffects, EventID: ev.ID, Branch: branch, Option: option, DogID: dogID, Day: due})
		return
	}
	runBranch(s, r, ev, branch, option, dogID, s.Day, c)
}

// runBranch 执行事件的某组效果。预警事件的 default 真正落地且非空时 tension + tensionBadHit（A118）。
func runBranch(s *GameState, r *Rng, ev *EventDef, branch string, option int32, dogID uint32, startDay int32, c *Config) {
	var list []EventEffect
	switch branch {
	case BranchDefault:
		list = ev.Default
	case BranchPass:
		list = ev.Pass
	case BranchFail:
		list = ev.Fail
	case BranchOption:
		if int(option) < len(ev.Options) {
			list = ev.Options[option].Effects
		}
	}
	applyEffects(s, r, list, effCtx{source: ev.ID, dogID: dogID, viral: ev.Viral, startDay: startDay}, c)
	if branch == BranchDefault && ev.Tag == TagWarning && len(list) > 0 {
		s.Tension = ClampStat(s.Tension+c.Balance.TensionBadHit, c)
	}
}

// checkPasses：attr / avgStar 取 dogID 的狗；shiftAvgStar 取当天当班狗的平均星级（没有当班狗为 0）。
func checkPasses(s *GameState, ch *EventCheck, dogID uint32, c *Config) bool {
	v := 0.0
	switch ch.Stat {
	case CheckAttr, CheckAvgStar:
		d := findDogPtr(s, dogID)
		if d == nil {
			return false
		}
		if ch.Stat == CheckAttr {
			v = attr(s, d, shiftCount(s), c)
		} else {
			v = avgStar(d)
		}
	case CheckShiftAvgStar:
		n := 0
		for i := range s.Dogs {
			if onShift(s, &s.Dogs[i]) {
				v += avgStar(&s.Dogs[i])
				n++
			}
		}
		if n == 0 {
			return false
		}
		v /= float64(n)
	}
	return v >= ch.Gte
}

// resolveMorningPending：早晨第 ④ 步（tickEffects 之后）执行到期的 effects 挂起项。
func resolveMorningPending(s *GameState, r *Rng, c *Config) {
	takeDue(s, PendEffects, func(p Pending) {
		if ev, ok := findEvent(c, p.EventID); ok {
			runBranch(s, r, ev, p.Branch, p.Option, p.DogID, s.Day, c)
		}
	})
}

// resolveEveningPending：打烊时的延时判定（EVT_CRITIC）与挖角辞呈（EVT_POACH）。新效果从明天起生效。
func resolveEveningPending(s *GameState, r *Rng, c *Config) {
	takeDue(s, PendCheck, func(p Pending) {
		ev, ok := findEvent(c, p.EventID)
		if !ok || ev.Check == nil {
			return
		}
		branch, key := BranchFail, ""
		if checkPasses(s, ev.Check, 0, c) {
			branch = BranchPass
		}
		runBranch(s, r, ev, branch, 0, 0, s.Day+1, c)
		if ev.Notice == nil {
			return
		}
		key = ev.Notice.FailKey
		if branch == BranchPass {
			key = ev.Notice.PassKey
		}
		s.Visitors = append(s.Visitors, Visitor{ID: s.NextVisitorID, Kind: VisitorNotice, Evening: true, Mandatory: true,
			Sprite: ev.Notice.Sprite, LineKey: key, Vars: map[string]string{}, EventID: ev.ID,
			Options: []string{OptOK}, DefaultOption: OptOK, ExpiresDay: s.Day})
		s.NextVisitorID++
	})
	takeDue(s, PendPoach, func(p Pending) {
		d := findDogPtr(s, p.DogID)
		// 阈值写成 原工资 + 原工资 × 10%：100 × (1 + 0.1) 在浮点下是 110.00000000000001，恰好加到 110 会被误判
		if d == nil || d.ContractWage >= p.Value+p.Value*c.Balance.PoachRetainRaise {
			return // 期间已加薪 ≥ 10% 或已离职：不递辞呈（3.8）
		}
		v := newVisitor(s, VisitorPoach, "", LinePoach, d, []string{OptPoachRetain, OptPoachFarewell})
		v.Evening = true
		v.EventID = p.EventID
		v.ExpiresDay = s.Day
		s.Visitors = append(s.Visitors, v)
		s.Tension = ClampStat(s.Tension+c.Balance.TensionBadHit, c)
	})
}

// takeDue 取出 kind 类、Day ≤ 今天的挂起项（保持原顺序）并逐个处理。
func takeDue(s *GameState, kind string, f func(Pending)) {
	var due []Pending
	kept := s.Pending[:0:0]
	for _, p := range s.Pending {
		if p.Kind == kind && p.Day <= s.Day {
			due = append(due, p)
		} else {
			kept = append(kept, p)
		}
	}
	s.Pending = kept
	for _, p := range due {
		f(p)
	}
}
