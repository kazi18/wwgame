package core

import (
	"slices"
	"strconv"
	"strings"
	"testing"
)

// quietConfig：关掉晨报的随机抽取（资讯 / 机会 / 预警概率为 0），只保留 keep 中的事件，便于单独测试某个事件。
func quietConfig(t *testing.T, keep ...string) *Config {
	t.Helper()
	c := loadTestConfig(t)
	c.Balance.NewsChance, c.Balance.OppChance, c.Balance.WarnChance = 0, 0, 0
	c.Balance.ApplicantChance = 0
	var evs []EventDef
	for _, ev := range c.Events {
		if slices.Contains(keep, ev.ID) {
			evs = append(evs, ev)
		}
	}
	c.Events = evs
	return c
}

func mustEvent(t *testing.T, c *Config, id string) *EventDef {
	t.Helper()
	ev, ok := findEvent(c, id)
	if !ok {
		t.Fatalf("events.json 中没有 %s", id)
	}
	return ev
}

// eventDay：第 8 天（第 2 周）早晨，n 只狗，只有晨报抽到的 id 事件访客站在柜台前。
func eventDay(t *testing.T, c *Config, id string, dogs ...Dog) (GameState, Visitor) {
	t.Helper()
	s := morningState(t, c, dogs...)
	s.Day, s.Week = 8, 2
	r := Rng{State: 1}
	v, ok := triggerEvent(&s, &r, mustEvent(t, c, id), c)
	if !ok {
		t.Fatalf("%s 应生成访客", id)
	}
	s.Visitors = []Visitor{v}
	return s, v
}

func costMulOn(s *GameState, c *Config) float64 { return effectsMul(s, effCostMul, DrinkLatte, c) }

// 咖啡豆涨价（默认）：3 天后早晨起成本 ×1.2，持续 14 天；预警落地时 tension −25。
func TestBeanPriceDefault(t *testing.T) {
	c := quietConfig(t, "EVT_BEAN_PRICE")
	s, v := eventDay(t, c, "EVT_BEAN_PRICE", testDog(1, BreedTeddy, TraitChill, 1))
	if v.ExpiresDay != 11 || v.DefaultOption != "opt.decline" || v.Sprite != "npc_mole_bean" {
		t.Fatalf("访客 %+v", v)
	}
	s = mustDo(t, c, s, Action{Type: ActAnswer, VisitorID: v.ID, Option: "opt.decline"})
	tension := s.Tension
	for day := int32(8); day <= 26; day++ {
		if s.Day != day {
			t.Fatalf("应为第 %d 天", day)
		}
		want := 1.0
		if day >= 11 && day <= 24 {
			want = 1.2
		}
		near(t, "第 "+strconv.Itoa(int(day))+" 天成本乘数", costMulOn(&s, c), want)
		if day == 11 && s.Tension != ClampStat(tension+3*c.Balance.TensionDaily+c.Balance.TensionBadHit, c) {
			t.Errorf("预警落地时 tension 应 −25：%d", s.Tension)
		}
		s = AdvanceDay(&s, c)
	}
}

// 选"囤豆"：扣 300（计入 eventGold），成本始终不变。
func TestBeanPriceStock(t *testing.T) {
	c := quietConfig(t, "EVT_BEAN_PRICE")
	s, v := eventDay(t, c, "EVT_BEAN_PRICE", testDog(1, BreedTeddy, TraitChill, 1))
	gold := s.Gold
	s = mustDo(t, c, s, Action{Type: ActAnswer, VisitorID: v.ID, Option: "opt.stock_beans"})
	near(t, "囤豆扣 300", gold-s.Gold, 300)
	near(t, "计入 eventGold", s.Today.EventGold, -300)
	for i := 0; i < 20; i++ {
		near(t, "成本不变", costMulOn(&s, c), 1)
		s = AdvanceDay(&s, c)
	}
	if len(s.Pending) != 0 {
		t.Errorf("囤豆后不应有挂起效果：%+v", s.Pending)
	}
}

// 选默认选项（"算了 / 请回"）= AdvanceDay 的默认答复 = 顺延到过期后的默认结算：三者结果一致。
func TestDefaultOptionSameAsExpiry(t *testing.T) {
	c := quietConfig(t, "EVT_BEAN_PRICE")
	base, v := eventDay(t, c, "EVT_BEAN_PRICE", testDog(1, BreedTeddy, TraitChill, 1))
	byAnswer := mustDo(t, c, base, Action{Type: ActAnswer, VisitorID: v.ID, Option: v.DefaultOption})
	byAdvance := AdvanceDay(&base, c)

	// 顺延：访客挤在 Queue 里一直到过期（expiresDay 11 < 第 12 天）
	q := base
	q.Visitors = []Visitor{}
	q.Queue = []Visitor{v}
	for q.Day < 12 {
		q.Day++
		r := Rng{State: q.RngState}
		buildMorningVisitors(&q, &r, nil, c)
		q.Queue = append(q.Queue, q.Visitors...)
		q.Visitors = []Visitor{}
	}
	if !containsNote(q.Today.Notes, NoteEventExpired) || len(q.Queue) != 0 {
		t.Fatalf("过期后应按默认结算并记一笔：notes %v queue %d", q.Today.Notes, len(q.Queue))
	}
	for name, s := range map[string]GameState{"answer": byAnswer, "advance": byAdvance} {
		if len(s.Pending) != 1 || s.Pending[0].Kind != PendEffects || s.Pending[0].Day != 11 || s.Pending[0].Branch != BranchDefault {
			t.Errorf("%s：挂起项 %+v", name, s.Pending)
		}
	}
	// 过期时（第 12 天）已过生效日 11：立即生效
	near(t, "过期后默认效果立即生效", costMulOn(&q, c), 1.2)
}

