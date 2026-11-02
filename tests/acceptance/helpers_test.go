// Package acceptance 是 spec 6.1 的内核验收用例（S0 写好后锁定，不得修改期望值）。
//
// 测试只通过内核公开 API 和配置 JSON 搭场景，不含任何规则计算。
package acceptance

import (
	"bytes"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"wwgame/config"
	"wwgame/internal/core"
)

const testSeed uint32 = 20261030

// 一局最多 56 天（8 周 × 7 天）。
const maxDays = 56

var startDrinks = []core.Drink{core.DrinkEspresso, core.DrinkAmericano, core.DrinkLatte}

// approx：相对误差 ≤ 0.5%（spec 6.1）。
func approx(t *testing.T, got, want float64) {
	t.Helper()
	if math.IsNaN(got) || math.IsInf(got, 0) {
		t.Errorf("got %v, want %v", got, want)
		return
	}
	if want == 0 {
		if got != 0 {
			t.Errorf("got %.4f, want 0", got)
		}
		return
	}
	if rel := math.Abs(got-want) / math.Abs(want); rel > 0.005 {
		t.Errorf("got %.4f, want %v（相对误差 %.3f%% > 0.5%%）", got, want, rel*100)
	}
}

// ---------------------------------------------------------------- 配置

func loadFiles(t *testing.T) map[string][]byte {
	t.Helper()
	files, err := config.Files()
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func loadCfgFrom(t *testing.T, files map[string][]byte) *core.Config {
	t.Helper()
	c, err := core.LoadConfig(files)
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	return &c
}

func loadCfg(t *testing.T) *core.Config {
	t.Helper()
	return loadCfgFrom(t, loadFiles(t))
}

// patchObject 修改某个 JSON 对象文件（如 balance.json）的顶层键。
func patchObject(t *testing.T, files map[string][]byte, name string, f func(m map[string]any)) {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(files[name], &m); err != nil {
		t.Fatal(err)
	}
	f(m)
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	files[name] = b
}

// patchArray 修改某个 JSON 数组文件（如 drinks.json）的每一项。
func patchArray(t *testing.T, files map[string][]byte, name string, f func(item map[string]any)) {
	t.Helper()
	var a []map[string]any
	if err := json.Unmarshal(files[name], &a); err != nil {
		t.Fatal(err)
	}
	for _, item := range a {
		f(item)
	}
	b, err := json.Marshal(a)
	if err != nil {
		t.Fatal(err)
	}
	files[name] = b
}

// ---------------------------------------------------------------- 搭场景

func shownOf(tr core.Trait) core.Shown {
	switch tr {
	case core.TraitFragile:
		return core.ShownRefined
	case core.TraitSly:
		return core.ShownShrewd
	}
	return core.Shown(tr)
}

// makeDog 造一只已入职、当班的狗：会做 drinks（缺省为浓缩、美式、拿铁），全部 star 星；
// 心情 / 忠诚 70 / 60（6.2），hiredWeek = 1，第 1 天起可上班。不套用品种特点。
func makeDog(id uint32, breed core.Breed, trait core.Trait, star int32, drinks ...core.Drink) core.Dog {
	if len(drinks) == 0 {
		drinks = startDrinks
	}
	d := core.Dog{
		ID:        id,
		Name:      "T" + strconv.Itoa(int(id)),
		Breed:     breed,
		Trait:     trait,
		Shown:     shownOf(trait),
		Mood:      70,
		Loyalty:   60,
		HiredWeek: 1,
		OnShift:   true,
		StartsDay: 1,
	}
	for _, x := range core.AllDrinks {
		for _, y := range drinks {
			if x == y {
				d.Drinks = append(d.Drinks, x)
				d.Stars[core.DrinkIndex(x)] = star
			}
		}
	}
	return d
}

// newGame = CreateGame，并确认已进入第 1 天早晨。
func newGame(t *testing.T, cfg *core.Config, seed uint32) core.GameState {
	t.Helper()
	s := core.CreateGame(seed, cfg)
	if s.Phase != core.PhaseMorning || s.Day != 1 || s.Week != 1 {
		t.Fatalf("CreateGame 后应为第 1 周第 1 天 morning，实际 phase=%q day=%d week=%d", s.Phase, s.Day, s.Week)
	}
	return s
}

// baseState：第 1 天早晨的新局，员工替换为 dogs，清空面试者、名片、访客、效果、晨报。
func baseState(t *testing.T, cfg *core.Config, dogs ...core.Dog) core.GameState {
	t.Helper()
	s := newGame(t, cfg, testSeed)
	s.Dogs = dogs
	s.Applicants = nil
	s.Cards = nil
	s.Visitors = nil
	s.Effects = nil
	s.Newspaper = nil
	for _, d := range dogs {
		if d.ID >= s.NextDogID {
			s.NextDogID = d.ID + 1
		}
	}
	if s.BreedM == nil {
		s.BreedM = map[core.Breed]core.BreedNews{}
	}
	return s
}

func setM(s *core.GameState, b core.Breed, m float64) {
	if s.BreedM == nil {
		s.BreedM = map[core.Breed]core.BreedNews{}
	}
	s.BreedM[b] = core.BreedNews{M: m, HoldDaysLeft: 0}
}

// makeApplicant 造一位面试者狗（未入职：不上班、hiredWeek = 0、startsDay = 0），带线索 tell。
func makeApplicant(id uint32, breed core.Breed, trait core.Trait, star int32, tell string) core.Dog {
	d := makeDog(id, breed, trait, star)
	d.Name = "A" + strconv.Itoa(int(id))
	d.OnShift = false
	d.HiredWeek = 0
	d.StartsDay = 0
	d.Tell = tell
	return d
}

// makeState（#22–#25）：第 1 天早晨的局面，员工 = dogs、名片 = cards（意向度见各张）；
// applicant 非空时作为当天的面试者，并放入一位面试者访客。只拼装 GameState，不调用规则。
// 所有狗名写入 UsedNames（同局不重名，3.8）。
func makeState(t *testing.T, cfg *core.Config, dogs []core.Dog, cards []core.Card, applicant *core.Dog) core.GameState {
	t.Helper()
	s := baseState(t, cfg, dogs...)
	s.Cards = cards
	s.Applicants = []core.Applicant{}
	s.Visitors = []core.Visitor{}
	s.UsedNames = []string{}
	all := append([]core.Dog{}, dogs...)
	for _, c := range cards {
		all = append(all, c.Dog)
	}
	if applicant != nil {
		all = append(all, *applicant)
		s.Applicants = []core.Applicant{{Dog: *applicant, Tell: applicant.Tell}}
		s.Visitors = []core.Visitor{{
			ID: s.NextVisitorID, Kind: core.VisitorApplicant, Mandatory: true,
			Sprite: "dog:" + string(applicant.Breed), DogID: applicant.ID,
			Options:       []string{core.OptHire, core.OptKeepCard, core.OptReject},
			DefaultOption: core.OptReject, ExpiresDay: s.Day, Tell: applicant.Tell,
		}}
		s.NextVisitorID++
	}
	for _, d := range all {
		s.UsedNames = append(s.UsedNames, d.Name)
		if d.ID >= s.NextDogID {
			s.NextDogID = d.ID + 1
		}
	}
	return s
}

// staffDogs 造 n 只当班员工，id 从 1 开始。
func staffDogs(n int) []core.Dog {
	breeds := []core.Breed{core.BreedTeddy, core.BreedTianyuan, core.BreedShiba, core.BreedCorgi, core.BreedGolden}
	out := make([]core.Dog, 0, n)
	for i := 0; i < n; i++ {
		d := makeDog(uint32(i+1), breeds[i%len(breeds)], core.TraitChill, 1)
		d.ContractWage = 100
		out = append(out, d)
	}
	return out
}

// makeCard 造一张名片，狗 id = id。
func makeCard(id uint32, breed core.Breed, trait core.Trait, intent int32) core.Card {
	return core.Card{Dog: makeApplicant(id, breed, trait, 1, ""), Intent: intent, KeptDay: 1}
}

func findDerived(t *testing.T, d core.Derived, id uint32) core.DogDerived {
	t.Helper()
	for _, x := range d.Dogs {
		if x.DogID == id {
			return x
		}
	}
	t.Fatalf("Derive 结果里没有狗 %d", id)
	return core.DogDerived{}
}

func findDog(t *testing.T, s core.GameState, id uint32) core.Dog {
	t.Helper()
	for _, d := range s.Dogs {
		if d.ID == id {
			return d
		}
	}
	t.Fatalf("状态里没有狗 %d", id)
	return core.Dog{}
}

// ---------------------------------------------------------------- 操作

func mustApply(t *testing.T, cfg *core.Config, s core.GameState, a core.Action) core.GameState {
	t.Helper()
	next, r := core.Apply(&s, a, cfg)
	if !r.OK() {
		t.Fatalf("Apply(%s) 被拒绝：%s %v", a.Type, r.Key, r.Vars)
	}
	return next
}

// answerAll 按默认答复所有 evening == wantEvening 的访客：面试者用 rejectApplicant，其余 answer DefaultOption。
func answerAll(t *testing.T, cfg *core.Config, s core.GameState, wantEvening bool) core.GameState {
	t.Helper()
	for guard := 0; ; guard++ {
		idx := -1
		for i, v := range s.Visitors {
			if v.Evening == wantEvening {
				idx = i
				break
			}
		}
		if idx < 0 {
			return s
		}
		if guard > 50 {
			t.Fatal("访客答复不完")
		}
		v := s.Visitors[idx]
		if v.Kind == core.VisitorApplicant {
			s = mustApply(t, cfg, s, core.Action{Type: core.ActRejectApplicant, ApplicantDogID: v.DogID})
		} else {
			s = mustApply(t, cfg, s, core.Action{Type: core.ActAnswer, VisitorID: v.ID, Option: v.DefaultOption})
		}
	}
}

// shiftAll：能上班的狗全部设为上班。
func shiftAll(t *testing.T, cfg *core.Config, s core.GameState) core.GameState {
	t.Helper()
	for _, d := range s.Dogs {
		a := core.Action{Type: core.ActSetShift, DogID: d.ID, Flag: true}
		if core.CanDo(&s, a, cfg).OK() {
			s = mustApply(t, cfg, s, a)
		}
	}
	return s
}

// playToEvening：早晨 → 默认答复访客 → 全员上班 → openShop → finishDay。
func playToEvening(t *testing.T, cfg *core.Config, s core.GameState) core.GameState {
	t.Helper()
	if s.Phase != core.PhaseMorning {
		t.Fatalf("playToEvening 需要 morning，实际 %q", s.Phase)
	}
	s = answerAll(t, cfg, s, false)
	s = shiftAll(t, cfg, s)
	s = mustApply(t, cfg, s, core.Action{Type: core.ActOpenShop})
	s = mustApply(t, cfg, s, core.Action{Type: core.ActFinishDay})
	if s.Phase != core.PhaseEvening {
		t.Fatalf("finishDay 后应为 evening，实际 %q", s.Phase)
	}
	return s
}

// finishEvening：默认答复晚间访客 → nextDay。
func finishEvening(t *testing.T, cfg *core.Config, s core.GameState) core.GameState {
	t.Helper()
	s = answerAll(t, cfg, s, true)
	return mustApply(t, cfg, s, core.Action{Type: core.ActNextDay})
}

// advance：调用 n 次 AdvanceDay（已结束则停止）。
func advance(cfg *core.Config, s core.GameState, n int) core.GameState {
	for i := 0; i < n && s.Phase != core.PhaseEnded; i++ {
		s = core.AdvanceDay(&s, cfg)
	}
	return s
}

func requireEnded(t *testing.T, s core.GameState) {
	t.Helper()
	if s.Phase != core.PhaseEnded {
		t.Fatalf("跑完 8 周后应为 ended，实际 phase=%q day=%d", s.Phase, s.Day)
	}
}

func mustJSON(t *testing.T, s core.GameState) []byte {
	t.Helper()
	b := core.ToJSON(&s)
	if len(b) == 0 {
		t.Fatal("ToJSON 返回空")
	}
	return b
}

func sameJSON(t *testing.T, what string, got, want []byte) {
	t.Helper()
	if !bytes.Equal(got, want) {
		t.Fatalf("%s：ToJSON 不同（%d 字节 vs %d 字节）", what, len(got), len(want))
	}
}

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("找不到 go.mod")
		}
		dir = parent
	}
}
