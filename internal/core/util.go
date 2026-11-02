package core

import (
	"cmp"
	"maps"
	"slices"
)

// 通用工具：sortedKeys（D-5）、配置查找、截断。

// sortedKeys 返回 m 的键（升序）。internal/core 禁止 range 遍历 map，需要遍历时一律先用它（D-5）。
func sortedKeys[K cmp.Ordered, V any](m map[K]V) []K {
	keys := slices.Collect(maps.Keys(m))
	slices.SortStableFunc(keys, cmp.Compare[K])
	return keys
}

func findBreed(c *Config, id Breed) (*BreedDef, bool) {
	for i := range c.Breeds {
		if c.Breeds[i].ID == id {
			return &c.Breeds[i], true
		}
	}
	return nil, false
}

func findTrait(c *Config, id Trait) (*TraitDef, bool) {
	for i := range c.Traits {
		if c.Traits[i].ID == id {
			return &c.Traits[i], true
		}
	}
	return nil, false
}

func findDrink(c *Config, id Drink) (*DrinkDef, bool) {
	for i := range c.Drinks {
		if c.Drinks[i].ID == id {
			return &c.Drinks[i], true
		}
	}
	return nil, false
}

// clampI32 把 v 截断到 [lo, hi]。
func clampI32(v, lo, hi int32) int32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func clampF64(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// unlockedDrinks 返回当前已解锁的饮品（按 AllDrinks 顺序，3.4）：
// unlockWeek ≤ 当前周；扩店后（shopLevel > 1）再加 balance.expandUnlockDrinks。
func unlockedDrinks(s *GameState, c *Config) []Drink {
	var out []Drink
	for _, d := range AllDrinks {
		def, ok := findDrink(c, d)
		if !ok {
			continue
		}
		if def.UnlockWeek != nil && *def.UnlockWeek <= s.Week {
			out = append(out, d)
			continue
		}
		if s.ShopLevel > 1 && slices.Contains(c.Balance.ExpandUnlockDrinks, d) {
			out = append(out, d)
		}
	}
	return out
}

// dogKnows 报告狗会不会做 d。
func dogKnows(d *Dog, drink Drink) bool {
	return slices.Contains(d.Drinks, drink)
}