// 探店博主：attr ≥ 110 → 客流 ×1.2 / 7 天；< 110 → ×0.9；没选狗 → err.need_dog；机会被接受 tension +5。
func TestBloggerPassFail(t *testing.T) {
	c := quietConfig(t, "EVT_BLOGGER")
	star := testDog(1, BreedCorgi, TraitEqHigh, 1) // 70 × 1.4 × 1.15 = 112.7
	weak := testDog(2, BreedTeddy, TraitChill, 1)  // 80 × 0.9 = 72
	s, v := eventDay(t, c, "EVT_BLOGGER", star, weak)
	opt := "opt.let_dog_host"
	wantReason(t, c, s, Action{Type: ActAnswer, VisitorID: v.ID, Option: opt}, ErrNeedDog)
	wantReason(t, c, s, Action{Type: ActAnswer, VisitorID: v.ID, Option: opt, DogID: 99}, ErrNeedDog)

	pass := mustDo(t, c, s, Action{Type: ActAnswer, VisitorID: v.ID, Option: opt, DogID: 1})
	near(t, "pass 客流", Derive(&pass, c).TrafficMul, 1.2)
	if pass.Tension != ClampStat(s.Tension+c.Balance.TensionOppAccept, c) {
		t.Errorf("接受机会 tension +5：%d → %d", s.Tension, pass.Tension)
	}
	fail := mustDo(t, c, s, Action{Type: ActAnswer, VisitorID: v.ID, Option: opt, DogID: 2})
	near(t, "fail 客流", Derive(&fail, c).TrafficMul, 0.9)

	x := pass
	for i := 0; i < 7; i++ {
		x = AdvanceDay(&x, c)
	}
	near(t, "7 天后到期", Derive(&x, c).TrafficMul, 1)

	no := mustDo(t, c, s, Action{Type: ActAnswer, VisitorID: v.ID, Option: "opt.no_thanks"})
	if no.Tension != s.Tension || Derive(&no, c).TrafficMul != 1 {
		t.Error("不用了：无事、tension 不变")
	}
}

// 固定种子、1000 个早晨：tension 低时机会事件明显比高时多（3.10）。
func TestOpportunityVsTension(t *testing.T) {
	c := loadTestConfig(t)
	count := func(tension int32) int {
		s := morningState(t, c, testDog(1, BreedTeddy, TraitChill, 1), testDog(2, BreedShiba, TraitChill, 1))
		s.Day, s.Week = 8, 2
		r := Rng{State: 20261104}
		n := 0
		for i := 0; i < 1000; i++ {
			x := s.Clone()
			x.Tension = tension
			buildNewspaper(&x, &r, c)
			for _, it := range x.Newspaper {
				if it.Tag == TagOpportunity {
					n++
				}
			}
		}
		return n
	}
	low, high := count(20), count(80)
	t.Logf("机会：tension 20 → %d / 1000，tension 80 → %d / 1000", low, high)
	if low < 550 || low > 730 || high < 100 || high > 220 || low < 3*high {
		t.Errorf("机会次数不符合 0.4 × (100 − t) / 50：low %d high %d", low, high)
	}
}

// 固定种子 1000 位阴险面试者：带阴险线索的比例在 55%–65%（3.9）。
func TestSlyTellRatio(t *testing.T) {
	c := loadTestConfig(t)
	r := Rng{State: 20261104}
	n := 0
	for i := 0; i < 1000; i++ {
		if tell := pickTell(TraitSly, &r, c); tell != "" {
			if !strings.HasPrefix(tell, "tell_sly_") {
				t.Fatalf("阴险面试者露出了非阴险线索 %s", tell)
			}
			n++
		}
	}
	t.Logf("阴险线索 %d / 1000", n)
	if n < 550 || n > 650 {
		t.Errorf("阴险线索比例 %d / 1000 不在 55%%–65%%", n)
	}
}

// ---------------------------------------------------------------- 补充

func TestConditions(t *testing.T) {
	c := loadTestConfig(t)
	s := morningState(t, c, testDog(1, BreedTeddy, TraitChill, 1), testDog(2, BreedShiba, TraitChill, 1))
	s.Week = 3
	s.Dogs[1].Loyalty = 35
	s.Flags = map[string]int32{"x": 1}
	for _, x := range []struct {
		cond Condition
		want bool
	}{
		{Condition{}, true},
		{Condition{CondWeekGte: 3.0}, true}, {Condition{CondWeekGte: 4.0}, false},
		{Condition{CondWeekLte: 3.0}, true}, {Condition{CondWeekLte: 2.0}, false},
		{Condition{CondAnyDogLoyaltyLt: 40.0}, true}, {Condition{CondAnyDogLoyaltyLt: 35.0}, false},
		{Condition{CondHasDrink: "cappuccino"}, true}, {Condition{CondHasDrink: "mocha"}, false},
		{Condition{CondFlag: "x"}, true}, {Condition{CondFlag: "y"}, false},
		{Condition{CondNotFlag: "y"}, true}, {Condition{CondNotFlag: "x"}, false},
		{Condition{CondMinStaff: 2.0}, true}, {Condition{CondMinStaff: 3.0}, false},
		{Condition{CondWeekGte: 1.0, CondMinStaff: 3.0}, false},
		{Condition{CondWeekGte: "3"}, false},
		{Condition{"zzUnknown": 1.0}, false},
	} {
		if got := conditionHolds(&s, x.cond, c); got != x.want {
			t.Errorf("condition %v = %v, want %v", x.cond, got, x.want)
		}
	}
}

