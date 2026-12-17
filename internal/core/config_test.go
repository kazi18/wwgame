package core

import (
	"encoding/json"
	"math"
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"

	"wwgame/config"
)

// 逐项核对 config/*.json 与 spec 第 3 节表格（S0 门禁）。

func loadTestConfig(t *testing.T) *Config {
	t.Helper()
	files, err := config.Files()
	if err != nil {
		t.Fatal(err)
	}
	c, err := LoadConfig(files)
	if err != nil {
		t.Fatal(err)
	}
	return &c
}

func eqf(t *testing.T, what string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-12 {
		t.Errorf("%s = %v, want %v", what, got, want)
	}
}

func eqi(t *testing.T, what string, got, want int32) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %v, want %v", what, got, want)
	}
}

func TestConfigBreeds(t *testing.T) {
	c := loadTestConfig(t)
	type perk struct {
		attr, speed, moodCost, festival, eqHigh, viral float64
		speedBy, priceBy                               map[Drink]float64
		starBonus                                      map[Drink]int32
	}
	plain := perk{attr: 1, speed: 1, moodCost: 1, festival: 1, eqHigh: 0, viral: 1}
	with := func(f func(p *perk)) perk { p := plain; f(&p); return p }
	want := []struct {
		id    Breed
		name  string
		p0, b float64
		color string
		perk  perk
	}{
		{"teddy", "泰迪", 80, 120, "#8a5a3c", with(func(p *perk) { p.starBonus = map[Drink]int32{"latte": 1, "cappuccino": 1} })},
		{"tianyuan", "中华田园犬", 70, 80, "#e3b27a", with(func(p *perk) { p.moodCost = 0.7 })},
		{"bichon", "比熊", 70, 110, "#fff8ec", with(func(p *perk) { p.festival = 2 })},
		{"golden", "金毛", 70, 120, "#f2c14e", with(func(p *perk) { p.eqHigh = 0.5 })},
		{"corgi", "柯基", 70, 110, "#c08552", with(func(p *perk) { p.attr = 1.15; p.speed = 0.9 })},
		{"shiba", "柴犬", 65, 100, "#c08552", with(func(p *perk) { p.viral = 2 })},
		{"dachs_long", "长毛腊肠", 50, 100, "#5c3d2e", with(func(p *perk) { p.priceBy = map[Drink]float64{"mocha": 1.1, "coldbrew": 1.1} })},
		{"dachs_short", "短毛腊肠", 50, 90, "#5c3d2e", with(func(p *perk) {
			p.speedBy = map[Drink]float64{"espresso": 1.15, "americano": 1.15, "coldbrew": 0.8}
		})},
	}
	if len(c.Breeds) != len(want) {
		t.Fatalf("品种数 = %d, want %d", len(c.Breeds), len(want))
	}
	for i, w := range want {
		g := c.Breeds[i]
		if g.ID != w.id {
			t.Errorf("breeds[%d].id = %s, want %s（顺序按 3.1）", i, g.ID, w.id)
			continue
		}
		if c.Lines[g.NameKey] != w.name {
			t.Errorf("%s 名称 = %q, want %q", w.id, c.Lines[g.NameKey], w.name)
		}
		if c.Lines[g.PerkKey] == "" {
			t.Errorf("%s perkKey %q 不在 lines.json", w.id, g.PerkKey)
		}
		eqf(t, string(w.id)+".p0", g.P0, w.p0)
		eqf(t, string(w.id)+".baseWage", g.BaseWage, w.b)
		if g.Color != w.color {
			t.Errorf("%s.color = %s, want %s", w.id, g.Color, w.color)
		}
		p := g.Perk
		eqf(t, string(w.id)+".attrMul", p.AttrMul, w.perk.attr)
		eqf(t, string(w.id)+".speedMul", p.SpeedMul, w.perk.speed)
		eqf(t, string(w.id)+".moodCostMul", p.MoodCostMul, w.perk.moodCost)
		eqf(t, string(w.id)+".festivalMul", p.FestivalMul, w.perk.festival)
		eqf(t, string(w.id)+".eqHighChance", p.EqHighChance, w.perk.eqHigh)
		eqf(t, string(w.id)+".viralWeightMul", p.ViralWeightMul, w.perk.viral)
		if !sameF(p.SpeedByDrink, w.perk.speedBy) {
			t.Errorf("%s.speedByDrink = %v, want %v", w.id, p.SpeedByDrink, w.perk.speedBy)
		}
		if !sameF(p.PriceByDrink, w.perk.priceBy) {
			t.Errorf("%s.priceByDrink = %v, want %v", w.id, p.PriceByDrink, w.perk.priceBy)
		}
		if len(p.StarBonus) != len(w.perk.starBonus) || (len(p.StarBonus) > 0 && !reflect.DeepEqual(p.StarBonus, w.perk.starBonus)) {
			t.Errorf("%s.starBonus = %v, want %v", w.id, p.StarBonus, w.perk.starBonus)
		}
	}
}

