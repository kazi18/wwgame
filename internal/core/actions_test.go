package core

import (
	"bytes"
	"reflect"
	"slices"
	"testing"
)

// joinDog（3.8）：重置的字段与保留的字段。
func TestJoinDogFields(t *testing.T) {
	c := loadTestConfig(t)
	s := morningState(t, c, testDog(1, BreedTeddy, TraitChill, 1))
	s.Day, s.Week = 10, 2
	x := testDog(7, BreedDachsShort, TraitSly, 2, DrinkEspresso, DrinkLatte)
	x.Shown, x.Tell, x.Name = ShownShrewd, "tell_sly_1", "小黑"
	x.Mood, x.Loyalty, x.HiredWeek, x.StartsDay, x.ContractWage = 5, 99, 0, 0, 0
	x.Cups[0] = 33
	x.Week = WeekStat{Served: 4, Revenue: 99}
	x.ComplaintsLog = []int32{3}
	x.AttrMods = []Mod{{Source: "viral", Mul: 1.5, DaysLeft: 2}}
	x.OnLeave, x.Investigating, x.OnShift = true, true, false
	joinDog(&s, x, c)
	d := s.Dogs[1]
	if d.ID != x.ID || d.Name != x.Name || d.Breed != x.Breed || d.Trait != x.Trait || d.Shown != x.Shown ||
		d.Tell != x.Tell || !reflect.DeepEqual(d.Drinks, x.Drinks) || d.Stars != x.Stars {
		t.Errorf("joinDog 应保留身份字段：%+v", d)
	}
	if d.Mood != 70 || d.Loyalty != 80 || d.HiredWeek != 2 || d.StartsDay != 11 || d.Cups != [DrinkCount]int32{} ||
		d.Week != (WeekStat{}) || len(d.ComplaintsLog) != 0 || len(d.AttrMods) != 0 || d.OnLeave || d.Investigating || !d.OnShift {
		t.Errorf("joinDog 应重置入职字段：%+v", d)
	}
	near(t, "合同工资 = 期望工资", d.ContractWage, expectedWage(&s, &d, 0, c))
}

// 事件招人兜底（3.8）：有空编制 → 入职；员工满、名片未满 → 收名片；都满 → 离开。
func TestRecruitFromEvent(t *testing.T) {
	c := loadTestConfig(t)
	var five []Dog
	for id := uint32(1); id <= 5; id++ {
		five = append(five, testDog(id, BreedTeddy, TraitChill, 1))
	}
	x := testDog(9, BreedShiba, TraitWorkhorse, 1)

	s := morningState(t, c, five[:4]...)
	if !recruitFromEvent(&s, x, c) || len(s.Dogs) != 5 || len(s.Cards) != 0 {
		t.Error("有空编制时应入职")
	}
	s = morningState(t, c, five...)
	if recruitFromEvent(&s, x, c) || len(s.Dogs) != 5 || len(s.Cards) != 1 || s.Cards[0].Dog.ID != 9 ||
		s.Cards[0].Intent != 100 || !containsNote(s.Today.Notes, NoteRecruitToCard) {
		t.Errorf("员工已满时应收成名片：%+v", s.Cards)
	}
	for id := uint32(20); len(s.Cards) < 5; id++ {
		s.Cards = append(s.Cards, Card{Dog: testDog(id, BreedCorgi, TraitChill, 1), Intent: 50})
	}
	if recruitFromEvent(&s, testDog(30, BreedShiba, TraitChill, 1), c) || len(s.Dogs) != 5 || len(s.Cards) != 5 ||
		!containsNote(s.Today.Notes, NoteRecruitLeft) {
		t.Error("员工、名片都满时它应离开")
	}
}

func TestInvariantViolation(t *testing.T) {
	c := loadTestConfig(t)
	s := morningState(t, c)
	for id := uint32(1); id <= 5; id++ {
		s.Dogs = append(s.Dogs, testDog(id, BreedTeddy, TraitChill, 1))
		s.Cards = append(s.Cards, Card{Dog: testDog(10+id, BreedCorgi, TraitChill, 1)})
	}
	s.Applicants = []Applicant{{}}
	if v := invariantViolation(&s, c); v != "" {
		t.Errorf("5 / 5 / 1 应满足不变式：%s", v)
	}
	for _, f := range []func(x *GameState){
		func(x *GameState) { x.Dogs = append(x.Dogs, Dog{}) },
		func(x *GameState) { x.Cards = append(x.Cards, Card{}) },
		func(x *GameState) { x.Applicants = append(x.Applicants, Applicant{}) },
	} {
		x := s.Clone()
		f(&x)
		if invariantViolation(&x, c) == "" {
			t.Error("超过上限时应报告违反不变式")
		}
	}
}