// 预警：每周最多 warningsPerWeek 条；已满时不判定、不消耗随机数。冷却期间不会再抽到同一事件。
func TestWarningCapAndCooldown(t *testing.T) {
	c := loadTestConfig(t)
	c.Balance.NewsChance, c.Balance.OppChance = 0, 0
	s := morningState(t, c, testDog(1, BreedTeddy, TraitChill, 1))
	s.Day, s.Week, s.Tension = 8, 2, 100
	r := Rng{State: 5}
	total := 0
	for day := 0; day < 7; day++ {
		buildNewspaper(&s, &r, c)
		for _, it := range s.Newspaper {
			if it.Tag == TagWarning {
				total++
			}
		}
	}
	if total != int(c.Balance.WarningsPerWeek) || s.WarningsThisWeek != c.Balance.WarningsPerWeek {
		t.Fatalf("一周预警 %d 条，应恰为 %d", total, c.Balance.WarningsPerWeek)
	}
	before := r.State
	c.Balance.NewsChance = 0
	x := s.Clone()
	x.Tension = 0 // 机会判定也会消耗 1 个随机数
	buildNewspaper(&x, &r, c)
	probe := Rng{State: before}
	probe.Next01() // 资讯判定
	probe.Next01() // 资讯事件抽取（info 池非空）
	probe.Next01() // 机会判定
	if r.State != probe.State {
		t.Error("本周预警已满时不应再消耗随机数")
	}
	for id, left := range s.Cooldowns {
		if ev, _ := findEvent(c, id); ev.CooldownDays != left && left > ev.CooldownDays {
			t.Errorf("%s 冷却 %d", id, left)
		}
	}
}

// 情人节（第 4 周第 1 天）：比熊 m = 1 + 0.5 × 2 = 2.0；退烧：m ≥ 1.5 回落开始时，命中则次日 m = 0.7。
func TestCalendarAndFade(t *testing.T) {
	c := quietConfig(t)
	s := morningState(t, c, testDog(1, BreedTeddy, TraitChill, 1))
	s.Day, s.Week = 21, 3
	s.Phase = PhaseEvening
	s = mustDo(t, c, s, Action{Type: ActNextDay})
	if s.Day != 22 || s.Week != 4 {
		t.Fatalf("day %d week %d", s.Day, s.Week)
	}
	near(t, "情人节比熊 m", s.BreedM[BreedBichon].M, 2.0)
	if s.BreedM[BreedBichon].HoldDaysLeft != 7 || len(s.Newspaper) == 0 || s.Newspaper[0].ID != "NEWS_VALENTINE" {
		t.Errorf("情人节新闻：%+v %+v", s.BreedM[BreedBichon], s.Newspaper)
	}

	c.Balance.FadeChance = 1
	f := morningState(t, c, testDog(1, BreedTeddy, TraitChill, 1))
	f.Day, f.Week, f.Phase = 7, 1, PhaseEvening
	setBreedNews(&f, BreedShiba, 1.5, 0, false, c)
	setBreedNews(&f, BreedCorgi, 1.4, 0, false, c)
	f = mustDo(t, c, f, Action{Type: ActNextDay})
	near(t, "退烧后柴犬 m", f.BreedM[BreedShiba].M, 0.7)
	if f.LastHotBreed != BreedShiba || f.BreedM[BreedShiba].HoldDaysLeft != 14 {
		t.Errorf("lastHot %s hold %d", f.LastHotBreed, f.BreedM[BreedShiba].HoldDaysLeft)
	}
	near(t, "m < 1.5 的柯基只回落", f.BreedM[BreedCorgi].M, 1.28)
	if !slices.ContainsFunc(f.Newspaper, func(n NewsItem) bool { return n.ID == "NEWS_COOLDOWN" && n.Vars[VarBreeds] == "shiba" }) {
		t.Errorf("晨报应有退烧新闻：%+v", f.Newspaper)
	}
}

func TestBreedTargets(t *testing.T) {
	c := loadTestConfig(t)
	s := GameState{}
	for seed := uint32(1); seed <= 50; seed++ {
		r := Rng{State: seed}
		got := resolveBreedTargets(&s, &r, []string{BreedRandom2}, c)
		if len(got) != 2 || got[0] == got[1] {
			t.Fatalf("random2 = %v", got)
		}
	}
	if got := resolveBreedTargets(&s, nil, []string{BreedSmall}, c); !slices.Equal(got, c.Balance.BreedGroups[BreedSmall]) {
		t.Errorf("small = %v", got)
	}
	if got := resolveBreedTargets(&s, nil, []string{BreedLastHot}, c); len(got) != 0 {
		t.Error("lastHot 为空时没有目标")
	}
	s.LastHotBreed = BreedGolden
	if got := resolveBreedTargets(&s, nil, []string{BreedLastHot, "teddy"}, c); !slices.Equal(got, []Breed{BreedGolden, BreedTeddy}) {
		t.Errorf("lastHot + teddy = %v", got)
	}
}