func sameF(a, b map[Drink]float64) bool {
	if len(a) != len(b) {
		return false
	}
	for _, d := range AllDrinks {
		if math.Abs(a[d]-b[d]) > 1e-12 {
			return false
		}
	}
	return true
}

func TestConfigTraits(t *testing.T) {
	c := loadTestConfig(t)
	want := []struct {
		id              Trait
		name            string
		c, s            float64
		shown           Shown
		shownName       string
		speed, moodCost float64
		aura            bool
		complaint       *int32
		leave           *float64
	}{
		{"eq_high", "高情商", 1.4, 1.2, "eq_high", "高情商", 1, 1, true, nil, nil},
		{"workhorse", "劳模", 1.0, 1.0, "workhorse", "劳模", 1.2, 1.5, false, nil, nil},
		{"chill", "佛系", 0.9, 0.85, "chill", "佛系", 1, 1, false, nil, nil},
		{"fragile", "玻璃心", 1.1, 0.9, "refined", "细腻", 1, 1, false, ptr(int32(-30)), ptr(0.3)},
		{"sly", "阴险", 1.1, 1.5, "shrewd", "精明", 1, 1, false, nil, nil},
	}
	if len(c.Traits) != len(want) {
		t.Fatalf("性格数 = %d, want %d", len(c.Traits), len(want))
	}
	for i, w := range want {
		g := c.Traits[i]
		if g.ID != w.id {
			t.Errorf("traits[%d].id = %s, want %s", i, g.ID, w.id)
			continue
		}
		if c.Lines[g.NameKey] != w.name {
			t.Errorf("%s 名称 = %q, want %q", w.id, c.Lines[g.NameKey], w.name)
		}
		if c.Lines[g.EffectKey] == "" {
			t.Errorf("%s effectKey %q 不在 lines.json", w.id, g.EffectKey)
		}
		eqf(t, string(w.id)+".c", g.C, w.c)
		eqf(t, string(w.id)+".s", g.S, w.s)
		if g.Shown != w.shown {
			t.Errorf("%s.shown = %s, want %s", w.id, g.Shown, w.shown)
		}
		if got := c.Lines[shownKey(g.Shown)]; got != w.shownName {
			t.Errorf("%s 表面性格名称 = %q, want %q", w.id, got, w.shownName)
		}
		e := g.Effects
		eqf(t, string(w.id)+".speedMul", e.SpeedMul, w.speed)
		eqf(t, string(w.id)+".moodCostMul", e.MoodCostMul, w.moodCost)
		if e.Aura != w.aura {
			t.Errorf("%s.aura = %v, want %v", w.id, e.Aura, w.aura)
		}
		if (e.ComplaintMood == nil) != (w.complaint == nil) || (e.ComplaintMood != nil && *e.ComplaintMood != *w.complaint) {
			t.Errorf("%s.complaintMood 不符", w.id)
		}
		if (e.LeaveChance == nil) != (w.leave == nil) || (e.LeaveChance != nil && *e.LeaveChance != *w.leave) {
			t.Errorf("%s.leaveChance 不符", w.id)
		}
	}
}

func shownKey(s Shown) string {
	if s == ShownRefined || s == ShownShrewd {
		return "shown." + string(s)
	}
	return "trait." + string(s)
}

func ptr[T any](v T) *T { return &v }

