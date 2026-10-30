package acceptance

import (
	"testing"

	"wwgame/internal/core"
)

// #01–#05：派生公式（spec 3.5、3.6）。

// #01 泰迪·劳模，m=1，全 1★，在职 0 周 → expectedWage = 151.79
func TestA01_TeddyWorkhorseWage(t *testing.T) {
	cfg := loadCfg(t)
	s := baseState(t, cfg, makeDog(1, core.BreedTeddy, core.TraitWorkhorse, 1))
	setM(&s, core.BreedTeddy, 1)
	d := findDerived(t, core.Derive(&s, cfg), 1)
	if d.WeeksEmployed != 0 {
		t.Errorf("weeksEmployed = %d, want 0", d.WeeksEmployed)
	}
	approx(t, d.ExpectedWage, 151.79)
}

// #02 柴犬·高情商，m=1.5，全 1★ → expectedWage = 167.57
func TestA02_ShibaEqHighHotWage(t *testing.T) {
	cfg := loadCfg(t)
	s := baseState(t, cfg, makeDog(1, core.BreedShiba, core.TraitEqHigh, 1))
	setM(&s, core.BreedShiba, 1.5)
	d := findDerived(t, core.Derive(&s, cfg), 1)
	approx(t, d.ExpectedWage, 167.57)
}

// #03 短毛腊肠·阴险，m=1，全 1★，在职 4 周 → expectedWage = 148.50
func TestA03_DachsShortSlyRaiseWage(t *testing.T) {
	cfg := loadCfg(t)
	s := baseState(t, cfg, makeDog(1, core.BreedDachsShort, core.TraitSly, 1))
	setM(&s, core.BreedDachsShort, 1)
	s.Week = 5
	s.Day = 29
	d := findDerived(t, core.Derive(&s, cfg), 1)
	if d.WeeksEmployed != 4 {
		t.Errorf("weeksEmployed = %d, want 4", d.WeeksEmployed)
	}
	approx(t, d.ExpectedWage, 148.50)
}

// #04 用例 01 的狗全部升到 3★ → expectedWage = 197.33
func TestA04_TeddyWorkhorseThreeStarWage(t *testing.T) {
	cfg := loadCfg(t)
	s := baseState(t, cfg, makeDog(1, core.BreedTeddy, core.TraitWorkhorse, 3))
	setM(&s, core.BreedTeddy, 1)
	d := findDerived(t, core.Derive(&s, cfg), 1)
	approx(t, d.AvgStar, 3)
	approx(t, d.ExpectedWage, 197.33)
}

// #05 当班 Σattr = 334.5，baseTraffic 7.2，trafficMul 1 → 期望日客流 = 8.30
// 阵容（6.2 第 3 周）：泰迪·劳模 80 + 田园犬·佛系 63 + 柴犬·高情商（m=1.5）136.5 + 短毛腊肠·阴险 55。
func TestA05_ExpectedTraffic(t *testing.T) {
	cfg := loadCfg(t)
	s := baseState(t, cfg,
		makeDog(1, core.BreedTeddy, core.TraitWorkhorse, 1),
		makeDog(2, core.BreedTianyuan, core.TraitChill, 1),
		makeDog(3, core.BreedShiba, core.TraitEqHigh, 1),
		makeDog(4, core.BreedDachsShort, core.TraitSly, 1),
	)
	setM(&s, core.BreedTeddy, 1)
	setM(&s, core.BreedTianyuan, 1)
	setM(&s, core.BreedShiba, 1.5)
	setM(&s, core.BreedDachsShort, 1)
	d := core.Derive(&s, cfg)
	approx(t, d.ShiftAttrSum, 334.5)
	approx(t, d.ExpectedTraffic, 8.30)
}
