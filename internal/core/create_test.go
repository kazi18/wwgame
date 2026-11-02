package core

import (
	"bytes"
	"encoding/json"
	"reflect"
	"slices"
	"testing"
	"unicode/utf8"
)

func TestCreateGameBasics(t *testing.T) {
	c := loadTestConfig(t)
	s := CreateGame(20261030, c)
	if s.Phase != PhaseMorning || s.Day != 1 || s.Week != 1 || s.ShopLevel != 1 {
		t.Fatalf("开局阶段不对：%+v", s)
	}
	if s.Gold != 1000 || s.Tension != 50 || s.HasYesterday {
		t.Errorf("gold %v tension %d hasYesterday %v", s.Gold, s.Tension, s.HasYesterday)
	}
	if len(s.Dogs) != 1 {
		t.Fatalf("开局狗 %d 只", len(s.Dogs))
	}
	d := s.Dogs[0]
	if d.ID != 1 || !d.OnShift || d.HiredWeek != 1 || d.StartsDay != 1 || d.Mood != 70 || d.Loyalty != 60 {
		t.Errorf("开局狗字段不对：%+v", d)
	}
	if !slices.Equal(d.Drinks, []Drink{DrinkEspresso, DrinkAmericano, DrinkLatte}) {
		t.Errorf("开局狗技能 = %v", d.Drinks)
	}
	if trait, _ := findTrait(c, d.Trait); d.Shown != trait.Shown {
		t.Errorf("表面性格 = %s", d.Shown)
	}
	if w := expectedWage(&s, &d, 0, c); d.ContractWage != w || w <= 0 {
		t.Errorf("合同工资 %v，期望工资 %v", d.ContractWage, w)
	}
	for _, b := range c.Breeds {
		if n, ok := s.BreedM[b.ID]; !ok || n.M != 1 || n.HoldDaysLeft != 0 {
			t.Errorf("BreedM[%s] = %+v", b.ID, n)
		}
	}
	if s.RngState == s.Seed {
		t.Error("开局应消耗了随机数")
	}
	if len(s.Visitors) != 0 {
		t.Error("第 1 天早晨不应有访客（面试者第 2–7 天到）")
	}
}

func TestCreateGameDeterministic(t *testing.T) {
	c := loadTestConfig(t)
	for _, seed := range []uint32{0, 1, 99, 4294967295} {
		a, _ := json.Marshal(CreateGame(seed, c))
		b, _ := json.Marshal(CreateGame(seed, c))
		if !bytes.Equal(a, b) {
			t.Fatalf("seed %d 两次开局不同", seed)
		}
	}
	a, _ := json.Marshal(CreateGame(1, c))
	b, _ := json.Marshal(CreateGame(2, c))
	if bytes.Equal(a, b) {
		t.Error("不同种子开局完全相同")
	}
}