func TestConfigDrinks(t *testing.T) {
	c := loadTestConfig(t)
	want := []struct {
		id                            Drink
		name                          string
		cost, price, baseTime, weight float64
		unlock                        int32
	}{
		{"espresso", "意式浓缩", 4, 15, 4, 15, 1},
		{"americano", "美式", 5, 18, 4, 25, 1},
		{"latte", "拿铁", 8, 25, 6, 30, 1},
		{"cappuccino", "卡布奇诺", 8, 25, 6, 20, 2},
		{"mocha", "摩卡", 10, 30, 6, 10, 4},
		{"coldbrew", "冷萃", 12, 38, 8, 10, 6}, // v2.2：第 6 周解锁
	}
	if len(c.Drinks) != len(want) {
		t.Fatalf("饮品数 = %d, want %d", len(c.Drinks), len(want))
	}
	for i, w := range want {
		g := c.Drinks[i]
		if g.ID != w.id || AllDrinks[i] != w.id {
			t.Errorf("drinks[%d].id = %s, want %s（与 AllDrinks 同序）", i, g.ID, w.id)
			continue
		}
		if c.Lines[g.NameKey] != w.name {
			t.Errorf("%s 名称 = %q, want %q", w.id, c.Lines[g.NameKey], w.name)
		}
		eqf(t, string(w.id)+".cost", g.Cost, w.cost)
		eqf(t, string(w.id)+".price", g.Price, w.price)
		eqf(t, string(w.id)+".baseTime", g.BaseTime, w.baseTime)
		eqf(t, string(w.id)+".orderWeight", g.OrderWeight, w.weight)
		if g.UnlockWeek != w.unlock {
			t.Errorf("%s.unlockWeek = %d, want %d", w.id, g.UnlockWeek, w.unlock)
		}
	}
	if !reflect.DeepEqual(c.Balance.DrinkGroups["hot"], []Drink{"espresso", "americano", "latte", "cappuccino", "mocha"}) {
		t.Errorf("drinkGroups.hot = %v", c.Balance.DrinkGroups["hot"])
	}
	if !reflect.DeepEqual(c.Balance.DrinkGroups["milk"], []Drink{"latte", "cappuccino", "mocha"}) {
		t.Errorf("drinkGroups.milk = %v", c.Balance.DrinkGroups["milk"])
	}
	if !reflect.DeepEqual(c.Balance.BreedGroups["small"], []Breed{"teddy", "bichon", "dachs_long", "dachs_short"}) {
		t.Errorf("breedGroups.small = %v", c.Balance.BreedGroups["small"])
	}
}

func TestConfigNews(t *testing.T) {
	c := loadTestConfig(t)
	want := []struct {
		id      string
		title   string
		targets []string
		m       float64
		hold    int32
		weight  float64
		trigger string
	}{
		{"NEWS_ROYAL", "某国女王的短腿爱犬", []string{"corgi"}, 1.5, 21, 8, "random"},
		{"NEWS_MEME", "\"狗头保命\"表情包刷屏", []string{"shiba"}, 1.5, 14, 10, "random"},
		{"NEWS_GUIDE", "导盲犬陪主人考上大学", []string{"golden"}, 1.3, 14, 10, "random"},
		{"NEWS_IQ", "《狗狗智商排行榜》刷屏", []string{"teddy"}, 1.3, 14, 10, "random"},
		{"NEWS_RACE", "腊肠犬短腿赛跑大赛爆火", []string{"dachs_long", "dachs_short"}, 1.6, 14, 8, "random"},
		{"NEWS_LIMIT", "某市发布大型犬限养令", []string{"golden"}, 0.7, 21, 6, "random"},
		{"NEWS_PARADE", "某市小型犬上街游行抗议", []string{"small"}, 0.6, 21, 5, "random"},
		{"NEWS_FIGHT", "两个品种的狗为争地盘大打出手", []string{"random2"}, 0.4, 7, 4, "random"},
		{"NEWS_VALENTINE", "情人节", []string{"bichon"}, 1.5, 7, 0, "calendar"},
		{"NEWS_SPRING", "春节\"旺旺年\"", []string{"tianyuan"}, 1.4, 7, 0, "calendar"},
		{"NEWS_COOLDOWN", "跟风养宠弃养潮调查", []string{"lastHot"}, 0.7, 14, 0, "fade"},
	}
	if len(c.News) != len(want) {
		t.Fatalf("新闻数 = %d, want %d", len(c.News), len(want))
	}
	for i, w := range want {
		g := c.News[i]
		if g.ID != w.id {
			t.Errorf("news[%d].id = %s, want %s", i, g.ID, w.id)
			continue
		}
		if c.Lines[g.TitleKey] != w.title {
			t.Errorf("%s 标题 = %q, want %q", w.id, c.Lines[g.TitleKey], w.title)
		}
		if !reflect.DeepEqual(g.Targets, w.targets) {
			t.Errorf("%s.targets = %v, want %v", w.id, g.Targets, w.targets)
		}
		eqf(t, w.id+".m", g.M, w.m)
		eqi(t, w.id+".holdDays", g.HoldDays, w.hold)
		eqf(t, w.id+".weight", g.Weight, w.weight)
		if g.Trigger != w.trigger {
			t.Errorf("%s.trigger = %s, want %s", w.id, g.Trigger, w.trigger)
		}
		if g.Viral != (w.id == "NEWS_MEME") {
			t.Errorf("%s.viral = %v", w.id, g.Viral)
		}
	}
}

