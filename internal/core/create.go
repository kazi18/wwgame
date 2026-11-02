package core

import (
	"slices"
	"strconv"
)

// 开局（spec 3.13）与狗 / 面试者生成（3.8、3.9）。
//
// 随机数抽取顺序固定（ASSUMPTIONS A61），改动会改变同一种子的结果：
//   开局狗：品种 → [金毛判定] → 性格 → 名字
//   每位面试者：人数（每周一次）→ 品种 → [金毛判定] → 性格 → 名字 → 技能数 → 选饮品 → 逐款星级 → 线索 → 到达日

// CreateGame 开局：第 1 周第 1 天早晨（3.2、3.13）。
func CreateGame(seed uint32, c *Config) GameState {
	b := &c.Balance
	s := GameState{
		Seed:          seed,
		RngState:      seed,
		NextDogID:     1,
		NextVisitorID: 1,
		Phase:         PhaseMorning,
		Day:           1,
		Week:          1,
		Gold:          b.StartGold,
		ShopLevel:     1,
		Dogs:          []Dog{},
		Cards:         []Card{},
		Applicants:    []Applicant{},
		Visitors:      []Visitor{},
		BreedM:        map[Breed]BreedNews{},
		Tension:       b.TensionStart, // 第 1 天不执行早晨第 ③ 步（A62）
		Effects:       []Effect{},
		Cooldowns:     map[string]int32{},
		Today:         DayReport{Day: 1},
		Newspaper:     []NewsItem{},
		History:       []WeekReport{},
		Flags:         map[string]int32{},
		SeenTells:     []string{},
		UsedNames:     []string{},
	}
	for _, br := range c.Breeds {
		s.BreedM[br.ID] = BreedNews{M: 1}
	}
	r := Rng{State: s.RngState}

	for i := int32(0); i < b.StartDogCount; i++ {
		d := newDog(&s, &r, c)
		d.Drinks = nil
		for _, drink := range AllDrinks {
			if slices.Contains(b.StartDrinks, drink) {
				d.Drinks = append(d.Drinks, drink)
				d.Stars[DrinkIndex(drink)] = b.StartStar
			}
		}
		applyStarBonus(&d, c)
		d.HiredWeek = s.Week
		d.StartsDay = s.Day
		d.OnShift = true
		d.ContractWage = expectedWage(&s, &d, 0, c) // A42
		s.Dogs = append(s.Dogs, d)
	}

	generateApplicants(&s, &r, s.Week, b.FirstWeekArrivalDayMin, c)
	s.RngState = r.State
	return s
}

// newDog 抽品种、性格、名字，分配 id；技能为空。心情 / 忠诚为开局值，其余为未入职状态（A65）。
func newDog(s *GameState, r *Rng, c *Config) Dog {
	b := &c.Balance
	d := Dog{
		ID:            s.NextDogID,
		Mood:          b.StartMood,
		Loyalty:       b.StartLoyalty,
		Drinks:        []Drink{},
		ComplaintsLog: []int32{},
		AttrMods:      []Mod{},
		SpeedMods:     []Mod{},
	}
	s.NextDogID++
	d.Breed = pickBreed(s, r, c)
	d.Trait = pickTrait(d.Breed, r, c)
	if t, ok := findTrait(c, d.Trait); ok {
		d.Shown = t.Shown
	}
	d.Name = pickName(s, r, c)
	return d
}

// pickBreed：按当前人气 p = p0 × m 加权（3.8）。
func pickBreed(s *GameState, r *Rng, c *Config) Breed {
	w := make([]float64, len(c.Breeds))
	for i, br := range c.Breeds {
		w[i] = br.P0 * breedM(s, br.ID)
	}
	if i := r.WeightedPick(w); i >= 0 {
		return c.Breeds[i].ID
	}
	if len(c.Breeds) > 0 {
		return c.Breeds[0].ID
	}
	return ""
}

// pickTrait：品种 eqHighChance > 0 时先以该概率直接定为高情商（金毛 50%），否则 5 种等概率（3.8）。
func pickTrait(breed Breed, r *Rng, c *Config) Trait {
	if def, ok := findBreed(c, breed); ok && def.Perk.EqHighChance > 0 && r.Chance(def.Perk.EqHighChance) {
		return TraitEqHigh
	}
	if len(c.Traits) == 0 {
		return ""
	}
	return c.Traits[r.NextInt(len(c.Traits))].ID
}

// pickName：从名字池中等概率抽一个本局没用过的名字；池子用完时随机取一个名字，
// 追加从 nameSuffixStart 起最小的、不重名的序号（A11、A71）。记入 UsedNames。
func pickName(s *GameState, r *Rng, c *Config) string {
	used := make(map[string]bool, len(s.UsedNames))
	for _, n := range s.UsedNames {
		used[n] = true
	}
	var free []string
	for _, n := range c.Names {
		if !used[n] {
			free = append(free, n)
		}
	}
	name := ""
	switch {
	case len(free) > 0:
		name = free[r.NextInt(len(free))]
	case len(c.Names) > 0:
		base := c.Names[r.NextInt(len(c.Names))]
		for k := c.Balance.NameSuffixStart; ; k++ {
			if cand := base + strconv.Itoa(int(k)); !used[cand] {
				name = cand
				break
			}
		}
	}
	if name != "" {
		s.UsedNames = append(s.UsedNames, name)
	}
	return name
}

