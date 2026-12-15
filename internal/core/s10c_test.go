package core

// v2.5：咖啡评分按星级保底、疲劳值累积/恢复、打烊后安排休息（A236、A237）。

import "testing"

func TestCoffeeScoreFloorByStar(t *testing.T) {
	c := loadTestConfig(t)
	b := &c.Balance
	if len(b.CoffeeScoreFloorByStar) == 0 {
		t.Fatal("缺少咖啡保底分配置")
	}
	want := []float64{55, 60, 65}
	for i, w := range want {
		if i < len(b.CoffeeScoreFloorByStar) && b.CoffeeScoreFloorByStar[i] != w {
			t.Errorf("第 %d 星保底 = %v, want %v", i+1, b.CoffeeScoreFloorByStar[i], w)
		}
	}
	s := CreateGame(7, c)
	for star := int32(1); star <= b.MaxStar; star++ {
		d := testDog(1, BreedTianyuan, TraitChill, star)
		floor := b.CoffeeScoreFloorByStar[star-1]
		for idx := 0; idx < 32; idx++ {
			score := coffeeScore(&s, idx, &d, DrinkLatte, c)
			if score < floor {
				t.Fatalf("%d★ 第 %d 单分数 %v 低于保底 %v", star, idx, score, floor)
			}
			if score > 100 {
				t.Fatalf("%d★ 分数 %v 超过 100", star, score)
			}
		}
		// 高星级的平均分应高于低星级
		if star > 1 {
			low := testDog(1, BreedTianyuan, TraitChill, star-1)
			sumLow, sumHigh := 0.0, 0.0
			for idx := 0; idx < 32; idx++ {
				sumLow += coffeeScore(&s, idx, &low, DrinkLatte, c)
				sumHigh += coffeeScore(&s, idx, &d, DrinkLatte, c)
			}
			if sumHigh <= sumLow {
				t.Errorf("%d★ 平均分应高于 %d★", star, star-1)
			}
		}
	}
}

func TestFatigueTickAndSlowdown(t *testing.T) {
	c := loadTestConfig(t)
	d := testDog(1, BreedTianyuan, TraitChill, 3)
	s := morningState(t, c, d)
	if s.Dogs[0].Fatigue != 0 {
		t.Fatal("开局疲劳应为 0")
	}
	// 默认关闭：不累积
	tickFatigue(&s, c)
	if s.Dogs[0].Fatigue != 0 {
		t.Error("默认路径关闭时疲劳不应变化")
	}

	c.Balance.FatigueEnabled = true
	s.Dogs[0].OnShift, s.Dogs[0].OnLeave = true, false
	tickFatigue(&s, c)
	if s.Dogs[0].Fatigue != c.Balance.FatiguePerDay {
		t.Errorf("上班应累积 %d，实际 %d", c.Balance.FatiguePerDay, s.Dogs[0].Fatigue)
	}
	// 疲劳超过 warn 时出品时间变慢
	base := serveTime(&s, &s.Dogs[0], DrinkLatte, c)
	s.Dogs[0].Fatigue = c.Balance.FatigueWarn
	slow := serveTime(&s, &s.Dogs[0], DrinkLatte, c)
	near(t, "疲劳时出品时间", slow, base*c.Balance.FatigueSlowMul)

	// 休息恢复并下限 0
	s.Dogs[0].OnShift = false
	s.Dogs[0].Fatigue = 10
	tickFatigue(&s, c)
	if s.Dogs[0].Fatigue != 0 {
		t.Errorf("休息应恢复到 0，实际 %d", s.Dogs[0].Fatigue)
	}
	// 累积封顶 fatigueMax
	s.Dogs[0].OnShift = true
	s.Dogs[0].Fatigue = c.Balance.FatigueMax - 1
	tickFatigue(&s, c)
	if s.Dogs[0].Fatigue != c.Balance.FatigueMax {
		t.Errorf("疲劳应封顶 %d，实际 %d", c.Balance.FatigueMax, s.Dogs[0].Fatigue)
	}
}

func TestSetShiftAllowedInEvening(t *testing.T) {
	c := loadTestConfig(t)
	d := testDog(1, BreedTianyuan, TraitChill, 1)
	s := morningState(t, c, d)
	s.Phase = PhaseEvening
	a := Action{Type: ActSetShift, DogID: s.Dogs[0].ID, Flag: false}
	if !CanDo(&s, a, c).OK() {
		t.Fatal("evening 应允许安排明天休息（ActSetShift）")
	}
	out := mustDo(t, c, s, a)
	if out.Dogs[0].OnShift {
		t.Error("ActSetShift(false) 后应标记为明天休息")
	}
}