func TestConfigTells(t *testing.T) {
	c := loadTestConfig(t)
	want := []struct {
		trait Trait
		text  string
	}{
		{"sly", "简历写着\"前店销冠\"，问它招牌饮品却答不上来"},
		{"sly", "说话时眼睛一直瞟收银台"},
		{"sly", "主动打听其他员工的工资"},
		{"fragile", "问它上一份工作为什么辞职，耳朵一下子耷拉下来"},
		{"fragile", "反复确认\"这里的客人凶不凶\""},
		{"fragile", "尾巴一直夹得紧紧的"},
	}
	if len(c.Tells) != len(want) {
		t.Fatalf("线索数 = %d, want %d", len(c.Tells), len(want))
	}
	for i, w := range want {
		g := c.Tells[i]
		if g.Trait != w.trait || c.Lines[g.TextKey] != w.text {
			t.Errorf("tells[%d] = %s %q, want %s %q", i, g.Trait, c.Lines[g.TextKey], w.trait, w.text)
		}
	}
}

func TestConfigBalance(t *testing.T) {
	b := loadTestConfig(t).Balance
	f := []struct {
		key       string
		got, want float64
	}{
		{"startGold", b.StartGold, 1000},
		{"skillStep", b.SkillStep, 0.1},
		{"wageRefP", b.WageRefP, 50},
		{"wageStarStep", b.WageStarStep, 0.15},
		{"slyRaiseRate", b.SlyRaiseRate, 0.1},
		{"serveStarStep", b.ServeStarStep, 0.15},
		{"lowMoodSpeedMul", b.LowMoodSpeedMul, 0.7},
		{"slySoloAttrMul", b.SlySoloAttrMul, 0.8},
		{"baseTraffic", b.BaseTraffic, 7.2},
		{"refAttr", b.RefAttr, 280},
		{"trafficElasticity", b.TrafficElasticity, 0.8},
		{"capRatio", b.CapRatio, 0.4},
		{"nominateRatio", b.NominateRatio, 0.4},
		{"lowMoodComplaint", b.LowMoodComplaint, 0.02},
		{"shortHoursMul", b.ShortHoursMul, 0.75},
		{"leaveChance", b.LeaveChance, 0.2},
		{"underpayRatio", b.UnderpayRatio, 0.8},
		{"intentHotM", b.IntentHotM, 1.3},
		{"raiseThreshold", b.RaiseThreshold, 1.05},
		{"firePayMul", b.FirePayMul, 2},
		{"poachRetainRaise", b.PoachRetainRaise, 0.1},
		{"topSellerM", b.TopSellerM, 1.3},
		{"topSellerRaise", b.TopSellerRaise, 0.2},
		{"unionTrafficMul", b.UnionTrafficMul, 1.1},
		{"applicantChance", b.ApplicantChance, 0.5},
		{"slySteal", b.SlySteal, 0.1},
		{"slyIncite", b.SlyIncite, 0.3},
		{"evidenceBoardRatio", b.EvidenceBoardRatio, 0.05},
		{"tellTrue", b.TellTrue, 0.6},
		{"tellFalse", b.TellFalse, 0.15},
		{"tellFalseSlyShare", b.TellFalseSlyShare, 0.5},
		{"tensionRef", b.TensionRef, 50},
		{"newsChance", b.NewsChance, 0.12},
		{"oppChance", b.OppChance, 0.4},
		{"warnChance", b.WarnChance, 0.3},
		{"breedMMin", b.BreedMMin, 0.4},
		{"breedMMax", b.BreedMMax, 2.0},
		{"newsDecay", b.NewsDecay, 0.3},
		{"newsSnap", b.NewsSnap, 0.02},
		{"fadeThreshold", b.FadeThreshold, 1.5},
		{"fadeChance", b.FadeChance, 0.5},
		{"crisisWageMul", b.CrisisWageMul, 0.85},
		{"jailbreakChance", b.JailbreakChance, 0.08},
		{"jailbreakWageMul", b.JailbreakWageMul, 0.4},
		{"jailbreakCaughtChance", b.JailbreakCaughtChance, 0.3},
		{"jailbreakFine", b.JailbreakFine, 500},
		{"jailbreakBounty", b.JailbreakBounty, 300},
		{"romanceSpeedMul", b.RomanceSpeedMul, 1.15},
		{"romanceBreakup", b.RomanceBreakup, 0.3},
	}
	for _, x := range f {
		eqf(t, x.key, x.got, x.want)
	}
	i := []struct {
		key       string
		got, want int32
	}{
		{"startDogCount", b.StartDogCount, 1},
		{"startStar", b.StartStar, 1},
		{"startMood", b.StartMood, 70},
		{"startLoyalty", b.StartLoyalty, 60},
		{"statMin", b.StatMin, 0},
		{"statMax", b.StatMax, 100},
		{"daysPerWeek", b.DaysPerWeek, 7},
		{"totalWeeks", b.TotalWeeks, 8},
		{"dayMinutes", b.DayMinutes, 480},
		{"maxStar", b.MaxStar, 3},
		{"slyRaiseEvery", b.SlyRaiseEvery, 4},
		{"lowMood", b.LowMood, 30},
		{"moodWorkCost", b.MoodWorkCost, -5},
		{"moodRestGain", b.MoodRestGain, 15},
		{"eqAura", b.EqAura, 2},
		{"complaintMood", b.ComplaintMood, -20},
		{"loyaltyFairPay", b.LoyaltyFairPay, 5},
		{"loyaltyUnderpay", b.LoyaltyUnderpay, -10},
		{"rageUnderpay", b.RageUnderpay, 10},
		{"loyaltyRefuseRaise", b.LoyaltyRefuseRaise, -15},
		{"staffCap", b.StaffCap, 5},
		{"cardCap", b.CardCap, 5},
		{"skillCountMin", b.SkillCountMin, 2},
		{"skillCountMax", b.SkillCountMax, 4},
		{"intentKeep", b.IntentKeep, 100},
		{"intentWeekly", b.IntentWeekly, -15},
		{"intentHot", b.IntentHot, -10},
		{"intentScandal", b.IntentScandal, -20},
		{"rageFireNoPay", b.RageFireNoPay, 40},
		{"poachLoyaltyLt", b.PoachLoyaltyLt, 40},
		{"poachDelayDays", b.PoachDelayDays, 3},
		{"poachRetainLoyalty", b.PoachRetainLoyalty, 20},
		{"unionRageTrigger", b.UnionRageTrigger, 100},
		{"strikeDays", b.StrikeDays, 3},
		{"rageAfterStrike", b.RageAfterStrike, 50},
		{"unionFlyerEvery", b.UnionFlyerEvery, 50},
		{"evidenceComplaints", b.EvidenceComplaints, 2},
		{"evidenceComplaintDays", b.EvidenceComplaintDays, 7},
		{"evidenceMoodDays", b.EvidenceMoodDays, 3},
		{"fragileRevealComplaints", b.FragileRevealComplaints, 2},
		{"tensionStart", b.TensionStart, 50},
		{"tensionDaily", b.TensionDaily, 3},
		{"tensionBadHit", b.TensionBadHit, -25},
		{"tensionOppAccept", b.TensionOppAccept, 5},
		{"warningsPerWeek", b.WarningsPerWeek, 2},
		{"crisisWeeks", b.CrisisWeeks, 2},
		{"crisisDays", b.CrisisDays, 14},
		{"crisisLoyalty", b.CrisisLoyalty, -10},
		{"jailbreakWeekMin", b.JailbreakWeekMin, 3},
		{"jailbreakWeekMax", b.JailbreakWeekMax, 6},
		{"jailbreakPoliceWeekMin", b.JailbreakPoliceWeekMin, 2},
		{"jailbreakPoliceWeekMax", b.JailbreakPoliceWeekMax, 4},
		{"jailbreakAwayWeeks", b.JailbreakAwayWeeks, 2},
		{"jailbreakReturnLoyalty", b.JailbreakReturnLoyalty, 100},
		{"romanceBreakupMood", b.RomanceBreakupMood, -40},
		{"romanceDays", b.RomanceDays, 7},
		{"jailbreakCheckDays", b.JailbreakCheckDays, 3},
		{"doorShibaDays", b.DoorShibaDays, 7},
		{"doorShibaLoyalty", b.DoorShibaLoyalty, 100},
		{"doorShibaStar", b.DoorShibaStar, 2},
		{"namesMinPool", b.NamesMinPool, 40},
		{"nameMaxLen", b.NameMaxLen, 3},
		{"nameSuffixStart", b.NameSuffixStart, 2},
	}
	for _, x := range i {
		eqi(t, x.key, x.got, x.want)
	}
	slices := []struct {
		key       string
		got, want any
	}{
		{"startDrinks", b.StartDrinks, []Drink{"espresso", "americano", "latte"}},
		{"starCups", b.StarCups, []int32{60, 120}},
		{"starChances", b.StarChances, []float64{0.70, 0.25, 0.05}},
		{"calendar", b.Calendar, []CalendarEntry{{4, 1, "NEWS_VALENTINE"}, {8, 1, "NEWS_SPRING"}}},
	}
	for _, x := range slices {
		if !reflect.DeepEqual(x.got, x.want) {
			t.Errorf("%s = %v, want %v", x.key, x.got, x.want)
		}
	}
	if b.FadeNews != "NEWS_COOLDOWN" {
		t.Errorf("fadeNews = %s", b.FadeNews)
	}
}

