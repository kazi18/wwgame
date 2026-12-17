package core

// S10-B 口碑经济（spec 3.8.2、A214–A217、A227 起）：咖啡好喝程度评分 / 小费与退款 /
// 好评差评 / 声望 / 老王商店。全部只在正式玩家流程支路生效
// （ReputationEnabled 由 app.Init 覆盖，或新 Action）；默认路径（AdvanceDay 全选默认、
// 验收、Excel 对账、B-3）不触发，算法、数值与 RNG 顺序逐位不变。

const (
	// 咖啡分数 5 档：0 完美 / 1 好喝 / 2 普通 / 3 差劲 / 4 糟糕（用户定义）。
	gradePerfect  = 0
	gradeGood     = 1
	gradeNormal   = 2
	gradePoor     = 3
	gradeTerrible = 4

	reviewGood = 1
	reviewBad  = 2

	guestPicky = "picky"
	// GoodReviewNewsID / BadReviewNewsID 供 app 层把晨报 ID 映射到 lines.json 标题。
	GoodReviewNewsID = "EVT_GOOD_REVIEW"
	BadReviewNewsID  = "EVT_BAD_REVIEW"

	goodReviewNewsID = GoodReviewNewsID
	badReviewNewsID  = BadReviewNewsID

	shopPromo = 0
	shopStaff = 1

	reviewHashMulA   = 2654435761
	reviewHashMulB   = 2246822519
	reviewHashMulC   = 3266489917
	reviewHashShiftA = 16
	reviewHashShiftB = 13
	reviewHashUnit   = 65536
	coffeeScoreMax   = 100
	coffeeScoreMin   = 0
	coffeeJitterMid  = 0.5
	saltJitter       = 1
	saltReview       = 2
)

// reviewHash 是 seed / day / orderIndex / dogID 的固定整数哈希，不消耗 rng()（A215）。
func reviewHash(s *GameState, idx int, dogID uint32, salt uint32) float64 {
	h := uint32(s.Seed) ^ uint32(s.Day)*reviewHashMulA ^
		uint32(idx)*reviewHashMulB ^ dogID*reviewHashMulC ^ salt
	h ^= h >> reviewHashShiftA
	h *= reviewHashMulB
	h ^= h >> reviewHashShiftB
	return float64(h%reviewHashUnit) / reviewHashUnit
}

// coffeeScore 按该狗对点单饮品的星级取基础分，再按"搞砸概率"抽一次确定性随机值：
// 擅长（3★）搞砸概率最低，1★ 最高；未搞砸时只做小范围浮动（A227）。
func coffeeScore(s *GameState, idx int, d *Dog, drink Drink, c *Config) float64 {
	return coffeeScoreByIndex(s, idx, d, int(d.Stars[DrinkIndex(drink)])-1, c)
}

// coffeeScoreForSale 在正式菜单流程用咖啡技能星级评分，默认路径仍走 6 款数组。
func coffeeScoreForSale(s *GameState, idx int, d *Dog, sale *Sale, c *Config) float64 {
	if c.Balance.CareerEnabled {
		return careerCoffeeScore(s, idx, d, careerIndexForSale(d, sale, c), c)
	}
	if c.Balance.MenuEnabled && sale.CoffeeID != "" {
		return coffeeScoreByIndex(s, idx, d, int(serveStar(d, sale, c))-1, c)
	}
	return coffeeScore(s, idx, d, sale.Drink, c)
}