// 测试辅助：第 1 天早晨的新局，员工替换为 dogs，清空面试者 / 名片 / 访客。
func morningState(t *testing.T, c *Config, dogs ...Dog) GameState {
	t.Helper()
	s := CreateGame(20261102, c)
	s.Dogs = dogs
	s.Applicants = []Applicant{}
	s.Cards = []Card{}
	s.Visitors = []Visitor{}
	for _, d := range dogs {
		if d.ID >= s.NextDogID {
			s.NextDogID = d.ID + 1
		}
	}
	return s
}

func mustDo(t *testing.T, c *Config, s GameState, a Action) GameState {
	t.Helper()
	out, r := Apply(&s, a, c)
	if !r.OK() {
		t.Fatalf("Apply(%s) 被拒绝：%s %v", a.Type, r.Key, r.Vars)
	}
	return out
}

func wantReason(t *testing.T, c *Config, s GameState, a Action, key string) {
	t.Helper()
	before := ToJSON(&s)
	if r := CanDo(&s, a, c); r.Key != key {
		t.Errorf("CanDo(%s) = %q, want %q", a.Type, r.Key, key)
	}
	out, r := Apply(&s, a, c)
	if r.Key != key {
		t.Errorf("Apply(%s) = %q, want %q", a.Type, r.Key, key)
	}
	if !bytes.Equal(ToJSON(&out), before) || !bytes.Equal(ToJSON(&s), before) {
		t.Errorf("Apply(%s) 被拒绝时状态变了", a.Type)
	}
}

func wage(d Dog, w float64) Dog { d.ContractWage = w; return d }

func addApplicantToday(s *GameState, d Dog) {
	s.Applicants = append(s.Applicants, Applicant{Dog: d, Tell: d.Tell})
	s.Visitors = append(s.Visitors, applicantVisitorFor(s, &s.Applicants[len(s.Applicants)-1]))
}

func TestWrongPhaseTable(t *testing.T) {
	c := loadTestConfig(t)
	all := []ActionType{ActAnswer, ActHire, ActKeepCard, ActRejectApplicant, ActSetShift, ActInvestigate,
		ActFire, ActInviteCard, ActDiscardCard, ActOpenShop, ActFinishDay, ActNextDay, "expandShop"}
	allowed := map[Phase][]ActionType{
		PhaseMorning: {ActAnswer, ActHire, ActKeepCard, ActRejectApplicant, ActSetShift, ActInvestigate, ActFire, ActInviteCard, ActDiscardCard, ActOpenShop},
		PhaseOpen:    {ActFinishDay, ActDiscardCard},
		// v2.5（A237）：打烊后弹窗可安排明天休息，evening 允许 setShift。
		PhaseEvening: {ActAnswer, ActDiscardCard, ActNextDay, ActSetShift},
		PhaseEnded:   {},
	}
	s := morningState(t, c, testDog(1, BreedTeddy, TraitChill, 1))
	for p, ok := range allowed {
		s.Phase = p
		for _, a := range all {
			isAllowed := false
			for _, x := range ok {
				isAllowed = isAllowed || x == a
			}
			r := CanDo(&s, Action{Type: a}, c)
			if (r.Key == ErrWrongPhase) == isAllowed {
				t.Errorf("phase %s action %s: %q", p, a, r.Key)
			}
		}
	}
	wantReason(t, c, s, Action{Type: "bogus"}, ErrWrongPhase)
}