func TestConfigUI(t *testing.T) {
	c := loadTestConfig(t)
	eqi(t, "ui.maxVisitors", c.UI.MaxVisitors, 3)
	eqf(t, "ui.effWarn", c.UI.EffWarn, 2.0)
	eqf(t, "ui.openSeconds", c.UI.OpenSeconds, 20)

	files, err := config.Files()
	if err != nil {
		t.Fatal(err)
	}
	var raw struct {
		Regions map[string][]int `json:"regions"`
		Palette []string         `json:"palette"`
	}
	if err := json.Unmarshal(files["ui.json"], &raw); err != nil {
		t.Fatal(err)
	}
	regions := map[string][]int{
		"topBar":     {0, 0, 480, 18},
		"counter":    {0, 18, 320, 172},
		"staffList":  {320, 18, 160, 136},
		"todayList":  {320, 154, 160, 60},
		"dialog":     {0, 190, 320, 80},
		"actions":    {320, 214, 160, 56},
		"resumeCard": {220, 30, 96, 130}, // v2.5 / A246：加高以容纳 4 行技能
		"popup":      {120, 45, 240, 180},
	}
	if !reflect.DeepEqual(raw.Regions, regions) {
		t.Errorf("ui.regions = %v, want %v", raw.Regions, regions)
	}
	palette := []string{
		"#1b1420", "#3a2a32", "#5c3d2e", "#8a5a3c", "#c08552", "#e3b27a", "#f5e6c8", "#f0a6a0",
		"#fff8ec", "#7fbfa4", "#4e8a74", "#e86a5c", "#f2c14e", "#6c8fd1", "#9a8c98", "#2b2440",
	}
	if !reflect.DeepEqual(raw.Palette, palette) {
		t.Errorf("ui.palette = %v", raw.Palette)
	}
}

