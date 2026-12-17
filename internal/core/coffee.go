package core

// v2.7 菜单咖啡 / 季节 / 稀有度派生（只在正式玩家流程支路生效，默认路径逐位不变）。

import "slices"

const (
	coffeeMinTier = 1
	coffeeMaxTier = 5
	coffeeTierNum = 5
)

// MenuEntry 是菜单弹窗的一行（app 层只读）。
type MenuEntry struct {
	ID       string
	NameKey  string
	Price    float64
	Tier     int32
	Selected bool
	CanServe bool
	Unlocked bool
}

// findCoffee 按 ID 查菜单咖啡定义。
func findCoffee(c *Config, id string) (*CoffeeDef, bool) {
	for i := range c.Coffees {
		if c.Coffees[i].ID == id {
			return &c.Coffees[i], true
		}
	}
	return nil, false
}

func coffeeSkill(d *Dog, id string) int32 {
	for i := range d.CoffeeSkills {
		if d.CoffeeSkills[i].ID == id {
			return d.CoffeeSkills[i].Star
		}
	}
	return 0
}

// coffeeStarForDog 返回某只狗对菜单咖啡的星级；经典 6 款回退到 Stars[base]。
func coffeeStarForDog(d *Dog, id string, c *Config) int32 {
	if c.Balance.CareerEnabled {
		if st := careerStar(d, id, c); st > 0 {
			return st
		}
	}
	def, ok := findCoffee(c, id)
	if !ok {
		return 0
	}
	if def.Base == Drink(def.ID) {
		if i := DrinkIndex(def.Base); i >= 0 {
			return d.Stars[i]
		}
		return 0
	}
	if star := coffeeSkill(d, id); star > 0 {
		return star
	}
	return 0
}

func menuCanServe(s *GameState, id string, c *Config) bool {
	def, ok := findCoffee(c, id)
	if !ok {
		return false
	}
	for i := range s.Dogs {
		if coffeeStarForDog(&s.Dogs[i], id, c) > 0 {
			return true
		}
	}
	_ = def
	return false
}

// MenuCandidates 返回当前可上架 / 已上架的菜单候选（按 config/coffees.json 顺序）。
func MenuCandidates(s *GameState, c *Config) []MenuEntry {
	if !c.Balance.MenuEnabled {
		return nil
	}
	out := make([]MenuEntry, 0, len(c.Coffees))
	for i := range c.Coffees {
		d := &c.Coffees[i]
		can := menuCanServe(s, d.ID, c)
		if !can && !slices.Contains(s.Menu, d.ID) {
			continue
		}
		out = append(out, MenuEntry{
			ID: d.ID, NameKey: d.NameKey, Price: d.Price, Tier: d.Tier,
			Selected: slices.Contains(s.Menu, d.ID), CanServe: can,
			Unlocked: d.UnlockWeek <= s.Week,
		})
	}
	return out
}

// seasonForWeek 返回该周所属季节。
func seasonForWeek(week int32, c *Config) *SeasonDef {
	for i := range c.Seasons {
		s := &c.Seasons[i]
		if week >= s.WeekStart && week <= s.WeekEnd {
			return s
		}
	}
	return nil
}

// SeasonForWeek 供 app 层展示季节名（纯派生）。
func SeasonForWeek(week int32, c *Config) *SeasonDef { return seasonForWeek(week, c) }

func coffeeHot(def *CoffeeDef, season *SeasonDef) bool {
	if season == nil {
		return false
	}
	for _, tag := range def.SeasonTags {
		if slices.Contains(season.HotTags, tag) {
			return true
		}
	}
	return false
}

// seasonMenuTraffic 只在菜单里有本季热门咖啡时给客流加成。
func seasonMenuTraffic(s *GameState, c *Config) float64 {
	if !c.Balance.MenuEnabled {
		return 1
	}
	season := seasonForWeek(s.Week, c)
	if season == nil {
		return 1
	}
	for _, id := range s.Menu {
		if def, ok := findCoffee(c, id); ok && coffeeHot(def, season) {
			return season.TrafficMul
		}
	}
	return 1
}

