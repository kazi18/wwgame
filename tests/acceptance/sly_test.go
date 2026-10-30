package acceptance

import (
	"testing"

	"wwgame/internal/core"
)

// #11 阴险狗抢功后 → 店里营收与金币不变，boardRevenue 变化（spec 3.9）
//
// 直接调用导出的抢功转移函数 SlySteal（ASSUMPTIONS A32）：阴险狗本周营收 1000，
// 同事本周营收 800；抢走同事营收的 10%（slySteal）= 80。
func TestA11_SlyStealBoardOnly(t *testing.T) {
	cfg := loadCfg(t)
	sly := makeDog(1, core.BreedDachsShort, core.TraitSly, 1)
	sly.Week = core.WeekStat{Served: 40, Revenue: 1000, BoardRevenue: 1000, ShiftDays: 7}
	mate := makeDog(2, core.BreedTeddy, core.TraitWorkhorse, 1)
	mate.Week = core.WeekStat{Served: 32, Revenue: 800, BoardRevenue: 800, ShiftDays: 7}
	s := baseState(t, cfg, sly, mate)
	s.Gold = 1234.5
	s.Today.Revenue = 321
	before := mustJSON(t, s)

	out := core.SlySteal(&s, 1, 2, cfg)
	if len(out.Dogs) != 2 {
		t.Fatalf("SlySteal 后狗数 = %d, want 2", len(out.Dogs))
	}
	gs, gm := findDog(t, out, 1), findDog(t, out, 2)

	approx(t, gs.Week.BoardRevenue, 1080)
	approx(t, gm.Week.BoardRevenue, 720)
	if gs.Week.Revenue != 1000 || gm.Week.Revenue != 800 {
		t.Errorf("revenue 变了：%v / %v, want 1000 / 800", gs.Week.Revenue, gm.Week.Revenue)
	}
	approx(t, gs.Week.BoardRevenue+gm.Week.BoardRevenue, gs.Week.Revenue+gm.Week.Revenue)
	if out.Gold != s.Gold {
		t.Errorf("gold = %v, want %v（不变）", out.Gold, s.Gold)
	}
	if out.Today.Revenue != s.Today.Revenue {
		t.Errorf("today.revenue = %v, want %v（不变）", out.Today.Revenue, s.Today.Revenue)
	}
	sameJSON(t, "入参不得被修改", mustJSON(t, s), before)
}
