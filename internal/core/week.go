package core

import "slices"

// 周结算（spec 3.2 的 10 步，在第 7 天的 nextDay 里执行，顺序固定）与危机、结局（3.13）。
// 第 5、6、9 步生成的访客进入 Queue，排在下一天早晨（A80）。

func weeklySettlement(s *GameState, r *Rng, c *Config) {
	// v2.4 / S8-b：paydayWeekday 不是每周最后一天时，工资已在该周发薪日
	// 由 nextDay 单独发过，周结算不能再发一次。默认 7 时完全走原路径。
	if paydayWeekday(c) == c.Balance.DaysPerWeek {
		step01PayWages(s, c)
	}
	step02Sly(s, r, c)
	step03CardIntent(s, c)
	step04BreedDecay(s, r, c)
	step05WagesLoyaltyRaise(s, c)
	step06TopSellerUnion(s, c)
	step07UnlockDrinks(s, c)
	step08()
	bankrupt := step09Crisis(s, c)
	step10HistoryEnding(s, bankrupt, c)
}

// step01PayWages：gold −= Σ contractWage（危机期间 × crisisWageMul，Q2），记入 today.wages。
// 名单上的狗都发全周工资，包括还没开始上班的（Q4）。
func step01PayWages(s *GameState, c *Config) {
	mul := 1.0
	if s.CrisisWeeksLeft > 0 {
		mul = c.Balance.CrisisWageMul
	}
	total := 0.0
	for i := range s.Dogs {
		total += s.Dogs[i].ContractWage * mul
	}
	s.Gold -= total
	s.Today.Wages += total
}

func step02Sly(s *GameState, r *Rng, c *Config) { weeklySly(s, r, c) }

// step03CardIntent：名片意向度周变化（3.8），降到 0 的作废。
func step03CardIntent(s *GameState, c *Config) {
	expired := false
	for i := range s.Cards {
		s.Cards[i].Intent = WeeklyIntent(s.Cards[i].Intent, breedM(s, s.Cards[i].Dog.Breed), c)
	}
	s.Cards = slices.DeleteFunc(s.Cards, func(card Card) bool {
		if card.Intent <= 0 {
			expired = true
			jailbreakCardLost(s, card.Dog.ID) // 名片作废则越狱狗链条结束（3.12）
			return true
		}
		return false
	})
	if expired {
		s.Today.Notes = append(s.Today.Notes, NoteCardExpired)
	}
}

// step04BreedDecay：先判定"退烧"（m ≥ fadeThreshold 的品种回落开始时），再回落（3.11）。
func step04BreedDecay(s *GameState, r *Rng, c *Config) {
	rollFade(s, r, c)
	weeklyBreedDecay(s, c)
}

// step05WagesLoyaltyRaise：重算期望工资；忠诚变化（3.7）；期望 > 合同 × raiseThreshold 时生成加薪访客（3.8）。
func step05WagesLoyaltyRaise(s *GameState, c *Config) {
	for i := range s.Dogs {
		d := &s.Dogs[i]
		expected := expectedWage(s, d, weeksEmployed(s, d), c)
		weeklyLoyalty(s, d, expected, c)
		if expected > d.ContractWage*c.Balance.RaiseThreshold && !hasPendingVisitor(s, VisitorRaise, d.ID) {
			s.Queue = append(s.Queue, newVisitor(s, VisitorRaise, "", LineRaise, d, []string{OptRaiseAccept, OptRaiseRefuse}))
		}
	}
}

