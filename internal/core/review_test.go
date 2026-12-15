package core

// S10-B 口碑经济内核回归：咖啡评分 / 5 档 / 次日评价与声望 / 老王商店扩编阶梯。

import "testing"

func TestCoffeeScoreAndGrade(t *testing.T) {
	c := loadTestConfig(t)
	b := &c.Balance
	if coffeeGrade(b.CoffeePerfectMin, c) != gradePerfect ||
		coffeeGrade(b.CoffeeGoodMin, c) != gradeGood ||
		coffeeGrade(b.CoffeeNormalMin, c) != gradeNormal ||
		coffeeGrade(b.CoffeeBadMin, c) != gradePoor ||
		coffeeGrade(b.CoffeeBadMin-1, c) != gradeTerrible {
		t.Error("5 档阈值映射不对")
	}
	// 擅长（3★）搞砸概率应远低于 1★
	if b.CoffeeRuinChanceByStar[0] <= b.CoffeeRuinChanceByStar[len(b.CoffeeRuinChanceByStar)-1] {
		t.Error("搞砸概率应随擅长程度下降")
	}
	if coffeeTipMul(gradePerfect, c) <= coffeeTipMul(gradeNormal, c) ||
		coffeeTipMul(gradeTerrible, c) != 0 {
		t.Error("完美应多给小费、糟糕应退款")
	}
	s := CreateGame(7, c)
	d := testDog(1, BreedTianyuan, TraitChill, 3)
	// 同一局同一单同一狗的分数必须确定
	a := coffeeScore(&s, 0, &d, DrinkLatte, c)
	bb := coffeeScore(&s, 0, &d, DrinkLatte, c)
	if a != bb || a < 0 || a > 100 {
		t.Errorf("咖啡分数应确定且在 0..100：%v %v", a, bb)
	}
	if coffeeGradeKey(gradePerfect) != "coffee.perfect" {
		t.Error("分档文案键不对")
	}
}

func TestCoffeeReviewDisabledOnDefaultPath(t *testing.T) {
	c := loadTestConfig(t)
	if c.Balance.ReputationEnabled {
		t.Fatal("core 默认路径应关闭口碑支路（A196/A216）")
	}
	s := CreateGame(7, c)
	if s.Reputation != c.Balance.ReputationInit {
		t.Errorf("声望初值 = %d, want %d", s.Reputation, c.Balance.ReputationInit)
	}
	applyCoffeeReview(&s, gradePerfect, "regular", 0, c)
	applyCoffeeReview(&s, gradeTerrible, guestPicky, 0, c)
	if s.PendingReview != 0 || len(s.Effects) != 0 || s.Reputation != c.Balance.ReputationInit {
		t.Error("关闭时不应产生评价 / 效果 / 声望变化")
	}
	if CanDo(&s, Action{Type: ActShopBuy, ShopItem: shopPromo}, c).OK() {
		t.Error("关闭时商店应不可用")
	}
	if staffFull(&s, c) {
		t.Error("默认路径 staffFull 仍按 staffCap=5 判定")
	}
}

func TestCoffeeGoodBadAndNews(t *testing.T) {
	c := loadTestConfig(t)
	c.Balance.ReputationEnabled = true
	c.Balance.GoodReviewChance = 1 // 必触发好评
	good := CreateGame(7, c)
	base := good.Reputation
	applyCoffeeReview(&good, gradePerfect, "regular", 0, c)
	if good.Reputation <= base || good.PendingReview != reviewGood {
		t.Errorf("完美咖啡应涨声望并预告好评：rep=%d pending=%d", good.Reputation, good.PendingReview)
	}
	resolveReviewNews(&good)
	if good.PendingReview != 0 || len(good.Newspaper) != 1 || good.Newspaper[0].ID != GoodReviewNewsID {
		t.Errorf("次日晨报应出现好评：%v", good.Newspaper)
	}

	bad := CreateGame(7, c)
	applyCoffeeReview(&bad, gradeTerrible, guestPicky, 0, c)
	if bad.Reputation >= base || bad.PendingReview != reviewBad || len(bad.Effects) != 1 {
		t.Errorf("糟糕咖啡应掉声望 / 差评 / 次日客流惩罚：rep=%d pending=%d effects=%d",
			bad.Reputation, bad.PendingReview, len(bad.Effects))
	}
	if bad.Effects[0].Type != effTrafficMul || bad.Effects[0].StartsDay != bad.Day+1 {
		t.Errorf("客流惩罚应次日生效：%+v", bad.Effects[0])
	}
	resolveReviewNews(&bad)
	if len(bad.Newspaper) != 1 || bad.Newspaper[0].ID != BadReviewNewsID {
		t.Errorf("次日晨报应出现差评：%v", bad.Newspaper)
	}
	other := CreateGame(7, c)
	applyCoffeeReview(&other, gradePoor, "regular", 0, c)
	if other.PendingReview != 0 || len(other.Effects) != 0 {
		t.Error("非挑剔客的差劲咖啡不应触发差评链")
	}
}

func TestShopBuyPromoAndStaffLadder(t *testing.T) {
	c := loadTestConfig(t)
	c.Balance.ReputationEnabled = true
	s := CreateGame(7, c)
	s.Gold = 20000
	if !CanDo(&s, Action{Type: ActShopBuy, ShopItem: shopPromo}, c).OK() {
		t.Fatal("金币足够时应可买宣传")
	}
	promo := mustDo(t, c, s, Action{Type: ActShopBuy, ShopItem: shopPromo})
	if promo.Gold >= s.Gold || len(promo.Effects) != 1 || promo.Effects[0].Value != c.Balance.ShopPromoMul {
		t.Errorf("宣传应扣金币并给次日大客流：gold %.2f effects %+v", promo.Gold, promo.Effects)
	}
	if promo.Effects[0].DaysLeft != c.Balance.ShopPromoDays || promo.Effects[0].StartsDay != s.Day+1 {
		t.Error("宣传应只在次日生效一天，第三天恢复")
	}

	// 扩编阶梯：4→5→6→7→8（500 / 1000 / 2000 / 5000），满级后不可再买。
	for want := c.Balance.ShopStaffCapStart; want < c.Balance.ShopStaffCapStart+int32(len(c.Balance.ShopStaffPrices)); want++ {
		if s.StaffCapLive != want {
			t.Fatalf("当前上限 = %d, want %d", s.StaffCapLive, want)
		}
		price := shopStaffPrice(&s, c)
		if price <= 0 {
			t.Fatalf("上限 %d 应有扩编价格", want)
		}
		out := mustDo(t, c, s, Action{Type: ActShopBuy, ShopItem: shopStaff})
		if out.StaffCapLive != want+1 || out.Gold != s.Gold-price {
			t.Errorf("扩编 %d→%d 失败：cap=%d gold=%.2f", want, want+1, out.StaffCapLive, out.Gold)
		}
		s = out
	}
	if shopStaffPrice(&s, c) != 0 || CanDo(&s, Action{Type: ActShopBuy, ShopItem: shopStaff}, c).OK() {
		t.Error("满级后不应再可扩编")
	}
	if s.StaffCapLive != 8 {
		t.Errorf("满级上限 = %d, want 8", s.StaffCapLive)
	}
	if CanDo(&s, Action{Type: ActShopBuy, ShopItem: 99}, c).OK() {
		t.Error("不存在的商品应被拒绝")
	}
}