func coffeeDemandMul(def *CoffeeDef, season *SeasonDef) float64 {
	if coffeeHot(def, season) && season != nil {
		return season.DemandMul
	}
	return 1
}

// businessMenu 返回营业时的点单键：默认路径是 6 款经典饮品，正式流程是菜单咖啡 ID。
func businessMenu(s *GameState, c *Config) []Drink {
	if !c.Balance.MenuEnabled {
		return unlockedDrinks(s, c)
	}
	out := make([]Drink, 0, len(s.Menu))
	for _, id := range s.Menu {
		def, ok := findCoffee(c, id)
		if !ok || def.UnlockWeek > s.Week || !menuCanServe(s, id, c) {
			continue
		}
		out = append(out, Drink(id))
	}
	return out
}

func businessKey(key Drink, c *Config) (*CoffeeDef, bool) {
	if !c.Balance.MenuEnabled {
		return nil, false
	}
	return findCoffee(c, string(key))
}

// businessWeight 计算点单权重：正式流程按咖啡稀有度 + 季节热度，默认路径保持原公式。
func businessWeight(s *GameState, key Drink, c *Config) float64 {
	if def, ok := businessKey(key, c); ok {
		season := seasonForWeek(s.Week, c)
		return def.OrderWeight * coffeeDemandMul(def, season) *
			effectsMul(s, effDemandMul, def.Base, c)
	}
	if def, ok := findDrink(c, key); ok {
		return drinkOrderWeight(def, key, &c.Balance) * effectsMul(s, effDemandMul, key, c)
	}
	return 0
}

func businessBase(key Drink, c *Config) Drink {
	if def, ok := businessKey(key, c); ok {
		return def.Base
	}
	return key
}

func businessCoffeeID(key Drink, c *Config) string {
	if _, ok := businessKey(key, c); ok {
		return string(key)
	}
	return ""
}

func businessAble(d *Dog, key Drink, c *Config) bool {
	if def, ok := businessKey(key, c); ok {
		return coffeeStarForDog(d, def.ID, c) > 0
	}
	return dogKnows(d, key)
}

func businessServeTime(s *GameState, d *Dog, key Drink, c *Config) float64 {
	def, ok := businessKey(key, c)
	if !ok {
		return serveTime(s, d, key, c)
	}
	star := coffeeStarForDog(d, def.ID, c)
	if star <= 0 {
		return 0
	}
	mul := speedMul(s, d, def.Base, c)
	if mul <= 0 {
		return 0
	}
	t := def.BaseTime * (1 - c.Balance.ServeStarStep*float64(star-1)) / mul
	if c.Balance.FatigueEnabled && d.Fatigue >= c.Balance.FatigueWarn {
		t *= c.Balance.FatigueSlowMul
	}
	return t
}

func businessPrice(d *Dog, key Drink, c *Config) float64 {
	if def, ok := businessKey(key, c); ok {
		return def.Price * priceMul(d, def.Base, c)
	}
	if def, ok := findDrink(c, key); ok {
		return def.Price * priceMul(d, key, c)
	}
	return 0
}

func businessCost(s *GameState, key Drink, c *Config) float64 {
	if def, ok := businessKey(key, c); ok {
		return def.Cost * effectsMul(s, effCostMul, def.Base, c)
	}
	if def, ok := findDrink(c, key); ok {
		return def.Cost * effectsMul(s, effCostMul, key, c)
	}
	return 0
}

// saleBasePrice / saleCost 供 serve / 认出回退使用；默认路径与 3.6 一致。
func saleBasePrice(sale *Sale, c *Config) float64 {
	if sale.CoffeeID != "" {
		if def, ok := findCoffee(c, sale.CoffeeID); ok {
			return def.Price
		}
	}
	if def, ok := findDrink(c, sale.Drink); ok {
		return def.Price
	}
	return 0
}