// EVT_VIRAL 选狗：柴犬权重 ×2（Q2）。
func TestViralShibaWeight(t *testing.T) {
	c := loadTestConfig(t)
	s := morningState(t, c, testDog(1, BreedTeddy, TraitChill, 1), testDog(2, BreedShiba, TraitChill, 1))
	r := Rng{State: 7}
	shiba := 0
	for i := 0; i < 3000; i++ {
		if s.Dogs[pickDogIndex(&s, &r, true, c)].Breed == BreedShiba {
			shiba++
		}
	}
	if shiba < 1900 || shiba > 2100 {
		t.Errorf("柴犬被选中 %d / 3000，应约 2/3", shiba)
	}
	ev := mustEvent(t, c, "EVT_VIRAL")
	x := s.Clone()
	r = Rng{State: 7}
	triggerEvent(&x, &r, ev, c)
	n := 0
	for _, d := range x.Dogs {
		n += len(d.AttrMods)
	}
	if n != 1 || !ev.Viral {
		t.Errorf("走红应只给 1 只狗加 attr：%d", n)
	}
}

// 美食评论家：3 天后打烊时按当班平均星级判定，生成晚间通报；pass 客流 ×1.2 / 14 天，从次日起生效。
func TestCriticDelayedCheck(t *testing.T) {
	for _, tc := range []struct {
		star int32
		mul  float64
		key  string
	}{{3, 1.2, "visit.critic_pass"}, {1, 1, "visit.critic_fail"}} {
		c := quietConfig(t, "EVT_CRITIC")
		s := morningState(t, c, testDog(1, BreedTeddy, TraitChill, tc.star))
		s.Day, s.Week = 8, 2
		r := Rng{State: 1}
		if _, ok := triggerEvent(&s, &r, mustEvent(t, c, "EVT_CRITIC"), c); ok {
			t.Fatal("评论家没有选项，不应生成早晨访客")
		}
		for s.Day < 11 {
			s = AdvanceDay(&s, c)
		}
		s = mustDo(t, c, s, Action{Type: ActOpenShop})
		s = mustDo(t, c, s, Action{Type: ActFinishDay})
		if len(s.Visitors) != 1 || s.Visitors[0].Kind != VisitorNotice || s.Visitors[0].LineKey != tc.key || !s.Visitors[0].Evening {
			t.Fatalf("%d★：晚间通报 %+v", tc.star, s.Visitors)
		}
		wantReason(t, c, s, Action{Type: ActNextDay}, ErrVisitorsPending)
		s = mustDo(t, c, s, Action{Type: ActAnswer, VisitorID: s.Visitors[0].ID, Option: OptOK})
		s = mustDo(t, c, s, Action{Type: ActNextDay})
		near(t, "评论家结果", Derive(&s, c).TrafficMul, tc.mul)
	}
}

// 挖角：忠诚 < 40 的狗 3 天后打烊时递辞呈；期间加薪 ≥ 10% 则不递。
func TestPoachResignation(t *testing.T) {
	for _, raised := range []bool{false, true} {
		c := quietConfig(t, "EVT_POACH")
		d := wage(testDog(1, BreedTeddy, TraitChill, 1), 100)
		d.Loyalty = 30
		s := morningState(t, c, d, wage(testDog(2, BreedShiba, TraitChill, 1), 100))
		s.Day, s.Week = 8, 2
		r := Rng{State: 1}
		ev := mustEvent(t, c, "EVT_POACH")
		if !conditionHolds(&s, ev.Condition, c) {
			t.Fatal("忠诚 30 应满足条件")
		}
		triggerEvent(&s, &r, ev, c)
		if len(s.Pending) != 1 || s.Pending[0].Kind != PendPoach || s.Pending[0].DogID != 1 || s.Pending[0].Day != 11 {
			t.Fatalf("挂起项 %+v", s.Pending)
		}
		if raised {
			s.Dogs[0].ContractWage = 110
		}
		for s.Day < 11 {
			s = AdvanceDay(&s, c)
		}
		s = mustDo(t, c, s, Action{Type: ActOpenShop})
		s = mustDo(t, c, s, Action{Type: ActFinishDay})
		got := slices.ContainsFunc(s.Visitors, func(v Visitor) bool { return v.Kind == VisitorPoach && v.DogID == 1 && v.Evening })
		if got == raised {
			t.Errorf("加薪 %v：递辞呈 = %v", raised, got)
		}
	}
}

// 狗狗生日：访客就是那只狗；送礼物 −50、心情 +30、忠诚 +10；忘了心情 −10。
func TestBirthday(t *testing.T) {
	c := quietConfig(t, "EVT_BIRTHDAY")
	s, v := eventDay(t, c, "EVT_BIRTHDAY", testDog(1, BreedTeddy, TraitChill, 1))
	if v.DogID != 1 || v.Sprite != "dog:teddy" || v.Vars[VarName] != s.Dogs[0].Name {
		t.Fatalf("生日访客 %+v", v)
	}
	gift := mustDo(t, c, s, Action{Type: ActAnswer, VisitorID: v.ID, Option: "opt.send_gift"})
	if d := gift.Dogs[0]; d.Mood != 100 || d.Loyalty != 70 || s.Gold-gift.Gold != 50 {
		t.Errorf("送礼物：mood %d loyalty %d gold −%v", d.Mood, d.Loyalty, s.Gold-gift.Gold)
	}
	forgot := AdvanceDay(&s, c)
	if forgot.Dogs[0].Mood >= 70 {
		t.Errorf("忘了：心情应 −10（再加上上班消耗），实际 %d", forgot.Dogs[0].Mood)
	}
}

// 识狗手册：面试者被答复时点亮它露出的线索，不重复。
func TestSeenTells(t *testing.T) {
	c := loadTestConfig(t)
	s := morningState(t, c, testDog(1, BreedTeddy, TraitChill, 1))
	for i, tell := range []string{"tell_sly_1", "tell_sly_1", ""} {
		a := testDog(uint32(10+i), BreedCorgi, TraitSly, 1)
		a.Tell = tell
		addApplicantToday(&s, a)
		s = mustDo(t, c, s, Action{Type: ActRejectApplicant, ApplicantDogID: a.ID})
	}
	if !slices.Equal(s.SeenTells, []string{"tell_sly_1"}) {
		t.Errorf("SeenTells = %v", s.SeenTells)
	}
}

