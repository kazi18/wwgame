package acceptance

import (
	"reflect"
	"testing"

	"wwgame/internal/core"
)

// #21–#25（v2.2 新增）：编制与名片夹固定 5、名片 = 完整档案、joinDog、discardCard（spec 3.8、4.2）。

// #21 CreateGame(seed=任意) → len(Dogs) = 1；len(Cards) = 0；len(Applicants) = 0；
// GameState 里没有 ShopLevel 字段；staffCap = cardCap = 5
func TestA21_CreateGameStaffAndCards(t *testing.T) {
	cfg := loadCfg(t)
	for _, seed := range []uint32{0, 1, 7, testSeed, 4294967295} {
		s := newGame(t, cfg, seed)
		if len(s.Dogs) != 1 || len(s.Cards) != 0 || len(s.Applicants) != 0 {
			t.Errorf("seed %d：dogs %d cards %d applicants %d, want 1 0 0", seed, len(s.Dogs), len(s.Cards), len(s.Applicants))
		}
	}
	if _, ok := reflect.TypeOf(core.GameState{}).FieldByName("ShopLevel"); ok {
		t.Error("GameState 不应再有 ShopLevel 字段")
	}
	if cfg.Balance.StaffCap != 5 || cfg.Balance.CardCap != 5 {
		t.Errorf("staffCap = %d, cardCap = %d, want 5 5", cfg.Balance.StaffCap, cfg.Balance.CardCap)
	}
}

// #22 员工 5 只、名片 2 张，当天有面试者 X（阴险，表面 shrewd）→ CanDo(hire) = err.staff_full；keepCard 成功；
// 新名片的 Dog 与 X 逐字段相等（含 ID、Trait、Shown、Stars、Tell）；len(Cards) = 3
func TestA22_KeepCardFullRecord(t *testing.T) {
	cfg := loadCfg(t)
	x := makeApplicant(20, core.BreedDachsShort, core.TraitSly, 1, "tell_sly_3")
	x.Stars[core.DrinkIndex(core.DrinkLatte)] = 3
	if x.Shown != core.ShownShrewd {
		t.Fatalf("搭场景：X 的表面性格应为 shrewd，实际 %s", x.Shown)
	}
	cards := []core.Card{makeCard(10, core.BreedCorgi, core.TraitChill, 80), makeCard(11, core.BreedBichon, core.TraitWorkhorse, 60)}
	s := makeState(t, cfg, staffDogs(5), cards, &x)

	if r := core.CanDo(&s, core.Action{Type: core.ActHire, ApplicantDogID: x.ID}, cfg); r.Key != core.ErrStaffFull {
		t.Errorf("CanDo(hire) = %q, want %q", r.Key, core.ErrStaffFull)
	}
	s = mustApply(t, cfg, s, core.Action{Type: core.ActKeepCard, ApplicantDogID: x.ID})
	if len(s.Cards) != 3 {
		t.Fatalf("len(Cards) = %d, want 3", len(s.Cards))
	}
	got := s.Cards[2]
	if !reflect.DeepEqual(got.Dog, x) {
		t.Errorf("新名片的 Dog 与面试者不逐字段相等：\n got  %+v\n want %+v", got.Dog, x)
	}
	if got.Intent != 100 || got.KeptDay != s.Day {
		t.Errorf("新名片 intent %d keptDay %d, want 100 %d", got.Intent, got.KeptDay, s.Day)
	}
	if len(s.Applicants) != 0 || len(s.Visitors) != 0 {
		t.Error("收名片后面试者访客应被答复掉")
	}
}