// S7b：客人类型表（3.6.1、guests.json）。
func TestConfigGuests(t *testing.T) {
	c := loadTestConfig(t)
	if len(c.Guests) == 0 {
		t.Fatal("guests.json 不能为空")
	}
	stars := int(c.Balance.MaxStar)
	for _, g := range c.Guests {
		if len(g.PayMulByStar) != stars || len(g.FeedbackKeys) != stars {
			t.Errorf("%s 的数组长度 = %d / %d, want %d",
				g.ID, len(g.PayMulByStar), len(g.FeedbackKeys), stars)
		}
		if c.Lines[g.NameKey] == "" {
			t.Errorf("%s 缺少名字文案 %s", g.ID, g.NameKey)
		}
		for _, key := range g.FeedbackKeys {
			if c.Lines[key] == "" {
				t.Errorf("%s 缺少反馈文案 %s", g.ID, key)
			}
		}
	}
	var picky, rich *GuestDef
	for i := range c.Guests {
		switch c.Guests[i].ID {
		case "picky":
			picky = &c.Guests[i]
		case "rich":
			rich = &c.Guests[i]
		}
	}
	if picky == nil || picky.PayMulByStar[0] >= picky.PayMulByStar[stars-1] {
		t.Error("挑剔客低星级应比高星级给得少")
	}
	if rich == nil || rich.PayMulByStar[0] <= 1 {
		t.Error("大方的熟客低星级也应给足")
	}
}