func TestApplicantActions(t *testing.T) {
	c := loadTestConfig(t)
	dogs := []Dog{testDog(1, BreedTeddy, TraitChill, 1), testDog(2, BreedTianyuan, TraitChill, 1), testDog(3, BreedShiba, TraitChill, 1)}
	s := morningState(t, c, dogs...)
	app := testDog(10, BreedCorgi, TraitWorkhorse, 2)
	app.OnShift, app.HiredWeek, app.StartsDay = false, 0, 0
	addApplicantToday(&s, app)
	vid := s.Visitors[0].ID

	wantReason(t, c, s, Action{Type: ActHire, ApplicantDogID: 99}, ErrNotToday)
	wantReason(t, c, s, Action{Type: ActAnswer, VisitorID: vid, Option: OptHire}, ErrBadOption)
	wantReason(t, c, s, Action{Type: ActAnswer, VisitorID: 999, Option: OptHire}, ErrNoVisitor)
	wantReason(t, c, s, Action{Type: ActOpenShop}, ErrVisitorsPending)

	hired := mustDo(t, c, s, Action{Type: ActHire, ApplicantDogID: 10})
	d := findDogPtr(&hired, 10)
	if d == nil || d.StartsDay != 2 || d.HiredWeek != 1 || !d.OnShift || len(hired.Applicants) != 0 || len(hired.Visitors) != 0 {
		t.Fatalf("录用后状态不对：%+v", d)
	}
	near(t, "合同工资 = 期望工资", d.ContractWage, expectedWage(&hired, d, 0, c))
	if onShift(&hired, d) {
		t.Error("录用当天不应当班")
	}
	wantReason(t, c, hired, Action{Type: ActSetShift, DogID: 10, Flag: true}, ErrNotStarted)

	// 编制满（5 只，含刚录用、还没上岗的那只：它也占编制，3.8）
	full := hired
	full.Dogs = append(full.Dogs, testDog(4, BreedCorgi, TraitChill, 1))
	app2 := testDog(11, BreedGolden, TraitChill, 1)
	addApplicantToday(&full, app2)
	wantReason(t, c, full, Action{Type: ActHire, ApplicantDogID: 11}, ErrStaffFull)

	kept := mustDo(t, c, full, Action{Type: ActKeepCard, ApplicantDogID: 11})
	if len(kept.Cards) != 1 || kept.Cards[0].Intent != 100 || kept.Cards[0].Dog.ID != 11 {
		t.Fatalf("收名片后 cards = %+v", kept.Cards)
	}
	for id := uint32(13); id <= 16; id++ {
		kept.Cards = append(kept.Cards, Card{Dog: testDog(id, BreedCorgi, TraitChill, 1), Intent: 50})
	}
	app3 := testDog(12, BreedGolden, TraitChill, 1)
	addApplicantToday(&kept, app3)
	wantReason(t, c, kept, Action{Type: ActKeepCard, ApplicantDogID: 12}, ErrCardsFull)
	rej := mustDo(t, c, kept, Action{Type: ActRejectApplicant, ApplicantDogID: 12})
	if len(rej.Applicants) != 0 || len(rej.Visitors) != 0 {
		t.Error("请回后面试者应消失")
	}
}

