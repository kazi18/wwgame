package core

import (
	"math"
	"testing"
)

func near(t *testing.T, what string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-9*math.Max(1, math.Abs(want)) {
		t.Errorf("%s = %.10g, want %.10g", what, got, want)
	}
}

func testDog(id uint32, b Breed, tr Trait, star int32, drinks ...Drink) Dog {
	if len(drinks) == 0 {
		drinks = []Drink{DrinkEspresso, DrinkAmericano, DrinkLatte}
	}
	d := Dog{ID: id, Breed: b, Trait: tr, Mood: 70, Loyalty: 60, HiredWeek: 1, OnShift: true, StartsDay: 1}
	for _, x := range AllDrinks {
		for _, y := range drinks {
			if x == y {
				d.Drinks = append(d.Drinks, x)
				d.Stars[DrinkIndex(x)] = star
			}
		}
	}
	return d
}

func testState(dogs ...Dog) GameState {
	return GameState{Week: 1, Day: 1, ShopLevel: 1, Dogs: dogs, BreedM: map[Breed]BreedNews{}}
}

func TestAttrModifiers(t *testing.T) {
	c := loadTestConfig(t)
	s := testState(testDog(1, BreedCorgi, TraitChill, 1), testDog(2, BreedDachsShort, TraitSly, 1))
	d := Derive(&s, c)
	near(t, "柯基·佛系 attr", d.Dogs[0].Attr, 70*0.9*1.15)
	near(t, "阴险狗（有同事）attr", d.Dogs[1].Attr, 50*1.1)

	s.Dogs[0].OnShift = false
	d = Derive(&s, c)
	near(t, "阴险狗单独上班 attr", d.Dogs[1].Attr, 50*1.1*0.8)
	near(t, "Σattr 只算当班", d.ShiftAttrSum, 50*1.1*0.8)
	if d.ShiftCount != 1 {
		t.Errorf("shiftCount = %d", d.ShiftCount)
	}

	s.Dogs[0].OnShift = true
	s.Dogs[0].OnLeave = true
	d = Derive(&s, c)
	near(t, "同事请假时阴险狗也算单独上班", d.Dogs[1].Attr, 50*1.1*0.8)

	s.Dogs[1].AttrMods = []Mod{{Source: "viral", Mul: 1.5, DaysLeft: 3}}
	s.Dogs[1].Stars[DrinkIndex(DrinkLatte)] = 3 // avgStar = 5/3
	d = Derive(&s, c)
	near(t, "走红 + 星级", d.Dogs[1].Attr, 50*1.1*(1+0.1*(5.0/3-1))*1.5*0.8)
}

func TestExpectedWageDetails(t *testing.T) {
	c := loadTestConfig(t)
	sly := testDog(1, BreedDachsShort, TraitSly, 1)
	s := testState(sly)
	for weeks, mul := range map[int32]float64{0: 1, 3: 1, 4: 1.1, 7: 1.1, 8: 1.21, 12: 1.331} {
		s.Week = 1 + weeks
		near(t, "阴险狗加薪", Derive(&s, c).Dogs[0].ExpectedWage, 90*1.5*mul)
	}
	// 工资用真实性格：表面性格不影响
	s.Week = 1
	s.Dogs[0].Shown = ShownShrewd
	near(t, "表面性格不影响工资", Derive(&s, c).Dogs[0].ExpectedWage, 135)
	// 在职周数不为负
	s.Dogs[0].HiredWeek = 3
	if w := Derive(&s, c).Dogs[0].WeeksEmployed; w != 0 {
		t.Errorf("weeksEmployed = %d, want 0", w)
	}
	// 一款都不会：avgStar 按 1★，不 panic
	s.Dogs[0].Drinks = nil
	d := Derive(&s, c).Dogs[0]
	near(t, "无技能 avgStar", d.AvgStar, 1)
	near(t, "无技能工资", d.ExpectedWage, 135)
}

func TestServeTime(t *testing.T) {
	c := loadTestConfig(t)
	i := func(d Drink) int { return DrinkIndex(d) }
	s := testState(
		testDog(1, BreedTeddy, TraitWorkhorse, 1),
		testDog(2, BreedCorgi, TraitChill, 2),
		testDog(3, BreedDachsShort, TraitChill, 1, DrinkEspresso, DrinkColdbrew),
		testDog(4, BreedTianyuan, TraitChill, 3),
	)
	s.Dogs[3].Mood = 29
	s.Dogs[3].SpeedMods = []Mod{{Source: "squirrel", Mul: 0.8, DaysLeft: 1}}
	d := Derive(&s, c)
	near(t, "劳模 拿铁", d.Dogs[0].ServeTime[i(DrinkLatte)], 6/1.2)
	near(t, "柯基 2★ 美式", d.Dogs[1].ServeTime[i(DrinkAmericano)], 4*0.85/0.9)
	near(t, "短毛腊肠 浓缩", d.Dogs[2].ServeTime[i(DrinkEspresso)], 4/1.15)
	near(t, "短毛腊肠 冷萃", d.Dogs[2].ServeTime[i(DrinkColdbrew)], 8/0.8)
	near(t, "心情 < 30 + 松鼠 + 3★", d.Dogs[3].ServeTime[i(DrinkLatte)], 6*0.7/(0.7*0.8))
	if d.Dogs[2].ServeTime[i(DrinkLatte)] != 0 {
		t.Error("不会做的饮品出品时间应为 0")
	}
}

