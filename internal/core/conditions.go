package core

import "slices"

// 事件条件（spec 3.12）：只支持下面 7 个键，全部为"与"。未知键在运行时视为不满足，由 ValidateConfig 报错（#20）。

const (
	CondWeekGte         = "weekGte"
	CondWeekLte         = "weekLte"
	CondAnyDogLoyaltyLt = "anyDogLoyaltyLt"
	CondHasDrink        = "hasDrink"
	CondFlag            = "flag"
	CondNotFlag         = "notFlag"
	CondMinStaff        = "minStaff"
)

// ConditionKeys 是允许的 condition 键（ValidateConfig 用）。
func ConditionKeys() []string {
	return []string{CondWeekGte, CondWeekLte, CondAnyDogLoyaltyLt, CondHasDrink, CondFlag, CondNotFlag, CondMinStaff}
}

// conditionHolds：每个键都满足才返回 true（遍历先 sortedKeys，D-5）。值类型不对视为不满足。
func conditionHolds(s *GameState, cond Condition, c *Config) bool {
	for _, k := range sortedKeys(cond) {
		if !condKeyHolds(s, k, cond[k], c) {
			return false
		}
	}
	return true
}

func condKeyHolds(s *GameState, key string, v any, c *Config) bool {
	switch key {
	case CondWeekGte, CondWeekLte, CondAnyDogLoyaltyLt, CondMinStaff:
		n, ok := v.(float64)
		if !ok {
			return false
		}
		switch key {
		case CondWeekGte:
			return float64(s.Week) >= n
		case CondWeekLte:
			return float64(s.Week) <= n
		case CondMinStaff:
			return float64(len(s.Dogs)) >= n
		}
		return slices.ContainsFunc(s.Dogs, func(d Dog) bool { return float64(d.Loyalty) < n })
	case CondHasDrink, CondFlag, CondNotFlag:
		str, ok := v.(string)
		if !ok {
			return false
		}
		switch key {
		case CondHasDrink: // 已解锁（A120）
			return slices.Contains(unlockedDrinks(s, c), Drink(str))
		case CondFlag:
			return s.Flags[str] != 0
		}
		return s.Flags[str] == 0
	}
	return false
}

// conditionKeyType：key 的值应为 number（true）还是 string（false）；未知键 ok = false。
func conditionKeyType(key string) (number, ok bool) {
	switch key {
	case CondWeekGte, CondWeekLte, CondAnyDogLoyaltyLt, CondMinStaff:
		return true, true
	case CondHasDrink, CondFlag, CondNotFlag:
		return false, true
	}
	return false, false
}