func TestShiftFireInviteDiscard(t *testing.T) {
	c := loadTestConfig(t)
	s := morningState(t, c, wage(testDog(1, BreedTeddy, TraitChill, 1), 100), wage(testDog(2, BreedTianyuan, TraitChill, 1), 80))
	wantReason(t, c, s, Action{Type: ActSetShift, DogID: 9, Flag: true}, ErrNoDog)
	s.Dogs[1].OnLeave = true
	wantReason(t, c, s, Action{Type: ActSetShift, DogID: 2, Flag: true}, ErrOnLeave)
	off := mustDo(t, c, s, Action{Type: ActSetShift, DogID: 2, Flag: false})
	if off.Dogs[1].OnShift {
		t.Error("请假的狗可以设为休息")
	}

	// openShop：有能上班的狗却一只都没排 → no_staff；全都不能上班 → 允许空店（Q1）
	none := s
	none.Dogs = []Dog{s.Dogs[0], s.Dogs[1]}
	none.Dogs[0].OnShift = false
	wantReason(t, c, none, Action{Type: ActOpenShop}, ErrNoStaff)
	none.Dogs[0].OnLeave = true
	opened := mustDo(t, c, none, Action{Type: ActOpenShop})
	if opened.Today.Customers != 0 || opened.Phase != PhaseOpen {
		t.Errorf("没有狗能上班时应空店营业：customers %d", opened.Today.Customers)
	}

	// 裁员
	wantReason(t, c, s, Action{Type: ActFire, DogID: 9}, ErrNoDog)
	paid := mustDo(t, c, s, Action{Type: ActFire, DogID: 1, Flag: true})
	near(t, "赔偿", s.Gold-paid.Gold, 200)
	near(t, "赔偿记入 eventGold", paid.Today.EventGold, -200)
	if len(paid.Dogs) != 1 || paid.UnionRage != 0 {
		t.Error("赔偿裁员后状态不对")
	}
	wantReason(t, c, paid, Action{Type: ActFire, DogID: 2}, ErrLastDog)

	// 邀请名片（按 CardDogID 定位，3.8）
	wantReason(t, c, s, Action{Type: ActInviteCard, CardDogID: 20}, ErrNoCard)
	inv := s
	inv.Cards = []Card{{Dog: testDog(20, BreedCorgi, TraitChill, 1), Intent: 100}, {Dog: testDog(21, BreedCorgi, TraitChill, 1), Intent: 0}}
	wantReason(t, c, inv, Action{Type: ActInviteCard, CardDogID: 99}, ErrNoCard)
	ok := mustDo(t, c, inv, Action{Type: ActInviteCard, CardDogID: 20})
	if findDogPtr(&ok, 20) == nil || len(ok.Cards) != 1 || ok.Cards[0].Dog.ID != 21 || ok.RngState == inv.RngState {
		t.Error("意向度 100 的名片必定入职，并消耗 1 个随机数")
	}
	fail := mustDo(t, c, inv, Action{Type: ActInviteCard, CardDogID: 21})
	if findDogPtr(&fail, 21) != nil || len(fail.Cards) != 1 || !containsNote(fail.Today.Notes, NoteCardDeclined) {
		t.Error("意向度 0 的名片必定被拒、作废")
	}
	for id := uint32(3); id <= 5; id++ {
		inv.Dogs = append(inv.Dogs, testDog(id, BreedCorgi, TraitChill, 1))
	}
	wantReason(t, c, inv, Action{Type: ActInviteCard, CardDogID: 20}, ErrStaffFull)

	// 丢弃名片：morning / open / evening 都可以；无其他影响
	for _, p := range []Phase{PhaseMorning, PhaseOpen, PhaseEvening} {
		x := inv
		x.Phase = p
		d := mustDo(t, c, x, Action{Type: ActDiscardCard, CardDogID: 20})
		if len(d.Cards) != 1 || d.Cards[0].Dog.ID != 21 || d.Gold != x.Gold || d.RngState != x.RngState || len(d.Today.Notes) != len(x.Today.Notes) {
			t.Errorf("phase %s 丢弃名片后：%+v", p, d.Cards)
		}
		wantReason(t, c, d, Action{Type: ActDiscardCard, CardDogID: 20}, ErrNoCard)
	}
	x := inv
	x.Phase = PhaseEnded
	wantReason(t, c, x, Action{Type: ActDiscardCard, CardDogID: 20}, ErrWrongPhase)
}

func dogKnowsList(ds []Drink, d Drink) bool {
	for _, x := range ds {
		if x == d {
			return true
		}
	}
	return false
}

func TestVisitorQueueCap(t *testing.T) {
	c := loadTestConfig(t)
	s := morningState(t, c, testDog(1, BreedTeddy, TraitChill, 1), testDog(2, BreedShiba, TraitChill, 1))
	raise := func(x *GameState, id uint32) Visitor {
		return newVisitor(x, VisitorRaise, "", LineRaise, findDogPtr(x, id), []string{OptRaiseAccept, OptRaiseRefuse})
	}
	always := *c
	always.Balance.ApplicantChance = 1

	// 队列 2 位 + 面试判定命中 → 第 3 位是面试者（3.10 的顺序）
	s.Day = 2
	s.Queue = []Visitor{raise(&s, 1), raise(&s, 2)}
	r := Rng{State: 9}
	buildMorningVisitors(&s, &r, nil, &always)
	if len(s.Visitors) != 3 || s.Visitors[0].Kind != VisitorRaise || s.Visitors[1].Kind != VisitorRaise ||
		s.Visitors[2].Kind != VisitorApplicant || len(s.Applicants) != 1 || s.Visitors[2].DogID != s.Applicants[0].Dog.ID {
		t.Fatalf("访客顺序不对：%+v", s.Visitors)
	}
	app := s.Applicants[0]
	if app.Dog.Tell != app.Tell || s.Visitors[2].Tell != app.Tell || len(app.Dog.Drinks) < 2 {
		t.Errorf("面试者 tell / 技能不对：%+v", app)
	}

	// 前两类已占满 3 位 → 不调用 rng，没有面试者；第 4 位顺延回 Queue
	q := morningState(t, c, testDog(1, BreedTeddy, TraitChill, 1), testDog(2, BreedShiba, TraitChill, 1))
	q.Day = 3
	q.Queue = []Visitor{raise(&q, 1), raise(&q, 2), raise(&q, 1), raise(&q, 2)}
	r = Rng{State: 9}
	buildMorningVisitors(&q, &r, nil, &always)
	if r.State != 9 || len(q.Applicants) != 0 || len(q.Visitors) != 3 || len(q.Queue) != 1 {
		t.Fatalf("队列已满：rng %d applicants %d visitors %d queue %d", r.State, len(q.Applicants), len(q.Visitors), len(q.Queue))
	}

	// 第 1 天不判定；队列未满时判定只消耗 1 个随机数（未命中）
	never := *c
	never.Balance.ApplicantChance = 0
	d1 := morningState(t, c, testDog(1, BreedTeddy, TraitChill, 1))
	r = Rng{State: 9}
	buildMorningVisitors(&d1, &r, nil, &always)
	if r.State != 9 || len(d1.Applicants) != 0 {
		t.Error("第 1 天不应做面试判定")
	}
	d1.Day = 2
	buildMorningVisitors(&d1, &r, nil, &never)
	probe := Rng{State: 9}
	probe.NextU32()
	if r.State != probe.State || len(d1.Applicants) != 0 {
		t.Error("未命中时应只消耗 1 个随机数")
	}

	// 面试者不顺延：昨天的面试者第二天早晨一律消失
	y := morningState(t, c, testDog(1, BreedTeddy, TraitChill, 1))
	addApplicantToday(&y, testDog(50, BreedCorgi, TraitChill, 1))
	y.Phase = PhaseEvening
	y.Visitors = []Visitor{}
	next := mustDo(t, &never, y, Action{Type: ActNextDay})
	if len(next.Applicants) != 0 {
		t.Errorf("昨天的面试者不应留到第二天：%+v", next.Applicants)
	}

	// 狗离职后，排队中它的访客作废
	g := morningState(t, c, testDog(1, BreedTeddy, TraitChill, 1), testDog(2, BreedShiba, TraitChill, 1))
	g.Queue = []Visitor{newVisitor(&g, VisitorRaise, "", LineRaise, findDogPtr(&g, 2), []string{OptRaiseAccept, OptRaiseRefuse})}
	g.Dogs = g.Dogs[:1]
	if n := AdvanceDay(&g, c); slices.ContainsFunc(n.Visitors, func(v Visitor) bool { return v.Kind == VisitorRaise }) {
		t.Errorf("离职狗的访客不应上门：%+v", n.Visitors)
	}
}