func TestTrafficAndEfficiency(t *testing.T) {
	c := loadTestConfig(t)
	s := testState(testDog(1, BreedTeddy, TraitWorkhorse, 1))
	s.Dogs[0].ContractWage = 100
	s.Dogs[0].Week.Revenue = 150
	s.Effects = []Effect{
		{Type: "trafficMul", Value: 1.25, DaysLeft: 1, StartsDay: 1},
		{Type: "trafficMul", Value: 0.8, DaysLeft: 2, StartsDay: 1},
		{Type: "trafficMul", Value: 3, DaysLeft: 5, StartsDay: 2}, // 未生效
		{Type: "trafficMul", Value: 3, DaysLeft: 0, StartsDay: 1}, // 已到期
	}
	d := Derive(&s, c)
	near(t, "trafficMul", d.TrafficMul, 1)
	near(t, "expected", d.ExpectedTraffic, 7.2*math.Pow(80.0/280, 0.8))
	s.CrisisWeeksLeft = 2
	near(t, "缩短营业", Derive(&s, c).TrafficMul, 0.75)

	dd := d.Dogs[0]
	if !dd.HasEfficiency || !dd.EfficiencyLow {
		t.Errorf("人效比 1.5 应有值且标红：%+v", dd)
	}
	near(t, "人效比", dd.Efficiency, 1.5)
	s.Dogs[0].ContractWage = 0
	if Derive(&s, c).Dogs[0].HasEfficiency {
		t.Error("contractWage = 0 时人效比应显示 —")
	}

	s.Dogs[0].OnShift = false
	if got := Derive(&s, c).ExpectedTraffic; got != 0 {
		t.Errorf("没人上班时期望客流 = %v, want 0", got)
	}
}

func TestDeriveOrderAndCandidates(t *testing.T) {
	c := loadTestConfig(t)
	s := testState(testDog(5, BreedShiba, TraitChill, 1), testDog(2, BreedTeddy, TraitChill, 1))
	s.Week = 6
	s.Applicants = []Applicant{{Dog: testDog(9, BreedDachsShort, TraitSly, 1)}}
	s.Cards = []Card{{Dog: testDog(8, BreedDachsShort, TraitSly, 1), Intent: 50}}
	d := Derive(&s, c)
	if d.Dogs[0].DogID != 2 || d.Dogs[1].DogID != 5 {
		t.Errorf("Dogs 应按 id 升序：%d %d", d.Dogs[0].DogID, d.Dogs[1].DogID)
	}
	near(t, "面试者按在职 0 周", d.Applicants[0].ExpectedWage, 135)
	near(t, "名片按在职 0 周", d.Cards[0].ExpectedWage, 135)
}

func TestBreedNews(t *testing.T) {
	c := loadTestConfig(t)
	s := testState()
	setBreedNews(&s, BreedCorgi, 2.5, 21, false, c)
	setBreedNews(&s, BreedShiba, 0.1, 7, false, c)
	setBreedNews(&s, BreedBichon, 1.5, 7, true, c)
	setBreedNews(&s, BreedTianyuan, 1.4, 7, true, c)
	near(t, "上限截断", s.BreedM[BreedCorgi].M, 2.0)
	near(t, "下限截断", s.BreedM[BreedShiba].M, 0.4)
	near(t, "比熊节日 ×2", s.BreedM[BreedBichon].M, 2.0)
	near(t, "田园犬节日不加倍", s.BreedM[BreedTianyuan].M, 1.4)
	near(t, "没有记录的品种 m = 1", breedM(&s, BreedGolden), 1)

	for i := 0; i < 10; i++ {
		tickBreedNews(&s)
	}
	if s.BreedM[BreedCorgi].HoldDaysLeft != 11 || s.BreedM[BreedShiba].HoldDaysLeft != 0 {
		t.Errorf("递减后 hold = %d / %d", s.BreedM[BreedCorgi].HoldDaysLeft, s.BreedM[BreedShiba].HoldDaysLeft)
	}
	weeklyBreedDecay(&s, c)
	near(t, "持续期未结束不回落", s.BreedM[BreedCorgi].M, 2.0)
	near(t, "持续期结束后回落", s.BreedM[BreedShiba].M, 1-0.6*0.7)

	n := BreedNews{M: 1.025}
	n = DecayBreedNews(n, c)
	near(t, "|m − 1| < 0.02 归 1", n.M, 1)
	n = DecayBreedNews(BreedNews{M: 0.975}, c) // → 0.9825，|m − 1| = 0.0175 < 0.02
	near(t, "低于 1 一侧也归 1", n.M, 1)
	n = DecayBreedNews(BreedNews{M: 0.97}, c) // → 0.979，|m − 1| = 0.021，不归 1
	near(t, "差值 ≥ 0.02 不归 1", n.M, 0.979)
	if got := WeeklyIntent(10, 1.5, c); got != 0 {
		t.Errorf("意向度下限截断 = %d", got)
	}
	if got := WeeklyIntent(100, 1.29, c); got != 85 {
		t.Errorf("m < 1.3 只 −15：%d", got)
	}
}

func TestSortedKeys(t *testing.T) {
	m := map[Breed]int{"shiba": 1, "bichon": 2, "teddy": 3, "corgi": 4}
	got := sortedKeys(m)
	want := []Breed{"bichon", "corgi", "shiba", "teddy"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("sortedKeys = %v", got)
		}
	}
	if len(sortedKeys(map[string]int(nil))) != 0 {
		t.Error("nil map 应返回空")
	}
}
