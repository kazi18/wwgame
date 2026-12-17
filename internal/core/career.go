package core

// v2.8 成长系统：每款咖啡（按各自 coffee ID）单独记录生涯杯数与成长星级。
// 只在正式流程支路（CareerEnabled）生效，默认路径的 Dog.Cups / Stars 与 starForCups 不变。

const careerMinStar = 1

// careerIDs 返回一只狗会做的咖啡 ID（经典 6 款 + 扩展技能，按配置顺序，≤ careerSkillCap）。
func careerIDs(d *Dog, c *Config) []string {
	ids := make([]string, 0, int(c.Balance.CareerSkillCap))
	for _, base := range d.Drinks {
		ids = append(ids, string(base))
	}
	for i := range d.CoffeeSkills {
		ids = append(ids, d.CoffeeSkills[i].ID)
	}
	if int32(len(ids)) > c.Balance.CareerSkillCap {
		ids = ids[:c.Balance.CareerSkillCap]
	}
	return ids
}

func careerEntry(d *Dog, id string) *CareerCup {
	for i := range d.Career {
		if d.Career[i].ID == id {
			return &d.Career[i]
		}
	}
	return nil
}

// careerStar 返回成长星级；没有生涯记录时回退到经典星级 / CoffeeSkill.Star。
func careerStar(d *Dog, id string, c *Config) int32 {
	if c.Balance.CareerEnabled {
		if e := careerEntry(d, id); e != nil {
			return e.Star
		}
	}
	if def, ok := findCoffee(c, id); ok && def.Base == Drink(id) {
		if i := DrinkIndex(def.Base); i >= 0 {
			return d.Stars[i]
		}
	}
	return coffeeSkill(d, id)
}

// careerInit 为正式流程的每只狗补齐生涯记录（幂等、不消耗 rng）。
func careerInit(s *GameState, c *Config) {
	if !c.Balance.CareerEnabled {
		return
	}
	for i := range s.Dogs {
		d := &s.Dogs[i]
		for _, id := range careerIDs(d, c) {
			if careerEntry(d, id) != nil {
				continue
			}
			star := careerStar(d, id, c)
			if star < careerMinStar {
				star = careerMinStar
			}
			d.Career = append(d.Career, CareerCup{ID: id, Star: star})
		}
	}
}

// careerAddCup 累加生涯杯数与当前级累计；达到阈值升星并把超出部分带入下一级。
func careerAddCup(d *Dog, id string, c *Config) {
	if !c.Balance.CareerEnabled {
		return
	}
	e := careerEntry(d, id)
	if e == nil {
		return
	}
	e.CareerCups++
	e.LevelCups++
	for e.Star < c.Balance.CareerMaxStar {
		idx := int(e.Star - careerMinStar)
		if idx < 0 || idx >= len(c.Balance.CareerStarCups) {
			break
		}
		need := c.Balance.CareerStarCups[idx]
		if e.LevelCups < need {
			break
		}
		e.LevelCups -= need
		e.Star++
		// 同步扩展咖啡技能星级；经典 6 款的 Stars 数组保持默认路径不变。
		for i := range d.CoffeeSkills {
			if d.CoffeeSkills[i].ID == id {
				d.CoffeeSkills[i].Star = e.Star
			}
		}
	}
}

// settleCareer 在打烊时按最终 Timeline 结算成长（不消耗 rng，避免 serve 覆盖重复计数）。
func settleCareer(s *GameState, c *Config) {
	if !c.Balance.CareerEnabled {
		return
	}
	careerInit(s, c)
	for i := range s.Today.Timeline {
		sale := &s.Today.Timeline[i]
		if sale.Lost != "" || sale.DogID == 0 {
			continue
		}
		d := findDogPtr(s, sale.DogID)
		if d == nil {
			continue
		}
		id := sale.CoffeeID
		if id == "" {
			id = string(sale.Drink)
		}
		if careerEntry(d, id) == nil {
			continue
		}
		careerAddCup(d, id, c)
	}
}

// CareerRows 是员工详情弹窗用的生涯信息（app 层只读）。
type CareerRow struct {
	ID         string
	CareerCups int32
	LevelCups  int32
	Star       int32
	NeedCups   int32
}

// CareerRows 返回一只狗的成长记录（按 Career 顺序）。
func CareerRows(d *Dog, c *Config) []CareerRow {
	out := make([]CareerRow, 0, len(d.Career))
	for i := range d.Career {
		e := &d.Career[i]
		need := int32(0)
		idx := int(e.Star - careerMinStar)
		if idx >= 0 && idx < len(c.Balance.CareerStarCups) {
			need = c.Balance.CareerStarCups[idx]
		}
		out = append(out, CareerRow{
			ID: e.ID, CareerCups: e.CareerCups, LevelCups: e.LevelCups,
			Star: e.Star, NeedCups: need,
		})
	}
	return out
}

// careerCoffeeScore 用 5 星数组评分（正式流程），结构与 3 星版一致。
func careerCoffeeScore(s *GameState, idx int, d *Dog, si int, c *Config) float64 {
	b := &c.Balance
	if si < 0 {
		si = 0
	}
	if si >= len(b.CareerScoreByStar) {
		si = len(b.CareerScoreByStar) - 1
	}
	if si < 0 || len(b.CareerRuinChanceByStar) == 0 {
		return b.CoffeeNormalMin
	}
	base := b.CareerScoreByStar[si]
	ruin := b.CareerRuinChanceByStar[si]
	if si >= len(b.CareerRuinChanceByStar) {
		ruin = b.CareerRuinChanceByStar[len(b.CareerRuinChanceByStar)-1]
	}
	roll := reviewHash(s, idx, d.ID, 0)
	score := base
	if roll < ruin {
		score -= b.CoffeeRuinPenalty
	} else {
		score += (reviewHash(s, idx, d.ID, saltJitter) - coffeeJitterMid) * b.CoffeeJitter
	}
	if score > coffeeScoreMax {
		score = coffeeScoreMax
	}
	floor := b.CoffeeNormalMin
	if si < len(b.CareerFloorByStar) {
		floor = b.CareerFloorByStar[si]
	}
	if score < floor {
		score = floor
	}
	score = loyaltyPenalty(s, d, score, c)
	if score < coffeeScoreMin {
		score = coffeeScoreMin
	}
	return score
}

// careerIndexForSale 返回成长评分数组的星级下标（菜单咖啡 ID 优先）。
func careerIndexForSale(d *Dog, sale *Sale, c *Config) int {
	id := sale.CoffeeID
	if id == "" {
		id = string(sale.Drink)
	}
	return int(careerStar(d, id, c)) - careerMinStar
}