func TestValidateConfigErrors(t *testing.T) {
	c := loadTestConfig(t)
	if errs := ValidateConfig(c); len(errs) != 0 {
		t.Fatalf("正式配置：%v", errs)
	}
	bad := func(name, want string, mod func(c *Config)) {
		t.Helper()
		x := loadTestConfig(t)
		mod(x)
		errs := ValidateConfig(x)
		if !slices.ContainsFunc(errs, func(e string) bool { return strings.Contains(e, want) }) {
			t.Errorf("%s：应报 %q，实际 %v", name, want, errs)
		}
	}
	ev := func(x *Config, id string) *EventDef { e, _ := findEvent(x, id); return e }
	bad("未知效果", "unknown effect type zz", func(x *Config) { ev(x, "EVT_SNOW").Default[0].Type = "zz" })
	bad("未知条件键", "unknown condition key zzKey", func(x *Config) { ev(x, "EVT_SNOW").Condition = Condition{"zzKey": 1.0} })
	bad("条件值类型", "weekGte must be a number", func(x *Config) { ev(x, "EVT_SNOW").Condition = Condition{CondWeekGte: "2"} })
	bad("有选项没访客", "has options but no visitor", func(x *Config) { ev(x, "EVT_GROUP").Visitor = nil })
	bad("两个默认", "exactly 1 isDefault", func(x *Config) { ev(x, "EVT_GROUP").Options[0].IsDefault = true })
	bad("没有默认", "exactly 1 isDefault", func(x *Config) { ev(x, "EVT_GROUP").Options[1].IsDefault = false })
	bad("文本键", "zz.missing not in lines.json", func(x *Config) { ev(x, "EVT_SNOW").TitleKey = "zz.missing" })
	bad("scripted", "unknown scripted zz", func(x *Config) { ev(x, "EVT_SNOW").Scripted = "zz" })
	bad("重复 id", "duplicate id", func(x *Config) { x.Events = append(x.Events, x.Events[0]) })
	bad("check 不带 needDog", "needs needDog", func(x *Config) { ev(x, "EVT_BLOGGER").Options[0].NeedDog = false })
	bad("selected 无狗", "target selected", func(x *Config) {
		ev(x, "EVT_GROUP").Options[0].Effects[1].Target = DogSelected
	})
	bad("未知饮品", "unknown drink zz", func(x *Config) { ev(x, "EVT_EXAM").Default[0].Drink = "zz" })
	bad("新闻目标", "unknown target zz", func(x *Config) { x.News[0].Targets = []string{"zz"} })
}

// ---------------------------------------------------------------- S5b：4 条 scripted 事件链

// 办公室恋情：抽 2 只狗；同班速度 ×1.15；分手时两只心情 −40；一方离职自动解除。
func TestRomanceChain(t *testing.T) {
	c := quietConfig(t, EvtRomance)
	s := morningState(t, c,
		testDog(1, BreedTeddy, TraitChill, 1),
		testDog(2, BreedShiba, TraitChill, 1))
	s.Day, s.Week = 8, 2
	r := Rng{State: 1}
	if v, ok := triggerEvent(&s, &r, mustEvent(t, c, EvtRomance), c); ok || v.ID != 0 {
		t.Fatal("恋情只上晨报，不生成访客")
	}
	a, b := s.Scripted.RomanceA, s.Scripted.RomanceB
	if a == 0 || b == 0 || a == b || s.Flags[FlagRomanceActive] == 0 {
		t.Fatalf("没有选出两只狗：%+v", s.Scripted)
	}
	if len(s.Newspaper) != 1 || s.Newspaper[0].ID != EvtRomance {
		t.Errorf("晨报 = %+v", s.Newspaper)
	}
	if len(s.Pending) != 1 || s.Pending[0].Kind != PendRomance {
		t.Errorf("分手判定没有挂起：%+v", s.Pending)
	}
	latte := DrinkIndex(DrinkLatte)
	near(t, "同班速度 ×1.15", Derive(&s, c).Dogs[0].ServeTime[latte],
		findDrinkDef(t, c, DrinkLatte).BaseTime/1/c.Balance.RomanceSpeedMul)

	off := s.Clone()
	off.Dogs[1].OnShift = false
	near(t, "一只狗休息时没有加成", Derive(&off, c).Dogs[0].ServeTime[latte],
		findDrinkDef(t, c, DrinkLatte).BaseTime)

	left := s.Clone()
	removeDog(&left, a)
	if left.Scripted.RomanceA != 0 || left.Flags[FlagRomanceActive] != 0 {
		t.Error("一方离职应自动解除恋情")
	}

	c.Balance.RomanceBreakup = 1
	br := s.Clone()
	br.Day += c.Balance.RomanceDays
	romancePending(&br, &Rng{State: 1}, c)
	if br.Scripted.RomanceA != 0 || br.Flags[FlagRomanceActive] != 0 ||
		!containsNote(br.Today.Notes, NoteRomanceBreakup) {
		t.Errorf("分手后应清除关系并记一笔：%+v %v", br.Scripted, br.Today.Notes)
	}
	for _, d := range br.Dogs {
		if d.Mood != 70+c.Balance.RomanceBreakupMood {
			t.Errorf("狗 %d 分手后心情 %d", d.ID, d.Mood)
		}
	}
}