// v2.4 / S8-b：新配置键的默认值必须保持 3.6 原行为（双路径范式 A158、A196）。
func TestConfigS8bDefaults(t *testing.T) {
	c := loadTestConfig(t)
	b := &c.Balance
	if b.DailyCupsEnabled {
		t.Error("dailyCupsEnabled 默认应为 false（默认路径逐位不变）")
	}
	if len(b.DailyCupsByStar) != int(b.MaxStar) {
		t.Errorf("dailyCupsByStar 长度 = %d, want maxStar = %d", len(b.DailyCupsByStar), b.MaxStar)
	}
	if len(b.DailyCupsByStar) > 0 {
		lo, hi := b.DailyCupsByStar[0], b.DailyCupsByStar[len(b.DailyCupsByStar)-1]
		if lo <= 0 || hi < lo {
			t.Errorf("每日杯数上限应随星级递增且为正：%v", b.DailyCupsByStar)
		}
	}
	if b.PaydayWeekday != b.DaysPerWeek {
		t.Errorf("paydayWeekday 默认应为每周第 %d 天，实际 %d", b.DaysPerWeek, b.PaydayWeekday)
	}
	if b.T0CandidateCount <= 0 || b.T0CandidateCount > b.StaffCap {
		t.Errorf("t0CandidateCount = %d 不合理", b.T0CandidateCount)
	}
	if !b.LiveDailyCupsEnabled {
		t.Error("正式玩家流程应开启每日杯数上限")
	}
	if b.LivePaydayWeekday <= 0 || b.LivePaydayWeekday >= b.DaysPerWeek {
		t.Errorf("正式流程发薪日 = %d，应在每周之内且不是周结算日", b.LivePaydayWeekday)
	}
}

// v2.5 / S10-B：口碑与商店配置默认关闭，正式流程由 app.Init 覆盖（A196/A216）。
func TestConfigS10bDefaults(t *testing.T) {
	c := loadTestConfig(t)
	b := &c.Balance
	if b.ReputationEnabled || !b.LiveReputationEnabled {
		t.Error("口碑默认关闭、正式流程开启")
	}
	if b.ReputationInit < b.ReputationMin || b.ReputationInit > b.ReputationMax {
		t.Errorf("声望初值应在 [%d,%d] 内", b.ReputationMin, b.ReputationMax)
	}
	if b.ReputationGood <= 0 || b.ReputationBad >= 0 {
		t.Error("好评应涨声望、差评应掉声望")
	}
	if b.GoodReviewChance <= 0 || b.GoodReviewChance > 1 {
		t.Errorf("好评概率 = %v", b.GoodReviewChance)
	}
	if b.ShopPromoPrice <= 0 || b.ShopPromoMul <= 1 || b.ShopPromoDays <= 0 {
		t.Error("商店价格 / 宣传乘数 / 持续天数不合法")
	}
	if len(b.ShopStaffPrices) == 0 || b.ShopStaffCapStart+int32(len(b.ShopStaffPrices)) > b.StaffCap {
		// 正式流程阶梯可超过 core 的 staffCap=5，但至少要有起始上限与价格表
		if b.ShopStaffCapStart <= 0 {
			t.Error("扩编起始上限不合法")
		}
	}
	for i, p := range b.ShopStaffPrices {
		if p <= 0 || (i > 0 && p <= b.ShopStaffPrices[i-1]) {
			t.Error("扩编价格应递增且为正")
		}
	}
	if len(b.CoffeeScoreByStar) != int(b.MaxStar) || len(b.CoffeeRuinChanceByStar) != int(b.MaxStar) ||
		len(b.CoffeeTipByGrade) != 5 {
		t.Error("咖啡评分 / 搞砸概率 / 5 档小费数组长度不合法")
	}
	// v2.5（A236）：保底分随星级递增且不超过 100
	if len(b.CoffeeScoreFloorByStar) == 0 {
		t.Error("缺少 coffeeScoreFloorByStar")
	}
	for i, v := range b.CoffeeScoreFloorByStar {
		if v <= 0 || v > 100 || (i > 0 && v < b.CoffeeScoreFloorByStar[i-1]) {
			t.Errorf("咖啡保底分应递增且在 0..100：%v", b.CoffeeScoreFloorByStar)
			break
		}
	}
	// v2.5（A237）：疲劳支路默认关闭、正式流程开启；休息恢复 > 每日累积
	if b.FatigueEnabled || !b.LiveFatigueEnabled {
		t.Error("疲劳默认关闭、正式流程开启")
	}
	if b.FatiguePerDay <= 0 || b.FatigueRest <= b.FatiguePerDay || b.FatigueMax <= 0 ||
		b.FatigueWarn < 0 || b.FatigueWarn > b.FatigueMax || b.FatigueSlowMul <= 1 {
		t.Errorf("疲劳配置不合法：%+v", b)
	}
}

