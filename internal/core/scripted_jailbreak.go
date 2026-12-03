package core

// 越狱狗事件链（spec 3.8、3.12；ASSUMPTIONS A133）。与 core 同包，见 spec 3.12 的 scripted 说明。

// scriptedJailbreak 是 spec 3.12 规定的 scripted 入口（传入的 s 已是副本）：每天早晨访客队列
// 生成完毕之后，判定是否把今天的面试者换成越狱狗。
func scriptedJailbreak(s GameState, r *Rng, c *Config) GameState {
	jailbreakDaily(&s, r, c)
	return s
}

func jailbreakDaily(s *GameState, r *Rng, c *Config) {
	b := &c.Balance
	if s.Week < b.JailbreakWeekMin || s.Week > b.JailbreakWeekMax ||
		s.Flags[FlagJBSeen] != 0 || len(s.Applicants) == 0 {
		return
	}
	if !r.Chance(b.JailbreakChance) {
		return
	}
	setFlagValue(s, FlagJBSeen, 1)
	a := &s.Applicants[0]
	d := &a.Dog
	// 复用刚抽出的 ID / 品种 / 名字；改成劳模、无线索、全部已解锁饮品全 3★。
	d.Trait = TraitWorkhorse
	d.Shown = Shown(TraitWorkhorse)
	d.Tell, a.Tell = "", ""
	d.Drinks = unlockedDrinks(s, c)
	d.Stars = [DrinkCount]int32{}
	for _, drink := range d.Drinks {
		d.Stars[DrinkIndex(drink)] = b.MaxStar
	}
	s.Scripted.JailbreakDogID = d.ID
	for i := range s.Visitors {
		if s.Visitors[i].Kind == VisitorApplicant && s.Visitors[i].DogID == d.ID {
			s.Visitors[i].Tell = ""
		}
	}
}

// jailbreakOnJoin：录用（hire）或邀请名片入职（inviteCard）时设标记并安排警犬上门。
// 越狱狗被收成名片时链条暂停，只有真正入职才走到这里。
func jailbreakOnJoin(s *GameState, dogID uint32, r *Rng, c *Config) {
	if dogID == 0 || dogID != s.Scripted.JailbreakDogID {
		return
	}
	b := &c.Balance
	setFlagValue(s, FlagJBHired, 1)
	setFlagValue(s, FlagJBWeek, s.Week)
	w := s.Week + r.IntRange(b.JailbreakPoliceWeekMin, b.JailbreakPoliceWeekMax)
	if w > b.TotalWeeks {
		w = b.TotalWeeks
	}
	day := (w-1)*b.DaysPerWeek + int32(r.NextInt(int(b.DaysPerWeek))) + 1
	s.Scripted.JailbreakPoliceDay = day
}

// jailbreakCardLost：名片被丢弃 / 作废 / 邀请被拒时结束链条（保留 jailbreak_seen 防止重复出现）。
func jailbreakCardLost(s *GameState, dogID uint32) {
	if dogID == 0 || dogID != s.Scripted.JailbreakDogID || findDogPtr(s, dogID) != nil {
		return
	}
	jailbreakChainEnd(s)
}

func jailbreakChainEnd(s *GameState) {
	s.Scripted.JailbreakDogID = 0
	s.Scripted.JailbreakPoliceDay = 0
	s.Scripted.JailbreakReturn = Dog{}
	clearFlag(s, FlagJBHired)
	clearFlag(s, FlagJBWeek)
}

// jailbreakPoliceDaily：到期那天上晨报并生成警犬访客。
func jailbreakPoliceDaily(s *GameState) {
	day := s.Scripted.JailbreakPoliceDay
	if day == 0 || s.Day < day {
		return
	}
	s.Scripted.JailbreakPoliceDay = 0
	d := findDogPtr(s, s.Scripted.JailbreakDogID)
	if d == nil || s.Flags[FlagJBHired] == 0 {
		return
	}
	appendNews(s, NewsJBPolice, TagWarning, d.Name)
	v := scriptedVisitor(s, ChainJBPolice, SpritePolice, LineJBPolice,
		[]string{OptJBHarbor, OptJBReport, OptJBSurrender}, OptJBHarbor)
	v.Vars[VarName] = d.Name
	s.Queue = append(s.Queue, v)
}

// jailbreakPoliceAnswer：包庇（默认，jailbreakCheckDays 天后判定被查）/ 举报 / 劝它自首。
func jailbreakPoliceAnswer(s *GameState, option string, c *Config) {
	b := &c.Balance
	s.Scripted.JailbreakPoliceDay = 0
	id := s.Scripted.JailbreakDogID
	d := findDogPtr(s, id)
	switch option {
	case OptJBReport:
		s.Gold += b.JailbreakBounty
		s.Today.EventGold += b.JailbreakBounty
		s.Today.Notes = append(s.Today.Notes, NoteJBBounty)
		if d != nil {
			removeDog(s, id)
		}
		jailbreakChainEnd(s)
	case OptJBSurrender:
		if d != nil {
			s.Scripted.JailbreakReturn = *d
			removeDog(s, id)
			s.Today.Notes = append(s.Today.Notes, NoteJBSurrender)
			s.Pending = append(s.Pending, Pending{
				Kind: PendJBReturn, DogID: id,
				Day: s.Day + b.JailbreakAwayWeeks*b.DaysPerWeek,
			})
		}
		clearFlag(s, FlagJBHired)
		clearFlag(s, FlagJBWeek)
	default: // OptJBHarbor
		s.Pending = append(s.Pending, Pending{
			Kind: PendJBCaught, DogID: id, Day: s.Day + b.JailbreakCheckDays,
		})
	}
}

// jailbreakPending：包庇被查的判定与自首归来的结算（早晨第 ④ 步）。
func jailbreakPending(s *GameState, r *Rng, c *Config) {
	takeDue(s, PendJBCaught, func(p Pending) {
		if s.Scripted.JailbreakDogID == 0 || !r.Chance(c.Balance.JailbreakCaughtChance) {
			return
		}
		b := &c.Balance
		s.Gold -= b.JailbreakFine
		s.Today.EventGold -= b.JailbreakFine
		s.Today.Notes = append(s.Today.Notes, NoteJBFined)
		s.Tension = ClampStat(s.Tension+b.TensionBadHit, c)
		id := s.Scripted.JailbreakDogID
		if findDogPtr(s, id) != nil {
			removeDog(s, id)
		}
		jailbreakChainEnd(s)
	})
	takeDue(s, PendJBReturn, func(p Pending) {
		d := s.Scripted.JailbreakReturn
		if d.ID == 0 {
			return
		}
		d.Loyalty = c.Balance.JailbreakReturnLoyalty
		recruitFromEvent(s, d, c) // 编制已满的兜底：转名片 / 离开（3.8）
		if joined := findDogPtr(s, d.ID); joined != nil {
			joined.Loyalty = d.Loyalty // joinDog 会把忠诚重置为开局值
		}
		if i := findCard(s, d.ID); i >= 0 {
			s.Cards[i].Dog.Loyalty = d.Loyalty
		}
		s.Today.Notes = append(s.Today.Notes, NoteJBReturn)
		s.Scripted.JailbreakReturn = Dog{}
	})
}
