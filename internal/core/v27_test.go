package core

import "testing"

func testCoffeeConfig(t *testing.T) *Config {
	t.Helper()
	c := loadTestConfig(t)
	c.Balance.MenuEnabled = true
	return c
}

func withApplicant(s *GameState, c *Config) uint32 {
	d := s.Dogs[0]
	d.ID = s.NextDogID
	s.NextDogID++
	d.Name = "面试狗"
	s.Applicants = []Applicant{{Dog: d}}
	s.Visitors = []Visitor{applicantVisitorFor(s, &s.Applicants[0])}
	return d.ID
}

func TestV27ConfigCoffeeAndSeasons(t *testing.T) {
	c := loadTestConfig(t)
	if len(c.Coffees) < 56 {
		t.Fatalf("菜单咖啡数 = %d，want >= 56（含经典 6 款）", len(c.Coffees))
	}
	seen := map[string]bool{}
	var minPrice, maxPrice [coffeeMaxTier + 1]float64
	for i := range c.Coffees {
		d := &c.Coffees[i]
		if seen[d.ID] {
			t.Errorf("重复咖啡 ID %s", d.ID)
		}
		seen[d.ID] = true
		if d.Tier < coffeeMinTier || d.Tier > coffeeMaxTier {
			continue
		}
		if minPrice[d.Tier] == 0 || d.Price < minPrice[d.Tier] {
			minPrice[d.Tier] = d.Price
		}
		if d.Price > maxPrice[d.Tier] {
			maxPrice[d.Tier] = d.Price
		}
	}
	for tier := coffeeMinTier + 1; tier <= coffeeMaxTier; tier++ {
		if minPrice[tier] <= maxPrice[tier-1] {
			t.Errorf("第 %d 级最低价 %v 未高于低一级最高价 %v", tier, minPrice[tier], maxPrice[tier-1])
		}
	}
	if errs := ValidateConfig(c); len(errs) != 0 {
		t.Errorf("新配置应通过校验：%v", errs)
	}
	for w := int32(1); w <= c.Balance.TotalWeeks; w++ {
		if seasonForWeek(w, c) == nil {
			t.Errorf("第 %d 周没有季节", w)
		}
	}
}

func TestV27MenuInitToggleAndRoundTrip(t *testing.T) {
	c := testCoffeeConfig(t)
	s := CreateGame(7, c)
	out, r := Apply(&s, Action{Type: ActMenuInit}, c)
	if !r.OK() || len(out.Menu) == 0 || int32(len(out.Menu)) > c.Balance.MenuCap {
		t.Fatalf("默认菜单未初始化：menu=%v reason=%v", out.Menu, r)
	}
	for _, id := range out.Menu {
		if !menuCanServe(&out, id, c) {
			t.Errorf("菜单 %s 没有员工会做", id)
		}
	}
	cands := MenuCandidates(&out, c)
	var pick string
	for _, e := range cands {
		if !e.Selected && e.Unlocked {
			pick = e.ID
			break
		}
	}
	if pick == "" {
		t.Skip("没有可新增的菜单项")
	}
	added, r := Apply(&out, Action{Type: ActToggleMenu, CoffeeID: pick}, c)
	if !r.OK() || !slicesContains(added.Menu, pick) {
		t.Fatalf("上架失败：menu=%v reason=%v", added.Menu, r)
	}
	removed, r := Apply(&added, Action{Type: ActToggleMenu, CoffeeID: pick}, c)
	if !r.OK() || slicesContains(removed.Menu, pick) {
		t.Fatalf("下架失败：menu=%v reason=%v", removed.Menu, r)
	}
	if got := CanDo(&out, Action{Type: ActToggleMenu, CoffeeID: "not_a_coffee"}, c); got.Key != ErrBadOption {
		t.Errorf("未知咖啡应返回 bad_option，实际 %v", got)
	}
	var locked string
	for i := range c.Coffees {
		if c.Coffees[i].UnlockWeek > out.Week {
			locked = c.Coffees[i].ID
			break
		}
	}
	if locked != "" {
		if got := CanDo(&out, Action{Type: ActToggleMenu, CoffeeID: locked}, c); got.Key != ErrMenuLocked {
			t.Errorf("未解锁咖啡应返回 %s，实际 %v", ErrMenuLocked, got)
		}
	}
	jsonState, err := FromJSON(ToJSON(&added))
	if err != nil || len(jsonState.Menu) != len(added.Menu) || len(jsonState.TVNews) != len(added.TVNews) {
		t.Fatalf("菜单 / 电视新闻 JSON 往返失败：%v", err)
	}
}