func findDrinkDef(t *testing.T, c *Config, d Drink) *DrinkDef {
	t.Helper()
	def, ok := findDrink(c, d)
	if !ok {
		t.Fatalf("没有饮品 %s", d)
	}
	return def
}

// 神秘柴犬：首次抽中后连续 doorShibaDays 天上晨报，最后一天上门；给它水招到"门神"。
func TestDoorShibaChain(t *testing.T) {
	c := quietConfig(t, EvtDoorShiba)
	s := morningState(t, c, testDog(1, BreedTeddy, TraitChill, 1))
	r := Rng{State: 1}
	if _, ok := triggerEvent(&s, &r, mustEvent(t, c, EvtDoorShiba), c); ok {
		t.Fatal("首次出现不应生成访客")
	}
	if s.Scripted.DoorShibaDay != 1 || s.Scripted.DoorShibaStartDay != s.Day ||
		s.Flags[FlagDoorShibaSeen] == 0 || len(s.Newspaper) != 1 {
		t.Fatalf("第一天：day %d start %d flags %v news %+v",
			s.Scripted.DoorShibaDay, s.Scripted.DoorShibaStartDay, s.Flags, s.Newspaper)
	}
	// 触发当天 buildNewspaper 已经上过一次晨报，同日不能再追加。
	before := len(s.Newspaper)
	doorShibaDaily(&s, c)
	if len(s.Newspaper) != before {
		t.Fatal("首次出现当天不应重复上晨报")
	}
	for day := int32(2); day <= c.Balance.DoorShibaDays; day++ {
		s.Day = day
		before := len(s.Newspaper)
		doorShibaDaily(&s, c)
		if len(s.Newspaper) != before+1 || s.Newspaper[len(s.Newspaper)-1].ID != EvtDoorShiba {
			t.Fatalf("第 %d 天没有上晨报：%+v", day, s.Newspaper)
		}
		if day < c.Balance.DoorShibaDays && len(s.Queue) != 0 {
			t.Fatalf("第 %d 天不应上门", day)
		}
	}
	if len(s.Queue) != 1 {
		t.Fatalf("第 7 天应上门：%+v", s.Queue)
	}
	v := s.Queue[0]
	if v.Kind != VisitorScripted || v.EventID != ChainDoorShiba || v.DefaultOption != OptNoThanks ||
		v.Sprite != "dog:shiba" {
		t.Fatalf("访客 %+v", v)
	}
	answer := func(option string) GameState {
		x := s.Clone()
		x.Queue = nil
		x.Visitors = []Visitor{v}
		return mustDo(t, c, x, Action{Type: ActAnswer, VisitorID: v.ID, Option: option})
	}

	def := answer(OptNoThanks)
	if len(def.Dogs) != 1 || len(def.Cards) != 0 {
		t.Error("默认答复不招人")
	}
	give := answer(OptGiveWater)
	if len(give.Dogs) != 2 {
		t.Fatalf("给它水应招到门神：%+v", give.Dogs)
	}
	d := give.Dogs[1]
	if d.Name != c.Lines[LineDoorShibaName] || d.Breed != BreedShiba || d.Trait != TraitWorkhorse ||
		d.Loyalty != c.Balance.DoorShibaLoyalty || len(d.Drinks) != len(unlockedDrinks(&give, c)) {
		t.Errorf("门神档案：%+v", d)
	}
	if give.Tension != ClampStat(s.Tension+c.Balance.TensionOppAccept, c) {
		t.Error("接受机会应增加紧张度")
	}
	if !slices.Contains(give.UsedNames, c.Lines[LineDoorShibaName]) {
		t.Error("门神的名字应记入 UsedNames")
	}

	// 编制满 → 收成名片；编制与名片都满 → 离开。
	full := morningState(t, c, testDog(1, BreedTeddy, TraitChill, 1), testDog(2, BreedShiba, TraitChill, 1),
		testDog(3, BreedCorgi, TraitChill, 1), testDog(4, BreedGolden, TraitChill, 1),
		testDog(5, BreedBichon, TraitChill, 1))
	full.Scripted, full.Visitors = s.Scripted, []Visitor{v}
	full = mustDo(t, c, full, Action{Type: ActAnswer, VisitorID: v.ID, Option: OptGiveWater})
	if len(full.Dogs) != 5 || len(full.Cards) != 1 ||
		!containsNote(full.Today.Notes, NoteRecruitToCard) {
		t.Errorf("编制满应转名片：dogs %d cards %d notes %v", len(full.Dogs), len(full.Cards), full.Today.Notes)
	}
	for id := uint32(20); len(full.Cards) < int(c.Balance.CardCap); id++ {
		full.Cards = append(full.Cards, Card{Dog: testDog(id, BreedCorgi, TraitChill, 1), Intent: 50})
	}
	full.Scripted.DoorShibaDay = c.Balance.DoorShibaDays
	full.Visitors = []Visitor{v}
	full = mustDo(t, c, full, Action{Type: ActAnswer, VisitorID: v.ID, Option: OptGiveWater})
	if len(full.Dogs) != 5 || len(full.Cards) != int(c.Balance.CardCap) ||
		!containsNote(full.Today.Notes, NoteRecruitLeft) {
		t.Error("编制和名片都满时门神应离开")
	}
}

