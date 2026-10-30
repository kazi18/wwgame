package acceptance

import (
	"testing"

	"wwgame/internal/core"
)

// #08 当班没有狗会做拿铁，来 1 位点拿铁的客人 → lostNoSkill +1，营收不变
//
// 只改测试里的配置副本（ASSUMPTIONS A34）：除拿铁外 orderWeight = 0；baseTraffic = 1、
// trafficElasticity = 0，使期望客流恰为 1。
func TestA08_NoSkillLost(t *testing.T) {
	files := loadFiles(t)
	patchObject(t, files, "balance.json", func(m map[string]any) {
		m["baseTraffic"] = 1.0
		m["trafficElasticity"] = 0.0
	})
	patchArray(t, files, "drinks.json", func(d map[string]any) {
		if d["id"] != string(core.DrinkLatte) {
			d["orderWeight"] = 0.0
		}
	})
	cfg := loadCfgFrom(t, files)

	s := baseState(t, cfg, makeDog(1, core.BreedTianyuan, core.TraitChill, 1, core.DrinkEspresso, core.DrinkAmericano))
	goldBefore := s.Gold
	s = mustApply(t, cfg, s, core.Action{Type: core.ActOpenShop})

	if s.Today.Customers != 1 {
		t.Fatalf("customers = %d, want 1", s.Today.Customers)
	}
	if s.Today.LostNoSkill != 1 {
		t.Errorf("lostNoSkill = %d, want 1", s.Today.LostNoSkill)
	}
	if s.Today.LostBusy != 0 {
		t.Errorf("lostBusy = %d, want 0", s.Today.LostBusy)
	}
	if s.Today.Revenue != 0 || s.Today.Cost != 0 {
		t.Errorf("revenue / cost = %v / %v, want 0 / 0", s.Today.Revenue, s.Today.Cost)
	}
	if s.Gold != goldBefore {
		t.Errorf("gold = %v, want %v（不变）", s.Gold, goldBefore)
	}
	if len(s.Today.Timeline) != 1 {
		t.Fatalf("timeline 条数 = %d, want 1", len(s.Today.Timeline))
	}
	sale := s.Today.Timeline[0]
	if sale.Drink != core.DrinkLatte || sale.DogID != 0 || sale.Lost != core.LostNoSkill {
		t.Errorf("timeline[0] = %+v, want {drink: latte, dogId: 0, lost: noSkill}", sale)
	}
}