func slicesContains(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}

func TestV27OfferChanceAndHire(t *testing.T) {
	c := testCoffeeConfig(t)
	s := CreateGame(3, c)
	id := withApplicant(&s, c)
	expected := ApplicantExpectedWage(&s, id, c)
	low := OfferAcceptChance(&s, &s.Applicants[0].Dog, expected*c.Balance.OfferMinMul, c)
	high := OfferAcceptChance(&s, &s.Applicants[0].Dog, expected*c.Balance.OfferMaxMul, c)
	if !(low < high) || low < c.Balance.OfferMinChance || high > c.Balance.OfferMaxChance {
		t.Fatalf("议价接受率应随开价单调且在边界内：low=%v high=%v", low, high)
	}
	// 强制接受：合同工资应等于玩家开价，且走 joinDog 的入职规则。
	c.Balance.OfferAnchor = 0
	c.Balance.OfferMinChance = 1
	out, r := Apply(&s, Action{Type: ActOfferWage, ApplicantDogID: id, OfferWage: expected}, c)
	if !r.OK() || len(out.Dogs) != 2 || len(out.Applicants) != 0 {
		t.Fatalf("接受后应入职并答复掉面试者：%v dogs=%d", r, len(out.Dogs))
	}
	if out.Dogs[1].ContractWage != expected {
		t.Errorf("合同周薪 = %v，want 开价 %v", out.Dogs[1].ContractWage, expected)
	}
	// 强制拒绝：不再占编制，记一笔 notes。
	rejectCfg := testCoffeeConfig(t)
	rejectCfg.Balance.OfferAnchor = 10
	rejectCfg.Balance.OfferMaxChance = 0
	s2 := CreateGame(3, rejectCfg)
	id2 := withApplicant(&s2, rejectCfg)
	expected2 := ApplicantExpectedWage(&s2, id2, rejectCfg)
	out2, r2 := Apply(&s2, Action{Type: ActOfferWage, ApplicantDogID: id2, OfferWage: expected2}, rejectCfg)
	if !r2.OK() || len(out2.Dogs) != 1 || len(out2.Applicants) != 0 {
		t.Fatalf("拒绝后应直接离开：%v dogs=%d", r2, len(out2.Dogs))
	}
	if !slicesContains(out2.Today.Notes, NoteOfferDeclined) {
		t.Errorf("拒绝应写 notes：%v", out2.Today.Notes)
	}
}

func TestV27ReportTrueFalse(t *testing.T) {
	c := testCoffeeConfig(t)
	s := CreateGame(5, c)
	id := withApplicant(&s, c)
	s.Scripted.JailbreakDogID = id
	setFlag(&s, FlagJBSeen)
	gold := s.Gold
	out, r := Apply(&s, Action{Type: ActReport, ApplicantDogID: id}, c)
	if !r.OK() || out.Gold != gold+c.Balance.ReportBounty || out.Scripted.JailbreakDogID != 0 {
		t.Fatalf("真报警应有悬赏并结束链条：gold=%v id=%d", out.Gold, out.Scripted.JailbreakDogID)
	}
	if !slicesContains(out.Today.Notes, NoteReportTrue) {
		t.Errorf("真报警应记 notes：%v", out.Today.Notes)
	}
	s2 := CreateGame(5, c)
	id2 := withApplicant(&s2, c)
	gold2 := s2.Gold
	out2, r2 := Apply(&s2, Action{Type: ActReport, ApplicantDogID: id2}, c)
	if !r2.OK() || out2.Gold != gold2-c.Balance.ReportFalseFine {
		t.Fatalf("误报应罚款：gold=%v", out2.Gold)
	}
	if !slicesContains(out2.Today.Notes, NoteReportFalse) {
		t.Errorf("误报应记 notes：%v", out2.Today.Notes)
	}
}