func saleCost(s *GameState, sale *Sale, c *Config) float64 {
	if sale.CoffeeID != "" {
		if def, ok := findCoffee(c, sale.CoffeeID); ok {
			return def.Cost * effectsMul(s, effCostMul, def.Base, c)
		}
	}
	return businessCost(s, sale.Drink, c)
}

// serveStar 返回当单出品星级（正式流程用咖啡技能，默认路径用 6 款数组）。
func serveStar(d *Dog, sale *Sale, c *Config) int32 {
	if sale.CoffeeID != "" {
		return coffeeStarForDog(d, sale.CoffeeID, c)
	}
	if i := DrinkIndex(sale.Drink); i >= 0 {
		return d.Stars[i]
	}
	return 0
}

// menuValidate 在正式流程的早晨清掉没有员工会做 / 未解锁的菜单项。
func menuValidate(s *GameState, c *Config) {
	if !c.Balance.MenuEnabled {
		return
	}
	kept := s.Menu[:0:0]
	for _, id := range s.Menu {
		def, ok := findCoffee(c, id)
		if ok && def.UnlockWeek <= s.Week && menuCanServe(s, id, c) {
			kept = append(kept, id)
		}
	}
	s.Menu = kept
	careerInit(s, c)
	if len(s.Menu) == 0 {
		menuInit(s, c) // 员工变动后自动补默认菜单，避免空菜单卡住开店
	}
}

// pickCoffeeSkills 按 skillWeight 加权抽 2–4 款扩展咖啡技能：tier 越高权重越小，
// 因此「越高级的咖啡，会做的狗狗越稀有」。只在正式流程的 newApplicant 里消耗 rng。
func pickCoffeeSkills(s *GameState, r *Rng, c *Config, d *Dog) []CoffeeSkill {
	type cand struct {
		id     string
		weight float64
	}
	pool := make([]cand, 0, len(c.Coffees))
	weights := make([]float64, 0, len(c.Coffees))
	for i := range c.Coffees {
		def := &c.Coffees[i]
		if def.UnlockWeek > s.Week || def.Base == Drink(def.ID) {
			continue
		}
		pool = append(pool, cand{id: def.ID, weight: def.SkillWeight})
		weights = append(weights, def.SkillWeight)
	}
	k := int(r.IntRange(c.Balance.CareerSkillMin, c.Balance.CareerSkillMax))
	room := int(c.Balance.CareerSkillCap) - len(d.Drinks)
	if k > room {
		k = room
	}
	if k < 0 {
		k = 0
	}
	if k > len(pool) {
		k = len(pool)
	}
	out := make([]CoffeeSkill, 0, k)
	for i := 0; i < k; i++ {
		pick := r.WeightedPick(weights)
		if pick < 0 {
			break
		}
		star := int32(1) + int32(r.NextInt(int(c.Balance.MaxStar)))
		out = append(out, CoffeeSkill{ID: pool[pick].id, Star: star})
		weights[pick] = 0
	}
	slices.SortStableFunc(out, func(a, b CoffeeSkill) int {
		for i := range c.Coffees {
			if c.Coffees[i].ID == a.ID {
				return -1
			}
			if c.Coffees[i].ID == b.ID {
				return 1
			}
		}
		return 0
	})
	return out
}

// menuInit 用当前员工会做的咖啡填充默认菜单（不消耗 rng，只在正式流程调用）。
func menuInit(s *GameState, c *Config) {
	if !c.Balance.MenuEnabled || len(s.Menu) > 0 {
		return
	}
	for i := range c.Coffees {
		d := &c.Coffees[i]
		if int32(len(s.Menu)) >= c.Balance.MenuCap {
			break
		}
		if d.UnlockWeek <= s.Week && menuCanServe(s, d.ID, c) {
			s.Menu = append(s.Menu, d.ID)
		}
	}
}