func TestApplicantsWeek1(t *testing.T) {
	c := loadTestConfig(t)
	unlocked := []Drink{DrinkEspresso, DrinkAmericano, DrinkLatte}
	counts := map[int]int{}
	for seed := uint32(0); seed < 500; seed++ {
		s := CreateGame(seed, c)
		n := len(s.Applicants)
		counts[n]++
		if n < 2 || n > 4 {
			t.Fatalf("seed %d 面试者 %d 人", seed, n)
		}
		perDay := map[int32]int{}
		names := map[string]bool{s.Dogs[0].Name: true}
		nextID := s.Dogs[0].ID
		for _, a := range s.Applicants {
			d := a.Dog
			if a.ArrivalDay < 2 || a.ArrivalDay > 7 {
				t.Fatalf("seed %d 到达日 %d", seed, a.ArrivalDay)
			}
			perDay[a.ArrivalDay]++
			if perDay[a.ArrivalDay] > 2 {
				t.Fatalf("seed %d 第 %d 天来了 %d 位", seed, a.ArrivalDay, perDay[a.ArrivalDay])
			}
			if names[d.Name] {
				t.Fatalf("seed %d 重名 %s", seed, d.Name)
			}
			names[d.Name] = true
			if d.ID != nextID+1 {
				t.Fatalf("seed %d 狗 id 不连续：%d", seed, d.ID)
			}
			nextID = d.ID
			if len(d.Drinks) < 2 || len(d.Drinks) > 3 {
				t.Fatalf("seed %d 第 1 周技能 %d 款", seed, len(d.Drinks))
			}
			prev := -1
			for _, x := range d.Drinks {
				if !slices.Contains(unlocked, x) || DrinkIndex(x) <= prev {
					t.Fatalf("seed %d 技能 %v 未解锁或未按顺序", seed, d.Drinks)
				}
				prev = DrinkIndex(x)
			}
			for i, x := range AllDrinks {
				st := d.Stars[i]
				if dogKnows(&d, x) != (st > 0) || st > 3 {
					t.Fatalf("seed %d 星级 %v 与技能 %v 不符", seed, d.Stars, d.Drinks)
				}
			}
			if d.OnShift || d.HiredWeek != 0 || d.ContractWage != 0 {
				t.Fatalf("面试者不应是入职状态：%+v", d)
			}
			if a.Tell != "" {
				ok := false
				for _, tl := range c.Tells {
					ok = ok || tl.ID == a.Tell
				}
				if !ok {
					t.Fatalf("未知线索 %s", a.Tell)
				}
			}
		}
		if s.NextDogID != nextID+1 {
			t.Fatalf("NextDogID = %d, want %d", s.NextDogID, nextID+1)
		}
		if len(s.UsedNames) != len(names) {
			t.Fatalf("UsedNames %d 个，实际用了 %d 个", len(s.UsedNames), len(names))
		}
	}
	for n := 2; n <= 4; n++ {
		if counts[n] < 120 || counts[n] > 215 {
			t.Errorf("面试者人数 %d 出现 %d 次（500 局），不够均匀：%v", n, counts[n], counts)
		}
	}
}

func TestTeddyStarBonus(t *testing.T) {
	c := loadTestConfig(t)
	d := testDog(1, BreedTeddy, TraitChill, 1, DrinkEspresso, DrinkLatte, DrinkCappuccino)
	d.Stars[DrinkIndex(DrinkCappuccino)] = 3
	applyStarBonus(&d, c)
	if d.Stars[DrinkIndex(DrinkEspresso)] != 1 || d.Stars[DrinkIndex(DrinkLatte)] != 2 || d.Stars[DrinkIndex(DrinkCappuccino)] != 3 {
		t.Errorf("泰迪星级 = %v", d.Stars)
	}
	if d.Stars[DrinkIndex(DrinkMocha)] != 0 {
		t.Error("不会做的饮品不应加星")
	}
	found := false
	for seed := uint32(0); seed < 300 && !found; seed++ {
		s := CreateGame(seed, c)
		if s.Dogs[0].Breed == BreedTeddy {
			found = true
			if s.Dogs[0].Stars[DrinkIndex(DrinkLatte)] != 2 || s.Dogs[0].Stars[DrinkIndex(DrinkEspresso)] != 1 {
				t.Errorf("开局泰迪星级 = %v（拿铁应为 2★）", s.Dogs[0].Stars)
			}
		}
	}
	if !found {
		t.Error("300 个种子里没有开局泰迪")
	}
}