func TestConfigLinesAndNames(t *testing.T) {
	c := loadTestConfig(t)
	errKeys := []string{
		ErrWrongPhase, ErrNoVisitor, ErrBadOption, ErrNeedDog, ErrNotToday, ErrStaffFull, ErrCardsFull,
		ErrNoDog, ErrOnLeave, ErrNotStarted, ErrNoEvidence, ErrLastDog, ErrNoCard,
		ErrVisitorsPending, ErrNoStaff, ErrNotImplemented, ErrNoSkill,
		OptHire, OptKeepCard, OptReject, OptRaiseAccept, OptRaiseRefuse, OptPoachRetain, OptPoachFarewell,
		OptTopKeep, OptTopRelease, OptUnionNegotiate, OptUnionResist, OptConfirm, OptOK,
	}
	for _, k := range append(errKeys, LineKeys()...) {
		if c.Lines[k] == "" {
			t.Errorf("lines.json 缺少 %s", k)
		}
	}
	if !strings.Contains(c.Lines[ErrVisitorsPending], "{"+VarPendingCount+"}") {
		t.Errorf("%s 应含变量 {n}", ErrVisitorsPending)
	}

	if int32(len(c.Names)) < c.Balance.NamesMinPool {
		t.Errorf("名字池 %d 个，少于 %d", len(c.Names), c.Balance.NamesMinPool)
	}
	seen := map[string]bool{}
	for _, n := range c.Names {
		if n != strings.TrimSpace(n) || n == "" {
			t.Errorf("名字 %q 未清洗", n)
		}
		if int32(utf8.RuneCountInString(n)) > c.Balance.NameMaxLen {
			t.Errorf("名字 %q 超过 %d 个字", n, c.Balance.NameMaxLen)
		}
		if seen[n] {
			t.Errorf("名字 %q 重复", n)
		}
		seen[n] = true
	}
}

// 新增配置：点单权重正式支路默认关闭、正式流程开启；完美动画阈值在 0..100。
func TestConfigLiveOrderWeightsAndPerfectAnim(t *testing.T) {
	c := loadTestConfig(t)
	b := &c.Balance
	if b.OrderWeightsLive {
		t.Error("orderWeightsLive 默认应为 false（默认路径逐位不变）")
	}
	if !b.LiveOrderWeightsEnabled || len(b.LiveOrderWeights) == 0 {
		t.Fatal("正式流程应开启并配置 liveOrderWeights")
	}
	for i := range c.Drinks {
		d := c.Drinks[i]
		w, ok := b.LiveOrderWeights[d.ID]
		if !ok || w <= 0 {
			t.Errorf("liveOrderWeights 缺少或非正：%s = %v", d.ID, w)
		}
	}
	if b.LiveOrderWeights[DrinkLatte] >= b.LiveOrderWeights[DrinkAmericano] {
		t.Errorf("live 权重里拿铁 %v 不应高于美式 %v", b.LiveOrderWeights[DrinkLatte], b.LiveOrderWeights[DrinkAmericano])
	}
	if b.CoffeePerfectAnimMin <= 0 || b.CoffeePerfectAnimMin > 100 {
		t.Errorf("coffeePerfectAnimMin = %v，应在 (0,100]", b.CoffeePerfectAnimMin)
	}
}