// applyStarBonus：品种特点的初始星级加成（泰迪的拿铁、卡布奇诺 +1，上限 maxStar），只加会做的饮品。
func applyStarBonus(d *Dog, c *Config) {
	def, ok := findBreed(c, d.Breed)
	if !ok {
		return
	}
	for _, drink := range d.Drinks {
		if bonus, ok := def.Perk.StarBonus[drink]; ok {
			i := DrinkIndex(drink)
			d.Stars[i] = clampI32(d.Stars[i]+bonus, 1, c.Balance.MaxStar)
		}
	}
}

// generateApplicants 生成第 week 周的面试者（3.8）：人数 applicantsMin–applicantsMax 等概率；
// 到达日在该周第 minDay–arrivalDayMax 天，同一天最多 maxApplicantsPerDay 位（A63）。
// CreateGame 与周结算第 8 步共用。直接修改 s。
func generateApplicants(s *GameState, r *Rng, week, minDay int32, c *Config) {
	b := &c.Balance
	n := r.IntRange(b.ApplicantsMin, b.ApplicantsMax)
	perDay := map[int32]int32{}
	unlocked := unlockedDrinksAt(s, week, c)
	for i := int32(0); i < n; i++ {
		d := newDog(s, r, c)
		d.Drinks = pickSkills(r, unlocked, c)
		for _, drink := range d.Drinks {
			d.Stars[DrinkIndex(drink)] = pickStar(r, c)
		}
		applyStarBonus(&d, c)
		tell := pickTell(d.Trait, r, c)
		day, ok := pickArrivalDay(r, perDay, minDay, b.ArrivalDayMax, b.MaxApplicantsPerDay)
		if !ok {
			continue
		}
		perDay[day]++
		s.Applicants = append(s.Applicants, Applicant{
			Dog:        d,
			ArrivalDay: (week-1)*b.DaysPerWeek + day,
			Tell:       tell,
		})
	}
}

// unlockedDrinksAt 返回第 week 周已解锁的饮品（周结算第 8 步生成的是下一周的面试者）。
func unlockedDrinksAt(s *GameState, week int32, c *Config) []Drink {
	tmp := GameState{Week: week, ShopLevel: s.ShopLevel}
	return unlockedDrinks(&tmp, c)
}

// pickSkills：从已解锁饮品中不重复抽 skillCountMin–skillCountMax 款（超过已解锁款数时取全部，A63），
// 部分 Fisher–Yates 洗牌；结果按 AllDrinks 顺序。
func pickSkills(r *Rng, unlocked []Drink, c *Config) []Drink {
	b := &c.Balance
	k := int(r.IntRange(b.SkillCountMin, b.SkillCountMax))
	pool := slices.Clone(unlocked)
	if k > len(pool) {
		k = len(pool)
	}
	for i := 0; i < k; i++ {
		j := i + r.NextInt(len(pool)-i)
		pool[i], pool[j] = pool[j], pool[i]
	}
	chosen := pool[:k]
	out := []Drink{}
	for _, d := range AllDrinks {
		if slices.Contains(chosen, d) {
			out = append(out, d)
		}
	}
	return out
}

// pickStar：1★ / 2★ / 3★ 按 balance.starChances 加权（70% / 25% / 5%）。
func pickStar(r *Rng, c *Config) int32 {
	if i := r.WeightedPick(c.Balance.StarChances); i >= 0 {
		return int32(i) + 1
	}
	return 1
}

// pickTell（3.9）：阴险 / 玻璃心以 tellTrue 露出 1 条本性格线索；其他性格以 tellFalse 露出 1 条误导线索
// （以 tellFalseSlyShare 选阴险线索，否则玻璃心）。同性格的线索等概率。没有线索返回 ""。
func pickTell(trait Trait, r *Rng, c *Config) string {
	b := &c.Balance
	var from Trait
	switch trait {
	case TraitSly, TraitFragile:
		if !r.Chance(b.TellTrue) {
			return ""
		}
		from = trait
	default:
		if !r.Chance(b.TellFalse) {
			return ""
		}
		from = TraitFragile
		if r.Chance(b.TellFalseSlyShare) {
			from = TraitSly
		}
	}
	var ids []string
	for _, t := range c.Tells {
		if t.Trait == from {
			ids = append(ids, t.ID)
		}
	}
	if len(ids) == 0 {
		return ""
	}
	return ids[r.NextInt(len(ids))]
}

// pickArrivalDay：在 [minDay, maxDay] 中还没满 perDayMax 位的日子里等概率抽一天（周内第几天）。
func pickArrivalDay(r *Rng, perDay map[int32]int32, minDay, maxDay, perDayMax int32) (int32, bool) {
	var days []int32
	for d := minDay; d <= maxDay; d++ {
		if perDay[d] < perDayMax {
			days = append(days, d)
		}
	}
	if len(days) == 0 {
		return 0, false
	}
	return days[r.NextInt(len(days))], true
}