// #23 员工 5 只、名片 5 张，当天有面试者 → hire = err.staff_full；keepCard = err.cards_full，两者状态均不变；
// rejectApplicant 成功；之后 openShop 成功
func TestA23_StaffAndCardsFull(t *testing.T) {
	cfg := loadCfg(t)
	var cards []core.Card
	for i := uint32(0); i < 5; i++ {
		cards = append(cards, makeCard(10+i, core.BreedCorgi, core.TraitChill, 90))
	}
	x := makeApplicant(20, core.BreedGolden, core.TraitEqHigh, 1, "")
	s := makeState(t, cfg, staffDogs(5), cards, &x)
	before := mustJSON(t, s)

	for _, c := range []struct {
		a    core.Action
		want string
	}{
		{core.Action{Type: core.ActHire, ApplicantDogID: x.ID}, core.ErrStaffFull},
		{core.Action{Type: core.ActKeepCard, ApplicantDogID: x.ID}, core.ErrCardsFull},
	} {
		next, r := core.Apply(&s, c.a, cfg)
		if r.Key != c.want {
			t.Errorf("%s = %q, want %q", c.a.Type, r.Key, c.want)
		}
		sameJSON(t, string(c.a.Type)+" 被拒绝后的状态", mustJSON(t, next), before)
		sameJSON(t, "入参不得被修改", mustJSON(t, s), before)
	}
	s = mustApply(t, cfg, s, core.Action{Type: core.ActRejectApplicant, ApplicantDogID: x.ID})
	s = mustApply(t, cfg, s, core.Action{Type: core.ActOpenShop})
	if s.Phase != core.PhaseOpen {
		t.Fatalf("openShop 后应为 open，实际 %q", s.Phase)
	}
}

// #24 员工 4 只，名片里有 X（intent 100）；inviteCard{CardDogID: X.ID} → 成功；次日 Dogs 里有 ID = X.ID 的狗，
// 其 Name、Breed、Trait、Shown、Drinks、Stars、Tell 与名片一致；HiredWeek = 当周、StartsDay = 次日；
// len(Cards) −1；员工满 5 时同一操作返回 err.staff_full
func TestA24_InviteCardSameDog(t *testing.T) {
	cfg := loadCfg(t)
	x := makeApplicant(30, core.BreedDachsShort, core.TraitSly, 2, "tell_sly_2")
	other := makeCard(31, core.BreedCorgi, core.TraitChill, 50)
	cards := []core.Card{other, {Dog: x, Intent: 100, KeptDay: 1}}

	full := makeState(t, cfg, staffDogs(5), cards, nil)
	if _, r := core.Apply(&full, core.Action{Type: core.ActInviteCard, CardDogID: x.ID}, cfg); r.Key != core.ErrStaffFull {
		t.Errorf("员工满 5 时 inviteCard = %q, want %q", r.Key, core.ErrStaffFull)
	}

	s := makeState(t, cfg, staffDogs(4), cards, nil)
	week, day := s.Week, s.Day
	s = mustApply(t, cfg, s, core.Action{Type: core.ActInviteCard, CardDogID: x.ID})
	if len(s.Cards) != 1 || s.Cards[0].Dog.ID != other.Dog.ID {
		t.Fatalf("邀请后名片应只剩 %d，实际 %+v", other.Dog.ID, s.Cards)
	}
	s = playToEvening(t, cfg, s)
	s = finishEvening(t, cfg, s)
	if s.Day != day+1 {
		t.Fatalf("应进入次日，实际 day %d", s.Day)
	}
	d := findDog(t, s, x.ID)
	if d.Name != x.Name || d.Breed != x.Breed || d.Trait != x.Trait || d.Shown != x.Shown || d.Tell != x.Tell ||
		!reflect.DeepEqual(d.Drinks, x.Drinks) || d.Stars != x.Stars {
		t.Errorf("入职的狗与名片不一致：\n got  %+v\n want %+v", d, x)
	}
	if d.HiredWeek != week || d.StartsDay != day+1 {
		t.Errorf("hiredWeek %d startsDay %d, want %d %d", d.HiredWeek, d.StartsDay, week, day+1)
	}
	if len(s.Dogs) != 5 {
		t.Errorf("len(Dogs) = %d, want 5", len(s.Dogs))
	}
}