func coffeeScoreByIndex(s *GameState, idx int, d *Dog, si int, c *Config) float64 {
	b := &c.Balance
	if si < 0 {
		si = 0
	}
	if si >= len(b.CoffeeScoreByStar) {
		si = len(b.CoffeeScoreByStar) - 1
	}
	if si < 0 || len(b.CoffeeRuinChanceByStar) == 0 {
		return b.CoffeeNormalMin
	}
	base := b.CoffeeScoreByStar[si]
	ruin := b.CoffeeRuinChanceByStar[si]
	if si >= len(b.CoffeeRuinChanceByStar) {
		ruin = b.CoffeeRuinChanceByStar[len(b.CoffeeRuinChanceByStar)-1]
	}
	roll := reviewHash(s, idx, d.ID, 0)
	score := base
	if roll < ruin {
		score -= b.CoffeeRuinPenalty
	} else {
		jitter := reviewHash(s, idx, d.ID, saltJitter)
		score += (jitter - coffeeJitterMid) * b.CoffeeJitter
	}
	if score > coffeeScoreMax {
		score = coffeeScoreMax
	}
	// A236：按星级保底（1★ 55、2★ 60、3★ 65…），再夹到 0..100。
	floor := coffeeScoreFloor(si, b)
	if score < floor {
		score = floor
	}
	score = loyaltyPenalty(s, d, score, c)
	if score < coffeeScoreMin {
		score = coffeeScoreMin
	}
	return score
}

// coffeeScoreFloor 返回该星级的保底分；表比星级短时取最后一个，空表取 0。
func coffeeScoreFloor(si int, b *Balance) float64 {
	if len(b.CoffeeScoreFloorByStar) == 0 {
		return coffeeScoreMin
	}
	if si < 0 {
		si = 0
	}
	if si >= len(b.CoffeeScoreFloorByStar) {
		si = len(b.CoffeeScoreFloorByStar) - 1
	}
	return b.CoffeeScoreFloorByStar[si]
}

// coffeeGrade 把 0..100 的分数映射到 5 档（阈值全在配置）。
func coffeeGrade(score float64, c *Config) int {
	b := &c.Balance
	switch {
	case score >= b.CoffeePerfectMin:
		return gradePerfect
	case score >= b.CoffeeGoodMin:
		return gradeGood
	case score >= b.CoffeeNormalMin:
		return gradeNormal
	case score >= b.CoffeeBadMin:
		return gradePoor
	}
	return gradeTerrible
}

func coffeeTipMul(grade int, c *Config) float64 {
	b := &c.Balance
	if grade < 0 || grade >= len(b.CoffeeTipByGrade) {
		return 1
	}
	return b.CoffeeTipByGrade[grade]
}

func coffeeGradeKey(grade int) string {
	switch grade {
	case gradePerfect:
		return "coffee.perfect"
	case gradeGood:
		return "coffee.good"
	case gradeNormal:
		return "coffee.normal"
	case gradePoor:
		return "coffee.poor"
	}
	return "coffee.terrible"
}

func addReputation(s *GameState, delta int32, c *Config) {
	v := s.Reputation + delta
	if v < c.Balance.ReputationMin {
		v = c.Balance.ReputationMin
	}
	if v > c.Balance.ReputationMax {
		v = c.Balance.ReputationMax
	}
	s.Reputation = v
}

// applyCoffeeReview 按分数档处理声望、次日好评/差评与次日客流惩罚：
// 完美 / 好喝按 goodReviewChance 预告好评并涨声望；
// 差劲 + 挑剔客或糟糕档会差评、掉声望、给次日一天期客流惩罚。
func applyCoffeeReview(s *GameState, grade int, guestID string, idx int, c *Config) {
	if !c.Balance.ReputationEnabled {
		return
	}
	switch grade {
	case gradePerfect, gradeGood:
		addReputation(s, c.Balance.ReputationGood, c)
		if reviewHash(s, idx, uint32(grade), saltReview) < c.Balance.GoodReviewChance {
			s.PendingReview = reviewGood
		}
	case gradePoor, gradeTerrible:
		if grade != gradeTerrible && guestID != guestPicky {
			return
		}
		addReputation(s, c.Balance.ReputationBad, c)
		s.PendingReview = reviewBad
		s.Effects = append(s.Effects, Effect{
			Type:      effTrafficMul,
			Value:     c.Balance.ReputationTrafficMul,
			DaysLeft:  c.Balance.ShopPromoDays,
			StartsDay: s.Day + 1,
		})
	}
}

