package core

// v2.7：合同议价、报警、菜单编辑、越狱犬认出与电视新闻。
// 全部只在正式流程支路（MenuEnabled）或新 Action 生效，不消耗默认路径的 rng()。

import "slices"

const (
	jailbreakSpotSalt = 3
	chanceMax         = 1
)

// OfferAcceptChance 是「玩家开价被接受」的概率：Logistic 平滑曲线 + 性格 / 声望修正。
// 用 detmath.DetExp，避免 math 的超越函数（D-2）；所有系数来自 balance.json。
func OfferAcceptChance(s *GameState, d *Dog, wage float64, c *Config) float64 {
	b := &c.Balance
	expected := expectedWage(s, d, 0, c)
	if expected <= 0 {
		return b.OfferMinChance
	}
	x := (wage/expected - b.OfferAnchor) / b.OfferScale
	p := chanceMax / (chanceMax + DetExp(-x))
	p += b.OfferTraitBias[string(d.Trait)]
	p += float64(s.Reputation-b.ReputationInit) * b.OfferReputationBias
	if p < b.OfferMinChance {
		return b.OfferMinChance
	}
	if p > b.OfferMaxChance {
		return b.OfferMaxChance
	}
	return p
}

func applicantDog(s *GameState, id uint32) *Dog {
	for i := range s.Applicants {
		if s.Applicants[i].Dog.ID == id {
			return &s.Applicants[i].Dog
		}
	}
	return nil
}

// ApplicantExpectedWage 是面试者期望周薪（展示用派生值，不消耗 rng）。
func ApplicantExpectedWage(s *GameState, id uint32, c *Config) float64 {
	d := applicantDog(s, id)
	if d == nil {
		return 0
	}
	return expectedWage(s, d, 0, c)
}

func canOffer(s *GameState, a Action, c *Config) Reason {
	if !c.Balance.MenuEnabled {
		return reason(ErrBadOption)
	}
	if _, ok := applicantVisitor(s, a.ApplicantDogID); !ok {
		return reason(ErrNotToday)
	}
	if staffFull(s, c) {
		return reason(ErrStaffFull)
	}
	d := applicantDog(s, a.ApplicantDogID)
	if d == nil {
		return reason(ErrNotToday)
	}
	expected := expectedWage(s, d, 0, c)
	b := &c.Balance
	if a.OfferWage <= 0 || a.OfferWage < expected*b.OfferMinMul || a.OfferWage > expected*b.OfferMaxMul {
		return reason(ErrOfferBad)
	}
	return Reason{}
}

func doOffer(s *GameState, a Action, r *Rng, c *Config) {
	d, ok := takeApplicant(s, a.ApplicantDogID)
	if !ok {
		return
	}
	p := OfferAcceptChance(s, &d, a.OfferWage, c)
	if r.Next01() < p {
		joinDogAtWage(s, d, a.OfferWage, c)
		jailbreakOnJoin(s, d.ID, r, c)
		s.Today.Notes = append(s.Today.Notes, NoteOfferAccepted)
	} else {
		s.Today.Notes = append(s.Today.Notes, NoteOfferDeclined)
		jailbreakCardLost(s, d.ID)
	}
}

func canReport(s *GameState, a Action, c *Config) Reason {
	if !c.Balance.MenuEnabled {
		return reason(ErrBadOption)
	}
	if _, ok := applicantVisitor(s, a.ApplicantDogID); !ok {
		return reason(ErrNotToday)
	}
	return Reason{}
}

func doReport(s *GameState, a Action, c *Config) {
	d, ok := takeApplicant(s, a.ApplicantDogID)
	if !ok {
		return
	}
	b := &c.Balance
	if d.ID == s.Scripted.JailbreakDogID && s.Scripted.JailbreakDogID != 0 {
		s.Gold += b.ReportBounty
		s.Today.EventGold += b.ReportBounty
		s.Today.Notes = append(s.Today.Notes, NoteReportTrue)
		appendNews(s, NewsJBSpot, TagWarning, d.Name)
		jailbreakChainEnd(s)
	} else {
		s.Gold -= b.ReportFalseFine
		s.Today.EventGold -= b.ReportFalseFine
		s.Today.Notes = append(s.Today.Notes, NoteReportFalse)
	}
	buildTVNews(s, c)
}

func canToggleMenu(s *GameState, a Action, c *Config) Reason {
	b := &c.Balance
	if !b.MenuEnabled {
		return reason(ErrBadOption)
	}
	def, ok := findCoffee(c, a.CoffeeID)
	if !ok {
		return reason(ErrBadOption)
	}
	if def.UnlockWeek > s.Week {
		return reason(ErrMenuLocked)
	}
	if !menuCanServe(s, a.CoffeeID, c) {
		return reason(ErrMenuSkill)
	}
	if !slices.Contains(s.Menu, a.CoffeeID) && int32(len(s.Menu)) >= b.MenuCap {
		return reason(ErrMenuFull)
	}
	return Reason{}
}