func TestTraitAndTellDistribution(t *testing.T) {
	c := loadTestConfig(t)
	const n = 20000
	r := Rng{State: 42}
	golden := 0
	for i := 0; i < n; i++ {
		if pickTrait(BreedGolden, &r, c) == TraitEqHigh {
			golden++
		}
	}
	if p := float64(golden) / n; p < 0.58 || p > 0.62 {
		t.Errorf("金毛高情商比例 %.3f，应约 0.6", p)
	}
	corgi := 0
	for i := 0; i < n; i++ {
		if pickTrait(BreedCorgi, &r, c) == TraitEqHigh {
			corgi++
		}
	}
	if p := float64(corgi) / n; p < 0.18 || p > 0.22 {
		t.Errorf("柯基高情商比例 %.3f，应约 0.2", p)
	}

	tellOf := map[string]Trait{}
	for _, tl := range c.Tells {
		tellOf[tl.ID] = tl.Trait
	}
	sly, chillTells, chillSly := 0, 0, 0
	for i := 0; i < n; i++ {
		if tl := pickTell(TraitSly, &r, c); tl != "" {
			if tellOf[tl] != TraitSly {
				t.Fatalf("阴险狗露出了 %s", tl)
			}
			sly++
		}
		if tl := pickTell(TraitChill, &r, c); tl != "" {
			chillTells++
			if tellOf[tl] == TraitSly {
				chillSly++
			}
		}
	}
	if p := float64(sly) / n; p < 0.58 || p > 0.62 {
		t.Errorf("阴险线索比例 %.3f，应约 0.6", p)
	}
	if p := float64(chillTells) / n; p < 0.135 || p > 0.165 {
		t.Errorf("误导线索比例 %.3f，应约 0.15", p)
	}
	if p := float64(chillSly) / float64(chillTells); p < 0.45 || p > 0.55 {
		t.Errorf("误导线索中阴险的占比 %.3f，应约 0.5", p)
	}
}

func TestSkillsAndStars(t *testing.T) {
	c := loadTestConfig(t)
	r := Rng{State: 7}
	all := []Drink{DrinkEspresso, DrinkAmericano, DrinkLatte, DrinkCappuccino, DrinkMocha}
	sizes := map[int]int{}
	for i := 0; i < 3000; i++ {
		got := pickSkills(&r, all, c)
		sizes[len(got)]++
		for j := 1; j < len(got); j++ {
			if DrinkIndex(got[j]) <= DrinkIndex(got[j-1]) {
				t.Fatalf("技能重复或未按顺序：%v", got)
			}
		}
	}
	if sizes[2] == 0 || sizes[3] == 0 || sizes[4] == 0 || len(sizes) != 3 {
		t.Errorf("技能数分布 = %v", sizes)
	}
	stars := map[int32]int{}
	for i := 0; i < 20000; i++ {
		stars[pickStar(&r, c)]++
	}
	if p := float64(stars[1]) / 20000; p < 0.68 || p > 0.72 {
		t.Errorf("1★ 比例 %.3f", p)
	}
	if p := float64(stars[3]) / 20000; p < 0.04 || p > 0.06 {
		t.Errorf("3★ 比例 %.3f", p)
	}
}

func TestNamesExhausted(t *testing.T) {
	c := loadTestConfig(t)
	small := *c
	small.Names = []string{"甲", "乙"}
	s := GameState{UsedNames: []string{}}
	r := Rng{State: 3}
	seen := map[string]bool{}
	for i := 0; i < 6; i++ {
		n := pickName(&s, &r, &small)
		if seen[n] || n == "" {
			t.Fatalf("第 %d 个名字 %q 重复或为空（%v）", i, n, s.UsedNames)
		}
		seen[n] = true
		if i >= 2 {
			base, suffix := []rune(n)[0], string([]rune(n)[1:])
			if (base != '甲' && base != '乙') || suffix == "" || suffix[0] < '2' {
				t.Errorf("池子用完后的名字 %q 应为 甲/乙 + 序号（从 2 起）", n)
			}
		}
	}
	if utf8.RuneCountInString(s.UsedNames[0]) > 3 {
		t.Error("名字过长")
	}
}

func TestArrivalDayCapacity(t *testing.T) {
	r := Rng{State: 1}
	perDay := map[int32]int32{}
	for i := 0; i < 12; i++ {
		d, ok := pickArrivalDay(&r, perDay, 2, 7, 2)
		if !ok {
			t.Fatalf("第 %d 位应还有空位", i)
		}
		perDay[d]++
	}
	if _, ok := pickArrivalDay(&r, perDay, 2, 7, 2); ok {
		t.Error("每天都满 2 位后不应再分到日子")
	}
	for d := int32(2); d <= 7; d++ {
		if perDay[d] != 2 {
			t.Errorf("第 %d 天 %d 位", d, perDay[d])
		}
	}
}

// ---------------------------------------------------------------- Clone