func TestV27JailbreakSpotLeavesAndPolice(t *testing.T) {
	c := testCoffeeConfig(t)
	c.Balance.ReputationEnabled = true
	c.Balance.JailbreakSpotChance = 1
	s := CreateGame(9, c)
	d := &s.Dogs[0]
	s.Scripted.JailbreakDogID = d.ID
	setFlag(&s, FlagJBHired)
	s.Phase = PhaseOpen
	price := 25.0
	for i := 0; i < 3; i++ {
		s.Today.Timeline = append(s.Today.Timeline, Sale{Drink: DrinkLatte, Price: price, Guest: "regular"})
		s.Today.Revenue += price
		s.Gold += price
	}
	if r := CanDo(&s, Action{Type: ActServe, OrderIndex: 0, DogID: d.ID}, c); !r.OK() {
		t.Fatalf("serve 前置失败：%v", r)
	}
	beforeRevenue, beforeCost, beforeGold := s.Today.Revenue, s.Today.Cost, s.Gold
	out, r := Apply(&s, Action{Type: ActServe, OrderIndex: 0, DogID: d.ID}, c)
	if !r.OK() {
		t.Fatalf("serve 失败：%v", r)
	}
	if !out.Today.Timeline[0].Assigned {
		t.Error("已成交订单应保留")
	}
	for i := 1; i < len(out.Today.Timeline); i++ {
		if out.Today.Timeline[i].Lost != LostLeft || out.Today.Timeline[i].Price != price {
			t.Errorf("第 %d 单应标记客人离开且不回退金额：%+v", i, out.Today.Timeline[i])
		}
	}
	delta := out.Today.Timeline[0].Price - price
	if out.Today.Revenue != beforeRevenue+delta || out.Today.Cost != beforeCost {
		t.Errorf("营收 / 成本不应回退：revenue %v cost %v", out.Today.Revenue, out.Today.Cost)
	}
	if out.Gold != beforeGold+delta-c.Balance.JailbreakSpotFine {
		t.Errorf("金币应只扣罚款 %v：%v", c.Balance.JailbreakSpotFine, out.Gold)
	}
	if out.Today.EventGold != -c.Balance.JailbreakSpotFine {
		t.Errorf("罚款应记入事件收支：%v", out.Today.EventGold)
	}
	if !slicesContains(out.Today.Notes, NoteJBSpot) {
		t.Errorf("应记罚款备注：%v", out.Today.Notes)
	}
	if findDogPtr(&out, d.ID) != nil {
		t.Error("越狱狗应被当场带走")
	}
	if out.Scripted.JailbreakDogID != 0 {
		t.Error("越狱链应结束，避免重复警犬")
	}
	if out.Reputation >= c.Balance.ReputationInit {
		t.Error("声望应下降")
	}
	police := false
	for i := range out.Visitors {
		if out.Visitors[i].Evening && out.Visitors[i].Sprite == SpritePolice {
			police = true
		}
	}
	if !police {
		t.Error("当天应有警犬上门通报")
	}
}

func TestV27SeasonWeightAndTraffic(t *testing.T) {
	c := testCoffeeConfig(t)
	s := CreateGame(1, c)
	s.Week = 3 // 夏季：ice / fruit
	season := SeasonForWeek(s.Week, c)
	if season == nil || season.ID != "summer" {
		t.Fatalf("第 3 周应为夏季：%+v", season)
	}
	hot := "bingmeishi"
	def, ok := findCoffee(c, hot)
	if !ok {
		t.Fatal("缺少冰美式配置")
	}
	if seasonMenuTraffic(&s, c) != 1 {
		t.Error("菜单没有热门咖啡时不应加客流")
	}
	s.Menu = []string{hot}
	if seasonMenuTraffic(&s, c) != season.TrafficMul {
		t.Errorf("菜单命中热门咖啡应加客流：%v", seasonMenuTraffic(&s, c))
	}
	if w := businessWeight(&s, Drink(hot), c); w <= def.OrderWeight {
		t.Errorf("季节热门咖啡点单权重应提高：%v <= %v", w, def.OrderWeight)
	}
}

// 用户确认：认出后不回退账本，只罚款 150。
func TestV27JailbreakSpotFineConfig(t *testing.T) {
	c := loadTestConfig(t)
	if c.Balance.JailbreakSpotFine != 150 {
		t.Errorf("jailbreakSpotFine = %v, want 150", c.Balance.JailbreakSpotFine)
	}
	if got := c.Lines[NoteJBSpot]; got != "罪犯员工被认出，交了一笔罚款。" {
		t.Errorf("罚款备注文案 = %q", got)
	}
}