// #25 名片 3 张 A、B、C：在 evening 丢弃 B；再对 B 发 discardCard 和 inviteCard；ended 阶段发 discardCard；
// 另跑种子 1–20 共 56 天（AdvanceDay）→ 丢弃后剩 A、C 且顺序不变，金币 / 意向度 / 工会怒气不变；
// 再操作 B 返回 err.no_card；ended 返回 err.wrong_phase；全程每天都满足 len(Dogs) ≤ 5、len(Cards) ≤ 5，
// B 的名字之后没有再出现在任何面试者身上
func TestA25_DiscardCardAndInvariants(t *testing.T) {
	cfg := loadCfg(t)
	a := makeCard(40, core.BreedCorgi, core.TraitChill, 70)
	b := makeCard(41, core.BreedShiba, core.TraitFragile, 60)
	c := makeCard(42, core.BreedTeddy, core.TraitWorkhorse, 50)
	b.Dog.Name = cfg.Names[0] // 用名字池里的名字，检验丢弃后不会被新面试者重用
	s := makeState(t, cfg, staffDogs(2), []core.Card{a, b, c}, nil)
	s.UnionRage = 30

	s = playToEvening(t, cfg, s)
	gold, rage := s.Gold, s.UnionRage
	s = mustApply(t, cfg, s, core.Action{Type: core.ActDiscardCard, CardDogID: b.Dog.ID})
	if len(s.Cards) != 2 || s.Cards[0].Dog.ID != a.Dog.ID || s.Cards[1].Dog.ID != c.Dog.ID {
		t.Fatalf("丢弃 B 后应剩 A、C（顺序不变），实际 %+v", s.Cards)
	}
	if s.Gold != gold || s.UnionRage != rage || s.Cards[0].Intent != a.Intent || s.Cards[1].Intent != c.Intent {
		t.Errorf("丢弃名片不应影响金币 / 意向度 / 工会怒气：gold %v→%v rage %d→%d intents %d %d",
			gold, s.Gold, rage, s.UnionRage, s.Cards[0].Intent, s.Cards[1].Intent)
	}
	if _, r := core.Apply(&s, core.Action{Type: core.ActDiscardCard, CardDogID: b.Dog.ID}, cfg); r.Key != core.ErrNoCard {
		t.Errorf("再丢弃 B = %q, want %q", r.Key, core.ErrNoCard)
	}
	s = finishEvening(t, cfg, s)
	if _, r := core.Apply(&s, core.Action{Type: core.ActInviteCard, CardDogID: b.Dog.ID}, cfg); r.Key != core.ErrNoCard {
		t.Errorf("邀请已丢弃的 B = %q, want %q", r.Key, core.ErrNoCard)
	}

	for s.Phase != core.PhaseEnded {
		for _, ap := range s.Applicants {
			if ap.Dog.Name == b.Dog.Name {
				t.Fatalf("第 %d 天：丢弃的名片 B 的名字 %q 又出现在面试者身上", s.Day, b.Dog.Name)
			}
		}
		s = core.AdvanceDay(&s, cfg)
	}
	if _, r := core.Apply(&s, core.Action{Type: core.ActDiscardCard, CardDogID: a.Dog.ID}, cfg); r.Key != core.ErrWrongPhase {
		t.Errorf("ended 阶段 discardCard = %q, want %q", r.Key, core.ErrWrongPhase)
	}

	for seed := uint32(1); seed <= 20; seed++ {
		g := newGame(t, cfg, seed)
		for day := 0; day < maxDays && g.Phase != core.PhaseEnded; day++ {
			if len(g.Dogs) > int(cfg.Balance.StaffCap) || len(g.Cards) > int(cfg.Balance.CardCap) {
				t.Fatalf("seed %d 第 %d 天：dogs %d cards %d 超过上限", seed, g.Day, len(g.Dogs), len(g.Cards))
			}
			g = core.AdvanceDay(&g, cfg)
		}
		requireEnded(t, g)
		if len(g.Dogs) > int(cfg.Balance.StaffCap) || len(g.Cards) > int(cfg.Balance.CardCap) {
			t.Fatalf("seed %d 结束时 dogs %d cards %d 超过上限", seed, len(g.Dogs), len(g.Cards))
		}
	}
}