// fill 用反射把 v 的每个字段填成非零值：切片长度 1、map 一个键（递归）。
func fill(v reflect.Value, depth int) {
	switch v.Kind() {
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			fill(v.Field(i), depth)
		}
	case reflect.Slice:
		s := reflect.MakeSlice(v.Type(), 2, 2)
		for i := 0; i < 2; i++ {
			fill(s.Index(i), depth+1)
		}
		v.Set(s)
	case reflect.Map:
		m := reflect.MakeMap(v.Type())
		k := reflect.New(v.Type().Key()).Elem()
		e := reflect.New(v.Type().Elem()).Elem()
		fill(k, depth+1)
		fill(e, depth+1)
		m.SetMapIndex(k, e)
		v.Set(m)
	case reflect.Array:
		for i := 0; i < v.Len(); i++ {
			fill(v.Index(i), depth)
		}
	case reflect.String:
		v.SetString("x")
	case reflect.Bool:
		v.SetBool(true)
	case reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64, reflect.Int:
		v.SetInt(3)
	case reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uint:
		v.SetUint(3)
	case reflect.Float64, reflect.Float32:
		v.SetFloat(1.5)
	}
}

// noAlias 检查 a、b 中所有非空切片与 map 都不共享底层存储。
func noAlias(t *testing.T, path string, a, b reflect.Value) {
	switch a.Kind() {
	case reflect.Struct:
		for i := 0; i < a.NumField(); i++ {
			noAlias(t, path+"."+a.Type().Field(i).Name, a.Field(i), b.Field(i))
		}
	case reflect.Slice:
		if a.IsNil() != b.IsNil() {
			t.Errorf("%s：nil 状态不同", path)
			return
		}
		if a.Len() > 0 && a.Pointer() == b.Pointer() {
			t.Errorf("%s：切片共享底层数组", path)
		}
		for i := 0; i < a.Len() && i < b.Len(); i++ {
			noAlias(t, path+"[]", a.Index(i), b.Index(i))
		}
	case reflect.Map:
		if a.IsNil() != b.IsNil() {
			t.Errorf("%s：nil 状态不同", path)
			return
		}
		if !a.IsNil() && a.Pointer() == b.Pointer() {
			t.Errorf("%s：map 是同一个", path)
		}
		for _, k := range a.MapKeys() {
			noAlias(t, path+"{}", a.MapIndex(k), b.MapIndex(k))
		}
	case reflect.Array:
		for i := 0; i < a.Len(); i++ {
			noAlias(t, path+"[]", a.Index(i), b.Index(i))
		}
	case reflect.Pointer, reflect.Interface, reflect.Func, reflect.Chan:
		t.Errorf("%s：GameState 不应含 %s 字段（4.1 纯数据）", path, a.Kind())
	}
}

func TestCloneDeep(t *testing.T) {
	var s GameState
	fill(reflect.ValueOf(&s).Elem(), 0)
	c := s.Clone()
	if !reflect.DeepEqual(s, c) {
		t.Fatal("Clone 内容不同")
	}
	noAlias(t, "GameState", reflect.ValueOf(s), reflect.ValueOf(c))

	before, _ := json.Marshal(s)
	c.Dogs[0].Drinks[0] = "changed"
	c.Visitors[0].Vars["x"] = "changed"
	c.BreedM["x"] = BreedNews{M: 9}
	c.Today.Timeline[0].Price = 99
	after, _ := json.Marshal(s)
	if !bytes.Equal(before, after) {
		t.Error("修改 Clone 影响了原状态")
	}
}

func TestCloneNilVsEmpty(t *testing.T) {
	var zero GameState
	if c := zero.Clone(); !reflect.DeepEqual(zero, c) {
		t.Error("零值 Clone 后应保持 nil 字段")
	}
	cfg := loadTestConfig(t)
	s := CreateGame(5, cfg)
	a, _ := json.Marshal(s)
	b, _ := json.Marshal(s.Clone())
	if !bytes.Equal(a, b) {
		t.Errorf("Clone 前后 JSON 不同：\n%s\n%s", a, b)
	}
	if s.Clone().Visitors == nil || s.Clone().Effects == nil {
		t.Error("空切片 Clone 后不应变成 nil")
	}
}