// step06TopSellerUnion：本周个人营收第 1（并列取 id 小的，营收 > 0）且该品种 m ≥ topSellerM → 猎头来挖销冠；
// 工会怒气 ≥ unionRageTrigger → 工会代表（3.8，A84）。
func step06TopSellerUnion(s *GameState, c *Config) {
	var top *Dog
	for i := range s.Dogs {
		d := &s.Dogs[i]
		if d.Week.Revenue <= 0 {
			continue
		}
		if top == nil || d.Week.Revenue > top.Week.Revenue || (d.Week.Revenue == top.Week.Revenue && d.ID < top.ID) {
			top = d
		}
	}
	if top != nil && breedM(s, top.Breed) >= c.Balance.TopSellerM && !hasPendingVisitor(s, VisitorTopSeller, top.ID) {
		s.Queue = append(s.Queue, newVisitor(s, VisitorTopSeller, SpriteFoxHunter, LineTopSeller, top, []string{OptTopKeep, OptTopRelease}))
	}
	if s.UnionRage >= c.Balance.UnionRageTrigger && !hasPendingVisitor(s, VisitorUnion, 0) {
		s.Queue = append(s.Queue, newVisitor(s, VisitorUnion, SpriteUnionRep, LineUnion, nil, []string{OptUnionNegotiate, OptUnionResist}))
	}
}

// step07UnlockDrinks：饮品解锁由周数决定（unlockedDrinks 按 s.Week 计算），这里不需要改状态（A88）。
func step07UnlockDrinks(s *GameState, c *Config) {}

// step08 空步（v2.2 起面试者改为每天早晨生成，3.8）。保留编号，避免后续步骤改号。
func step08() {}

// step09Crisis（3.13）：已在危机中 → weeksLeft − 1；gold ≥ 0 则解除；减到 0 仍为负 → 破产。
// 不在危机中且 gold < 0 → 进入危机：weeksLeft = crisisWeeks，每只狗忠诚 + crisisLoyalty，生成会计访客（A86）。
func step09Crisis(s *GameState, c *Config) (bankrupt bool) {
	b := &c.Balance
	if s.CrisisWeeksLeft > 0 {
		s.CrisisWeeksLeft--
		switch {
		case s.Gold >= 0:
			s.CrisisWeeksLeft = 0
			s.Today.Notes = append(s.Today.Notes, NoteCrisisResolved)
		case s.CrisisWeeksLeft == 0:
			return true
		}
		return false
	}
	if s.Gold >= 0 {
		return false
	}
	s.CrisisWeeksLeft = b.CrisisWeeks
	for i := range s.Dogs {
		addLoyalty(&s.Dogs[i], b.CrisisLoyalty, c)
	}
	s.Today.Notes = append(s.Today.Notes, NoteCrisis)
	if s.Week < b.TotalWeeks {
		s.Queue = append(s.Queue, newVisitor(s, VisitorCrisis, SpriteAccountant, LineCrisis, nil, []string{OptConfirm}))
	}
	return false
}

// step10HistoryEnding：生成周报存入 history（本周累计 + 今天）；判定结局（3.13，Q7）。
func step10HistoryEnding(s *GameState, bankrupt bool, c *Config) {
	acc := s.WeekAcc
	addDay(&acc, &s.Today)
	w := WeekReport{
		Week:      s.Week,
		Revenue:   acc.Revenue,
		Cost:      acc.Cost,
		Wages:     acc.Wages,
		EventGold: acc.EventGold,
		Net:       acc.Revenue - acc.Cost + acc.EventGold - acc.Wages,
		GoldEnd:   s.Gold,
		PerDog:    []DogWeek{},
	}
	for i := range s.Dogs {
		d := &s.Dogs[i]
		w.PerDog = append(w.PerDog, DogWeek{DogID: d.ID, Revenue: d.Week.Revenue, Board: d.Week.BoardRevenue})
	}
	slices.SortStableFunc(w.PerDog, func(a, b DogWeek) int { return cmpID(a.DogID, b.DogID) })
	s.History = append(s.History, w)
	s.WeekAcc = WeekReport{}
	switch {
	case bankrupt:
		s.Phase, s.Ending = PhaseEnded, EndingBankrupt
	case s.Week >= c.Balance.TotalWeeks:
		s.Phase, s.Ending = PhaseEnded, EndingComplete
	}
}

// addDay：把一天的账加进周累计。
func addDay(acc *WeekReport, d *DayReport) {
	acc.Revenue += d.Revenue
	acc.Cost += d.Cost
	acc.EventGold += d.EventGold
	acc.Wages += d.Wages
}