// 越狱狗：替换面试者、工资 ×0.4、录用 / 名片 / 丢弃三种链条走向。
func jailbreakState(t *testing.T, c *Config) GameState {
	t.Helper()
	c.Balance.JailbreakChance = 1
	s := morningState(t, c, testDog(1, BreedTeddy, TraitChill, 1))
	s.Day, s.Week = 15, 3
	d := testDog(9, BreedGolden, TraitSly, 1)
	d.Tell = "tell_sly_1"
	s.Applicants = []Applicant{{Dog: d, Tell: d.Tell}}
	s.Visitors = []Visitor{applicantVisitorFor(&s, &s.Applicants[0])}
	jailbreakDaily(&s, &Rng{State: 1}, c)
	return s
}

func TestJailbreakReplacementAndHire(t *testing.T) {
	c := loadTestConfig(t)
	s := jailbreakState(t, c)
	jb := s.Applicants[0]
	if jb.Tell != "" || jb.Dog.Tell != "" || jb.Dog.Trait != TraitWorkhorse ||
		jb.Dog.Shown != Shown(TraitWorkhorse) || s.Visitors[0].Tell != "" {
		t.Errorf("没有换成越狱狗：%+v", jb)
	}
	if len(jb.Dog.Drinks) != len(unlockedDrinks(&s, c)) {
		t.Errorf("技能数 %d", len(jb.Dog.Drinks))
	}
	for _, drink := range jb.Dog.Drinks {
		if jb.Dog.Stars[DrinkIndex(drink)] != c.Balance.MaxStar {
			t.Errorf("%s 不是 3★", drink)
		}
	}
	if s.Flags[FlagJBSeen] == 0 || s.Scripted.JailbreakDogID != jb.Dog.ID {
		t.Errorf("链条标记：%+v %v", s.Scripted, s.Flags)
	}
	plain := s.Clone()
	plain.Scripted.JailbreakDogID = 0
	near(t, "期望工资 ×0.4", Derive(&s, c).Applicants[0].ExpectedWage,
		Derive(&plain, c).Applicants[0].ExpectedWage*c.Balance.JailbreakWageMul)

	// 直接录用：设 hired / week 并安排警犬
	hired := mustDo(t, c, s, Action{Type: ActHire, ApplicantDogID: jb.Dog.ID})
	if hired.Flags[FlagJBHired] == 0 || hired.Flags[FlagJBWeek] != hired.Week ||
		hired.Scripted.JailbreakPoliceDay <= hired.Day {
		t.Errorf("录用后链条：%+v %v", hired.Scripted, hired.Flags)
	}

	// 收名片：链条暂停；再邀请入职才恢复
	card := mustDo(t, c, s, Action{Type: ActKeepCard, ApplicantDogID: jb.Dog.ID})
	if card.Flags[FlagJBHired] != 0 || card.Flags[FlagJBWeek] != 0 ||
		card.Scripted.JailbreakPoliceDay != 0 || len(card.Cards) != 1 {
		t.Errorf("收名片时链条应暂停：%+v %v", card.Scripted, card.Flags)
	}
	card.Cards[0].Intent = c.Balance.StatMax
	invited := mustDo(t, c, card, Action{Type: ActInviteCard, CardDogID: jb.Dog.ID})
	if invited.Flags[FlagJBHired] == 0 || invited.Flags[FlagJBWeek] != invited.Week ||
		invited.Scripted.JailbreakPoliceDay <= invited.Day {
		t.Errorf("邀请入职后链条应恢复：%+v %v", invited.Scripted, invited.Flags)
	}

	// 丢弃 / 名片作废：链条结束，但保留 jailbreak_seen
	discard := mustDo(t, c, card, Action{Type: ActDiscardCard, CardDogID: jb.Dog.ID})
	if discard.Scripted.JailbreakDogID != 0 || discard.Flags[FlagJBSeen] == 0 {
		t.Errorf("丢弃名片后链条应结束：%+v", discard.Scripted)
	}
	expired := card.Clone()
	expired.Cards[0].Intent = 1
	expired.UnionRage = 0
	cardsScandal(&expired, c) // 意向度 −20 → 作废
	if expired.Scripted.JailbreakDogID != 0 {
		t.Errorf("名片作废后链条应结束：%+v", expired.Scripted)
	}

	// 周结算第 3 步的意向度衰减同样会让名片作废，链条也要结束。
	weekly := card.Clone()
	weekly.Cards[0].Intent = 1
	weekly.Day, weekly.Phase = 21, PhaseEvening
	weekly = mustDo(t, c, weekly, Action{Type: ActNextDay})
	if len(weekly.Cards) != 0 || weekly.Scripted.JailbreakDogID != 0 {
		t.Errorf("周结算名片作废后链条应结束：%+v %+v", weekly.Cards, weekly.Scripted)
	}
}

func jailbreakPoliceState(t *testing.T, c *Config) (GameState, Visitor) {
	t.Helper()
	s := morningState(t, c, testDog(1, BreedTeddy, TraitChill, 1), testDog(2, BreedShiba, TraitChill, 1))
	s.Scripted.JailbreakDogID = 1
	setFlagValue(&s, FlagJBHired, 1)
	s.Scripted.JailbreakPoliceDay = s.Day
	jailbreakPoliceDaily(&s)
	if len(s.Queue) != 1 {
		t.Fatalf("警犬没有上门：%+v", s.Queue)
	}
	v := s.Queue[0]
	if !slices.ContainsFunc(s.Newspaper, func(n NewsItem) bool { return n.ID == NewsJBPolice }) {
		t.Fatalf("晨报没有寻犬消息：%+v", s.Newspaper)
	}
	s.Queue, s.Visitors = nil, []Visitor{v}
	return s, v
}

