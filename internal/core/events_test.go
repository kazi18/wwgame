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
		if ev.ID == EvtNone || ev.ID == EvtPoach || ev.ID == "EVT_HEAT" {
			continue // 挖角需要忠诚 < 40；高温需要第 6 周后，默认玩法下可能不出现
		}
		if seen[ev.ID] == 0 {
			t.Errorf("%s 在 20 局里一次也没出现", ev.ID)
		}
	}
}
