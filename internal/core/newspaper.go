package core

import "strings"

// 晨报（spec 3.10、3.11）。每天早晨第 ⑥ 步、生成访客队列之前调用；返回今天抽到的事件访客，
// 由 buildMorningVisitors 排在面试者之后。随机数顺序固定（ASSUMPTIONS A122）：
//   资讯判定 → [品种新闻：抽新闻 → random2 目标] 或 [资讯事件：抽事件 → 事件内的随机] → 机会判定 → [抽事件 → …]
//   → 预警判定（本周预警已满时不判定、不消耗随机数）→ [抽事件 → …]
// 日历节日与"退烧"新闻不消耗随机数，排在最前面。

const (
	NewsTriggerRandom   = "random"
	NewsTriggerCalendar = "calendar"
	NewsTriggerFade     = "fade"
	VarBreeds           = "breeds"
	breedsSep           = ","
)

func buildNewspaper(s *GameState, r *Rng, c *Config) []Visitor {
	b := &c.Balance
	s.Newspaper = []NewsItem{}
	calendarNews(s, c)
	fadeNews(s, c)

	var visitors []Visitor
	add := func(ev *EventDef) {
		if v, ok := triggerEvent(s, r, ev, c); ok {
			visitors = append(visitors, v)
		}
	}
	// 资讯：newsChance 抽品种新闻；否则在「满足条件、不在冷却的 info 事件 + EVT_NONE」中按 weight 抽
	if r.Chance(b.NewsChance) {
		randomNews(s, r, c)
	} else if ev := pickEvent(s, r, TagInfo, c); ev != nil && ev.ID != EvtNone {
		add(ev)
	}
	// 机会：rng() < oppChance × (statMax − tension) / tensionRef
	if r.Chance(b.OppChance * float64(b.StatMax-s.Tension) / b.TensionRef) {
		if ev := pickEvent(s, r, TagOpportunity, c); ev != nil {
			add(ev)
		}
	}
	// 预警：本周预警 < warningsPerWeek 且 rng() < warnChance × tension / tensionRef
	if s.WarningsThisWeek < b.WarningsPerWeek && r.Chance(b.WarnChance*float64(s.Tension)/b.TensionRef) {
		if ev := pickEvent(s, r, TagWarning, c); ev != nil {
			s.WarningsThisWeek++
			add(ev)
		}
	}
	return visitors
}

// pickEvent 在 tag 类、满足条件且不在冷却中的事件里按 weight 抽 1 条（配置顺序，3.6 的统一算法）。
func pickEvent(s *GameState, r *Rng, tag string, c *Config) *EventDef {
	var pool []*EventDef
	var w []float64
	for i := range c.Events {
		ev := &c.Events[i]
		if ev.Tag == tag && ev.Weight > 0 && eventEligible(s, ev, c) {
			pool = append(pool, ev)
			w = append(w, ev.Weight)
		}
	}
	if i := r.WeightedPick(w); i >= 0 {
		return pool[i]
	}
	return nil
}

// randomNews：在 trigger = random 的新闻中按 weight 抽 1 条并生效（3.11）。
func randomNews(s *GameState, r *Rng, c *Config) {
	var pool []*NewsDef
	var w []float64
	for i := range c.News {
		if n := &c.News[i]; n.Trigger == NewsTriggerRandom && n.Weight > 0 {
			pool = append(pool, n)
			w = append(w, n.Weight)
		}
	}
	if i := r.WeightedPick(w); i >= 0 {
		applyNews(s, r, pool[i], resolveBreedTargets(s, r, pool[i].Targets, c), false, c)
	}
}

// applyNews：对目标品种设置 m 并上晨报（标签 info，变量 breeds = 逗号分隔的品种 id）。
func applyNews(s *GameState, r *Rng, n *NewsDef, breeds []Breed, festival bool, c *Config) {
	ids := make([]string, 0, len(breeds))
	for _, b := range breeds {
		setBreedNews(s, b, n.M, n.HoldDays, festival, c)
		ids = append(ids, string(b))
	}
	s.Newspaper = append(s.Newspaper, NewsItem{ID: n.ID, Tag: TagInfo, Vars: map[string]string{VarBreeds: strings.Join(ids, breedsSep)}})
}

func findNews(c *Config, id string) (*NewsDef, bool) {
	for i := range c.News {
		if c.News[i].ID == id {
			return &c.News[i], true
		}
	}
	return nil, false
}

// calendarNews：balance.calendar 中 (week, 周内第几天) 与今天相同的节日新闻；比熊按 festivalMul（3.10、3.11）。
func calendarNews(s *GameState, c *Config) {
	dayInWeek := (s.Day-1)%c.Balance.DaysPerWeek + 1
	for _, e := range c.Balance.Calendar {
		if e.Week != s.Week || e.Day != dayInWeek {
			continue
		}
		if n, ok := findNews(c, e.News); ok {
			var breeds []Breed
			for _, t := range n.Targets {
				breeds = append(breeds, Breed(t))
			}
			applyNews(s, nil, n, breeds, true, c)
		}
	}
}

// fadeNews：周结算第 4 步挂起的"热潮退烧"新闻（balance.fadeNews，目标为挂起时记下的品种），今天早晨生效。
func fadeNews(s *GameState, c *Config) {
	n, ok := findNews(c, c.Balance.FadeNews)
	takeDue(s, PendFade, func(p Pending) {
		if ok {
			applyNews(s, nil, n, []Breed{Breed(p.Target)}, false, c)
		}
	})
}

// rollFade 周结算第 4 步（回落之前）：holdDaysLeft == 0 且 m ≥ fadeThreshold 的品种按 id 升序各判定一次 fadeChance，
// 命中则 LastHotBreed = 该品种，第二天早晨出"热潮退烧"新闻（3.11，A123）。
func rollFade(s *GameState, r *Rng, c *Config) {
	b := &c.Balance
	for _, br := range sortedKeys(s.BreedM) {
		n := s.BreedM[br]
		if n.HoldDaysLeft > 0 || n.M < b.FadeThreshold {
			continue
		}
		if r.Chance(b.FadeChance) {
			s.LastHotBreed = br
			s.Pending = append(s.Pending, Pending{Kind: PendFade, Target: string(br), Day: s.Day + 1})
		}
	}
}