func TestJailbreakPoliceOptions(t *testing.T) {
	c := loadTestConfig(t)
	reply := func(option string) GameState {
		s, v := jailbreakPoliceState(t, c)
		return mustDo(t, c, s, Action{Type: ActAnswer, VisitorID: v.ID, Option: option})
	}

	// 举报：+300 悬赏，越狱狗离开
	rep := reply(OptJBReport)
	near(t, "举报悬赏", rep.Today.EventGold, c.Balance.JailbreakBounty)
	if findDogPtr(&rep, 1) != nil || !containsNote(rep.Today.Notes, NoteJBBounty) {
		t.Error("举报后越狱狗应离开")
	}

	// 包庇（默认）：jailbreakCheckDays 天后按概率被查，罚 500、tension −25
	c.Balance.JailbreakCaughtChance = 1
	har := reply(OptJBHarbor)
	if len(har.Pending) != 1 || har.Pending[0].Kind != PendJBCaught {
		t.Fatalf("包庇应挂起被查判定：%+v", har.Pending)
	}
	gold, tension := har.Gold, har.Tension
	har.Day += c.Balance.JailbreakCheckDays
	jailbreakPending(&har, &Rng{State: 1}, c)
	near(t, "被查罚款", gold-har.Gold, c.Balance.JailbreakFine)
	if har.Tension != ClampStat(tension+c.Balance.TensionBadHit, c) ||
		findDogPtr(&har, 1) != nil || !containsNote(har.Today.Notes, NoteJBFined) {
		t.Errorf("被查结果：tension %d notes %v", har.Tension, har.Today.Notes)
	}

	// 劝它自首：离开期间不占编制，2 周后以忠诚 100 归来
	sur := reply(OptJBSurrender)
	if sur.Scripted.JailbreakReturn.ID != 1 || findDogPtr(&sur, 1) != nil ||
		len(sur.Pending) != 1 || sur.Pending[0].Kind != PendJBReturn {
		t.Fatalf("自首：%+v %+v", sur.Scripted, sur.Pending)
	}
	if len(sur.Dogs) != 1 {
		t.Error("离开期间不应占编制")
	}
	sur.Day += c.Balance.JailbreakAwayWeeks * c.Balance.DaysPerWeek
	jailbreakPending(&sur, &Rng{State: 1}, c)
	back := findDogPtr(&sur, 1)
	if back == nil || back.Loyalty != c.Balance.JailbreakReturnLoyalty ||
		!containsNote(sur.Today.Notes, NoteJBReturn) {
		t.Errorf("归来：%+v notes %v", back, sur.Today.Notes)
	}
}

// 工会：怒气满 50 上晨报传单、满 100 上门；已在队列里不重复；怒气回落可再发。
func TestUnionFlyerAndVisitor(t *testing.T) {
	c := quietConfig(t)
	s := morningState(t, c, testDog(1, BreedTeddy, TraitChill, 1))
	r := Rng{State: 1}
	flyers := func() int {
		n := 0
		for _, item := range s.Newspaper {
			if item.ID == NewsUnionFlyer {
				n++
			}
		}
		return n
	}
	s.UnionRage = c.Balance.UnionFlyerEvery
	if got := scriptedNewsVisitors(&s, &r, c); len(got) != 0 {
		t.Fatalf("怒气 50 不应上门：%+v", got)
	}
	if flyers() != 1 || s.Flags[FlagUnionFlyer] == 0 {
		t.Errorf("应上一次传单：%+v", s.Newspaper)
	}
	scriptedNewsVisitors(&s, &r, c)
	if flyers() != 1 {
		t.Error("传单不应重复")
	}

	s.UnionRage = c.Balance.UnionRageTrigger
	got := scriptedNewsVisitors(&s, &r, c)
	if len(got) != 1 || got[0].Kind != VisitorUnion {
		t.Fatalf("怒气 100 应上门工会代表：%+v", got)
	}
	s.Queue = append(s.Queue, got[0])
	if again := scriptedNewsVisitors(&s, &r, c); len(again) != 0 {
		t.Error("已有工会代表时不应重复生成")
	}

	s.Newspaper = nil
	s.UnionRage = 0
	scriptedNewsVisitors(&s, &r, c)
	if s.Flags[FlagUnionFlyer] != 0 {
		t.Error("怒气回落后应清除传单标记")
	}
	s.UnionRage = c.Balance.UnionFlyerEvery
	scriptedNewsVisitors(&s, &r, c)
	if flyers() != 1 {
		t.Error("怒气再次满 50 应再发传单")
	}
}

// 种子 1–20 跑满 56 天：不变式成立；绝大多数事件都出现过。
func TestFullGameEvents(t *testing.T) {
	c := loadTestConfig(t)
	seen := map[string]int{}
	for seed := uint32(1); seed <= 20; seed++ {
		s := CreateGame(seed, c)
		for s.Phase != PhaseEnded {
			s = AdvanceDay(&s, c)
			if v := invariantViolation(&s, c); v != "" {
				t.Fatalf("seed %d day %d：%s", seed, s.Day, v)
			}
			for _, it := range s.Newspaper {
				seen[it.ID]++
			}
		}
	}
	t.Logf("出现次数：%v", seen)
	for _, ev := range c.Events {
		if ev.ID == EvtNone || ev.ID == EvtPoach || ev.ID == "EVT_HEAT" || ev.ID == EvtRomance {
			continue // 挖角需要忠诚 < 40；高温需要第 6 周后；办公室恋情需要 2 只员工，
			// 而 AdvanceDay 全选默认、全程只有开局的 1 只狗（A102）。这三 / 四条由专项单元测试覆盖。
		}
		if seen[ev.ID] == 0 {
			t.Errorf("%s 在 20 局里一次也没出现", ev.ID)
		}
	}
}