func containsNote(notes []string, key string) bool {
	for _, n := range notes {
		if n == key {
			return true
		}
	}
	return false
}

func TestNonEventVisitorAnswers(t *testing.T) {
	c := loadTestConfig(t)
	base := morningState(t, c, wage(testDog(1, BreedTeddy, TraitChill, 1), 50), wage(testDog(2, BreedShiba, TraitChill, 1), 100))
	answer := func(kind, opt string, dogID uint32, opts ...string) GameState {
		s := base
		s.Visitors = []Visitor{newVisitor(&s, kind, "", LineRaise, findDogPtr(&s, dogID), opts)}
		return mustDo(t, c, s, Action{Type: ActAnswer, VisitorID: s.Visitors[0].ID, Option: opt})
	}
	acc := answer(VisitorRaise, OptRaiseAccept, 1, OptRaiseAccept, OptRaiseRefuse)
	near(t, "同意加薪", findDogPtr(&acc, 1).ContractWage, expectedWage(&acc, findDogPtr(&acc, 1), 0, c))
	ref := answer(VisitorRaise, OptRaiseRefuse, 1, OptRaiseAccept, OptRaiseRefuse)
	if findDogPtr(&ref, 1).Loyalty != 45 {
		t.Errorf("拒绝加薪忠诚 = %d, want 45", findDogPtr(&ref, 1).Loyalty)
	}
	ret := answer(VisitorPoach, OptPoachRetain, 2, OptPoachRetain, OptPoachFarewell)
	near(t, "挽留加薪 10%", findDogPtr(&ret, 2).ContractWage, 110)
	if findDogPtr(&ret, 2).Loyalty != 80 {
		t.Error("挽留忠诚 +20")
	}
	bye := answer(VisitorPoach, OptPoachFarewell, 2, OptPoachRetain, OptPoachFarewell)
	if findDogPtr(&bye, 2) != nil || !containsNote(bye.Today.Notes, NoteDogLeft) {
		t.Error("祝你顺利 → 离职")
	}
	keep := answer(VisitorTopSeller, OptTopKeep, 2, OptTopKeep, OptTopRelease)
	near(t, "销冠 +20%", findDogPtr(&keep, 2).ContractWage, 120)
	rel := answer(VisitorTopSeller, OptTopRelease, 2, OptTopKeep, OptTopRelease)
	if findDogPtr(&rel, 2) != nil {
		t.Error("放走销冠 → 离职")
	}
}
