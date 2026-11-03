package core

import "testing"

// RunExpected（3.14）中 #10 夹具没有覆盖到的分支。

func baseFixture() Fixture {
	dog := func(id uint32, b Breed, t Trait) FixtureDog {
		return FixtureDog{ID: id, Breed: b, Trait: t, Shown: Shown(t), Drinks: []Drink{DrinkLatte, DrinkEspresso, DrinkAmericano},
			Star: 1, Mood: 70, Loyalty: 60, HiredWeek: 1}
	}
	return Fixture{
		Weeks: 2, StartGold: 1000, BaseTraffic: 7.2, AllOnShift: true, LockedDrinks: []Drink{DrinkColdbrew},
		StartDogs: []FixtureDog{dog(1, BreedTeddy, TraitWorkhorse), dog(2, BreedTianyuan, TraitChill)},
	}
}

func TestExpectedStar(t *testing.T) {
	c := loadTestConfig(t)
	for _, x := range []struct {
		init int32
		cum  float64
		want int32
	}{{1, 59.999, 1}, {1, 60, 2}, {1, 119.9, 2}, {1, 120, 3}, {2, 60, 3}, {3, 500, 3}, {1, 0, 1}} {
		if got := expectedStar(x.init, x.cum, c); got != x.want {
			t.Errorf("expectedStar(%d, %v) = %d, want %d", x.init, x.cum, got, x.want)
		}
	}
}

// 超额只截掉一次、平摊一轮给未超限的狗；平摊后再超过上限的不再处理。
func TestSplitCupsOneRound(t *testing.T) {
	c := loadTestConfig(t)
	// 3 只狗：attr 900 / 50 / 50，周客流 100 → 0.4×0.9+0.2 = 0.56 → 56，其余 0.02+0.2 = 22
	cups := splitCups(100, []float64{900, 50, 50}, 1000, c)
	near(t, "超限狗截到 40", cups[0], 40)
	near(t, "未超限狗 22 + 16/2", cups[1], 30)
	near(t, "未超限狗 22 + 16/2", cups[2], 30)
	near(t, "总杯数守恒", cups[0]+cups[1]+cups[2], 100)

	// 2 只狗：每只至少 0.3，超限的截到 40，另一只拿到平摊后超过 40 也不再处理
	cups = splitCups(100, []float64{1000, 0}, 1000, c)
	near(t, "截到 40", cups[0], 40)
	near(t, "只平摊一轮", cups[1], 60)

	if got := splitCups(100, nil, 0, c); len(got) != 0 {
		t.Error("没有狗时返回空")
	}
}

func TestRunExpectedLockedDrinksAndUnlock(t *testing.T) {
	c := loadTestConfig(t)
	f := baseFixture()
	f.Weeks = 6
	rep := RunExpected(c, f)
	if len(rep.Weeks) != 6 {
		t.Fatalf("weeks = %d", len(rep.Weeks))
	}
	// 第 6 周冷萃按配置解锁，但被 lockedDrinks 锁住：客单价只含前 5 款
	s := GameState{Week: 6}
	p, _ := menuAverages(&s, f.LockedDrinks, c)
	pAll, _ := menuAverages(&s, nil, c)
	near(t, "锁住冷萃后的客单价", p, (15*15+25*18+30*25+20*25+10*30)/100.0)
	if pAll <= p {
		t.Error("不锁冷萃时客单价应更高")
	}
	s.Week = 1
	p1, c1 := menuAverages(&s, nil, c)
	near(t, "第 1 周客单价", p1, (15*15+25*18+30*25)/70.0)
	near(t, "第 1 周单杯成本", c1, (15*4+25*5+30*8)/70.0)
}

func TestRunExpectedWeekOne(t *testing.T) {
	c := loadTestConfig(t)
	f := baseFixture()
	rep := RunExpected(c, f)
	s := GameState{Week: 1, Day: 1, Dogs: []Dog{fixtureDog(f.StartDogs[0]), fixtureDog(f.StartDogs[1])}}
	setAllStars(&s.Dogs[0], 1)
	setAllStars(&s.Dogs[1], 1)
	sum := attr(&s, &s.Dogs[0], 2, c) + attr(&s, &s.Dogs[1], 2, c)
	cust := expectedTraffic(sum, 1, c) * 7
	price, cost := menuAverages(&s, nil, c)
	w := rep.Weeks[0]
	near(t, "营收", w.Revenue, cust*price)
	near(t, "成本", w.Cost, cust*cost)
	near(t, "工资", w.Wages, expectedWage(&s, &s.Dogs[0], 0, c)+expectedWage(&s, &s.Dogs[1], 0, c))
	near(t, "净利", w.Net, w.Revenue-w.Cost-w.Wages)
	near(t, "期末资金", w.GoldEnd, 1000+w.Net)
	near(t, "合计净利", rep.Total.Net, rep.Weeks[0].Net+rep.Weeks[1].Net)
	near(t, "净利率", rep.NetMarginPct, rep.Total.Net/rep.Total.Revenue*100)
	if c.Balance.BaseTraffic != 7.2 {
		t.Error("RunExpected 不得修改正式配置")
	}
}

// 新闻持续期按周递减：holdDays 7 当周结算就回落，14 天的要第 2 周结算才回落；客流效果到期移除。
func TestRunExpectedNewsAndEffectWeeks(t *testing.T) {
	c := loadTestConfig(t)
	s := GameState{Day: 1, Week: 1, BreedM: map[Breed]BreedNews{}, Effects: []Effect{}}
	applyFixtureEffect(&s, FixtureEffect{Type: fxBreedM, Breed: BreedShiba, Value: 1.5, HoldDays: 7}, c)
	applyFixtureEffect(&s, FixtureEffect{Type: fxBreedM, Breed: BreedCorgi, Value: 1.5, HoldDays: 14}, c)
	applyFixtureEffect(&s, FixtureEffect{Type: fxTrafficMul, Value: 0.8, Days: 7}, c)
	near(t, "当周客流乘数", trafficMul(&s, c), 0.8)
	endExpectedWeek(&s, c)
	near(t, "7 天新闻当周回落", s.BreedM[BreedShiba].M, 1.35)
	near(t, "14 天新闻还没回落", s.BreedM[BreedCorgi].M, 1.5)
	if len(s.Effects) != 0 {
		t.Error("7 天的客流效果应在当周结算后移除")
	}
	endExpectedWeek(&s, c)
	near(t, "14 天新闻第 2 周回落", s.BreedM[BreedCorgi].M, 1.35)
}

func TestRunExpectedUnsupported(t *testing.T) {
	c := loadTestConfig(t)
	for name, mod := range map[string]func(f *Fixture){
		"未知效果": func(f *Fixture) {
			f.Schedule = []FixtureEvent{{Week: 1, Effect: FixtureEffect{Type: "gold", Value: 1}}}
		},
		"allOnShift": func(f *Fixture) { f.AllOnShift = false },
		"没有狗":        func(f *Fixture) { f.StartDogs = nil },
		"0 周":        func(f *Fixture) { f.Weeks = 0 },
	} {
		f := baseFixture()
		mod(&f)
		if rep := RunExpected(c, f); len(rep.Weeks) != 0 {
			t.Errorf("%s：应返回空报告", name)
		}
	}
}