func doToggleMenu(s *GameState, a Action, c *Config) {
	if i := slices.Index(s.Menu, a.CoffeeID); i >= 0 {
		s.Menu = slices.Delete(s.Menu, i, i+1)
	} else {
		s.Menu = append(s.Menu, a.CoffeeID)
	}
	buildTVNews(s, c)
}

func canMenuInit(s *GameState, c *Config) Reason {
	if !c.Balance.MenuEnabled || len(s.Menu) > 0 {
		return reason(ErrBadOption)
	}
	return Reason{}
}

func applyMenuInit(s *GameState, c *Config) {
	menuValidate(s, c) // 同时补齐生涯记录与默认菜单
	buildTVNews(s, c)
}

func canOpenMenu(s *GameState, c *Config) Reason {
	// 没有员工时允许空店营业（与 3.2 的 Q1 一致）；有员工则由 menuValidate 自动补菜单。
	if c.Balance.MenuEnabled && len(s.Menu) == 0 && len(s.Dogs) > 0 {
		return reason(ErrMenuEmpty)
	}
	return Reason{}
}

// jailbreakSpot：当单咖啡师是越狱狗时，按 seed/day/orderIndex/dogID 的确定性哈希抽一次。
func jailbreakSpot(s *GameState, idx int, dogID uint32, c *Config) bool {
	if !c.Balance.MenuEnabled || !c.Balance.ReputationEnabled {
		return false
	}
	if s.Scripted.JailbreakDogID == 0 || dogID != s.Scripted.JailbreakDogID ||
		s.Flags[FlagJBHired] == 0 {
		return false
	}
	return reviewHash(s, idx, dogID, jailbreakSpotSalt) < c.Balance.JailbreakSpotChance
}

// applyJailbreakSpot：已成交订单保留，其余客人当天离开（不回退已记账金额）；
// 直接罚款，声望下降、后续客流减少、越狱狗当场被警察带走，并在打烊时生成警犬通报访客。
func applyJailbreakSpot(s *GameState, idx int, c *Config) {
	b := &c.Balance
	id := s.Scripted.JailbreakDogID
	d := findDogPtr(s, id)
	name := ""
	if d != nil {
		name = d.Name
	}
	for i := idx + 1; i < len(s.Today.Timeline); i++ {
		s.Today.Timeline[i].Lost = LostLeft
	}
	s.Gold -= b.JailbreakSpotFine
	s.Today.EventGold -= b.JailbreakSpotFine
	addReputation(s, b.JailbreakSpotRep, c)
	s.Effects = append(s.Effects, Effect{
		Type: effTrafficMul, Value: b.JailbreakSpotMul,
		DaysLeft: b.JailbreakSpotDays, StartsDay: s.Day + 1,
	})
	s.Today.Notes = append(s.Today.Notes, NoteJBSpot)
	appendNews(s, NewsJBSpot, TagWarning, name)
	v := newVisitor(s, VisitorNotice, SpritePolice, LineJBSpotPolice, nil, []string{OptConfirm})
	v.Evening = true
	v.Vars[VarName] = name
	s.Visitors = append(s.Visitors, v)
	if d != nil {
		removeDog(s, id)
	}
	jailbreakChainEnd(s)
	buildTVNews(s, c)
}

// buildTVNews 生成大电视上的新闻；不消耗 rng、不进事件权重池。
func buildTVNews(s *GameState, c *Config) {
	if !c.Balance.MenuEnabled {
		return
	}
	out := make([]NewsItem, 0, int(c.Balance.TVNewsMax))
	season := seasonForWeek(s.Week, c)
	if season != nil {
		for _, id := range s.Menu {
			def, ok := findCoffee(c, id)
			if ok && coffeeHot(def, season) {
				out = append(out, NewsItem{
					ID: NewsCoffeeHot, Tag: TagInfo,
					Vars: map[string]string{VarName: c.Lines[def.NameKey]},
				})
				break
			}
		}
	}
	if s.Flags[FlagJBSeen] != 0 {
		name := jailbreakName(s)
		if name != "" {
			out = append(out, NewsItem{
				ID: NewsJBSpot, Tag: TagWarning,
				Vars: map[string]string{VarName: name},
			})
		}
	}
	for i := range s.Newspaper {
		if int32(len(out)) >= c.Balance.TVNewsMax {
			break
		}
		out = append(out, NewsItem{ID: s.Newspaper[i].ID, Tag: s.Newspaper[i].Tag, Vars: map[string]string{}})
	}
	s.TVNews = out
}

func jailbreakName(s *GameState) string {
	if d := findDogPtr(s, s.Scripted.JailbreakDogID); d != nil {
		return d.Name
	}
	for i := range s.Applicants {
		if s.Applicants[i].Dog.ID == s.Scripted.JailbreakDogID {
			return s.Applicants[i].Dog.Name
		}
	}
	for i := range s.Cards {
		if s.Cards[i].Dog.ID == s.Scripted.JailbreakDogID {
			return s.Cards[i].Dog.Name
		}
	}
	return ""
}
