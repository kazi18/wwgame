package core

import (
	"testing"
)

func TestLiveOrderWeightsBranch(t *testing.T) {
	c := loadTestConfig(t)
	def, ok := findDrink(c, DrinkLatte)
	if !ok {
		t.Fatal("missing latte")
	}
	b := &c.Balance
	if got := drinkOrderWeight(def, DrinkLatte, b); got != def.OrderWeight {
		t.Fatalf("默认路径权重应保持 drinks.json 的值 %v，实际 %v", def.OrderWeight, got)
	}
	if b.LiveOrderWeightsEnabled {
		if w, ok := b.LiveOrderWeights[DrinkLatte]; !ok || w <= 0 {
			t.Fatalf("正式流程拿铁权重无效：%v", w)
		} else if w >= def.OrderWeight {
			t.Errorf("正式流程拿铁权重 %v 应低于旧权重 %v，避免一直点拿铁", w, def.OrderWeight)
		}
	}
	b.OrderWeightsLive = true
	if got := drinkOrderWeight(def, DrinkLatte, b); got != b.LiveOrderWeights[DrinkLatte] {
		t.Errorf("开启正式流程后应使用 live 权重 %v，实际 %v", b.LiveOrderWeights[DrinkLatte], got)
	}
	mono, _ := findDrink(c, DrinkMocha)
	delete(b.LiveOrderWeights, DrinkMocha)
	if got := drinkOrderWeight(mono, DrinkMocha, b); got != mono.OrderWeight {
		t.Errorf("live 表缺项时应回退 drinks.json 权重，实际 %v", got)
	}
}

func TestDerivedPayroll(t *testing.T) {
	c := loadTestConfig(t)
	s := CreateGame(3, c)
	s.Dogs[0].ContractWage = 120
	extra := s.Dogs[0]
	extra.ID = s.NextDogID
	extra.Name = "二号"
	extra.ContractWage = 80
	s.Dogs = append(s.Dogs, extra)
	out := Derive(&s, c)
	if out.PayrollTotal != 200 || len(out.Payroll) != 2 {
		t.Fatalf("发薪合计 = %v / %d 条，want 200 / 2", out.PayrollTotal, len(out.Payroll))
	}
	s.CrisisWeeksLeft = 1
	out = Derive(&s, c)
	want := 200 * c.Balance.CrisisWageMul
	if diff := out.PayrollTotal - want; diff < -0.001 || diff > 0.001 {
		t.Errorf("危机期间发薪合计 = %v, want %v", out.PayrollTotal, want)
	}
}