// tickFatigue 在早晨更新每只狗的疲劳值：当天上班（且未请假）累积 fatiguePerDay，
// 当天休息恢复 fatigueRest；默认路径 FatigueEnabled=false，Fatigue 恒 0（A237）。
func tickFatigue(s *GameState, c *Config) {
	if !c.Balance.FatigueEnabled {
		return
	}
	b := &c.Balance
	for i := range s.Dogs {
		d := &s.Dogs[i]
		if d.OnShift && !d.OnLeave {
			d.Fatigue += b.FatiguePerDay
			if d.Fatigue > b.FatigueMax {
				d.Fatigue = b.FatigueMax
			}
		} else {
			d.Fatigue -= b.FatigueRest
			if d.Fatigue < 0 {
				d.Fatigue = 0
			}
		}
		// v2.8：连续高疲劳上班只扣忠诚，不禁止工作；出品变慢保持 3.5 逻辑。
		if b.LoyaltyEnabled {
			if d.OnShift && !d.OnLeave && d.Fatigue >= b.FatigueWarn {
				d.FatigueHighDays++
			} else {
				d.FatigueHighDays = 0
			}
			if d.FatigueHighDays >= b.FatigueLoyaltyStreak {
				addLoyalty(d, b.FatigueLoyaltyLoss, c)
			}
		}
	}
}

// resolveReviewNews 在次日早晨的 buildNewspaper 之后**插到晨报最前**（A243）：
// 「今日事项」栏与晨报弹窗都只显示前 3 条（viewmodel / popNews），放末尾会被挤出可见区。
func resolveReviewNews(s *GameState) {
	var item NewsItem
	switch s.PendingReview {
	case reviewGood:
		item = NewsItem{ID: goodReviewNewsID, Tag: TagInfo}
	case reviewBad:
		item = NewsItem{ID: badReviewNewsID, Tag: TagWarning}
	default:
		s.PendingReview = 0
		return
	}
	s.Newspaper = append([]NewsItem{item}, s.Newspaper...)
	s.PendingReview = 0
}

// ShopStaffPrice 供 app 层商店弹窗显示当前阶梯价格（满级返回 0）。
func ShopStaffPrice(s *GameState, c *Config) float64 { return shopStaffPrice(s, c) }

func shopStaffPrice(s *GameState, c *Config) float64 {
	b := &c.Balance
	idx := int(s.StaffCapLive - b.ShopStaffCapStart)
	if idx < 0 || idx >= len(b.ShopStaffPrices) {
		return 0 // 已满级
	}
	return b.ShopStaffPrices[idx]
}

func shopPrice(s *GameState, item int32, c *Config) float64 {
	switch item {
	case shopPromo:
		return c.Balance.ShopPromoPrice
	case shopStaff:
		return shopStaffPrice(s, c)
	}
	return 0
}

// canBuyShop 校验老王商店的商品与金币；阶段由 phaseAllows 保证。
func canBuyShop(s *GameState, a Action, c *Config) Reason {
	if !c.Balance.ReputationEnabled {
		return reason(ErrBadOption)
	}
	price := shopPrice(s, a.ShopItem, c)
	if price <= 0 || s.Gold < price {
		return reason(ErrBadOption)
	}
	return Reason{}
}

func applyBuyShop(s *GameState, a Action, c *Config) {
	price := shopPrice(s, a.ShopItem, c)
	if price <= 0 {
		return
	}
	s.Gold -= price
	s.Today.EventGold -= price
	switch a.ShopItem {
	case shopPromo:
		// 一次性：次日且仅次日大客流，第三日恢复（Effect.DaysLeft=1、StartsDay=明天）。
		s.Effects = append(s.Effects, Effect{
			Type:      effTrafficMul,
			Value:     c.Balance.ShopPromoMul,
			DaysLeft:  c.Balance.ShopPromoDays,
			StartsDay: s.Day + 1,
		})
	case shopStaff:
		s.StaffCapLive++
	}
}
