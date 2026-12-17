package core

import (
	"slices"
	"strconv"
)

// ValidateConfig（spec 4.4）返回错误列表，空 = 合法。启动时与测试中调用（#20）。
// 4.4 要求的检查：未知 type / condition 键；带 options 却没有 visitor；isDefault 不是恰好 1 个；
// 引用的文本键在 lines.json 中不存在；scripted 名字不在 4 个之内。另加的检查见 ASSUMPTIONS A126。

// ScriptedNames 是允许的 scripted 事件名（3.12）。
func ScriptedNames() []string { return []string{"jailbreak", "union", "romance", "door_shiba"} }

type validator struct {
	c    *Config
	errs []string
}

func (v *validator) add(where, msg string) { v.errs = append(v.errs, where+": "+msg) }

func (v *validator) needKey(where, key string) {
	if key == "" {
		v.add(where, "missing text key")
	} else if _, ok := v.c.Lines[key]; !ok {
		v.add(where, "text key "+key+" not in lines.json")
	}
}

func ValidateConfig(c *Config) []string {
	v := &validator{c: c}
	v.events()
	v.news()
	v.tells()
	v.guests()
	v.balanceExtras()
	v.coffeesAndSeasons()
	v.loyaltyAndCareer()
	return v.errs
}

// loyaltyAndCareer 校验 v2.8 忠诚、涨薪比例与 5 星成长配置。
func (v *validator) loyaltyAndCareer() {
	b := &v.c.Balance
	if len(b.RaisePercentOptions) == 0 {
		v.add("balance.raisePercentOptions", "empty")
	}
	for i, p := range b.RaisePercentOptions {
		key := strconv.Itoa(int(p))
		if _, ok := b.RaiseLoyaltyByPercent[key]; !ok {
			v.add("balance.raiseLoyaltyByPercent", "missing "+key)
		}
		if p <= 0 || (i > 0 && p <= b.RaisePercentOptions[i-1]) {
			v.add("balance.raisePercentOptions", "must be positive and increasing")
		}
	}
	for _, key := range sortedKeys(b.RaiseLoyaltyByPercent) {
		if b.RaiseLoyaltyByPercent[key] < 0 {
			v.add("balance.raiseLoyaltyByPercent["+key+"]", "must be >= 0")
		}
	}
	if b.LoyaltyStayAbove <= b.LoyaltyQuitBelow || b.LoyaltyScoreCritical >= b.LoyaltyScoreLow {
		v.add("balance", "loyalty thresholds must be ordered")
	}
	if b.RaiseRefuseDropChance < 0 || b.RaiseRefuseDropChance > 1 ||
		b.RaiseRefuseLeaveChance < 0 || b.RaiseRefuseLeaveChance > 1 ||
		b.LoyaltyQuitChance < 0 || b.LoyaltyQuitChance > 1 {
		v.add("balance", "loyalty chances must be within 0..1")
	}
	if len(b.CareerStarCups)+1 != int(b.CareerMaxStar) {
		v.add("balance.careerStarCups", "length must be careerMaxStar-1")
	}
	for i, t := range b.CareerStarCups {
		if t <= 0 || (i > 0 && t <= b.CareerStarCups[i-1]) {
			v.add("balance.careerStarCups", "must be positive and increasing")
		}
	}
	for _, arr := range [][]float64{b.CareerScoreByStar, b.CareerRuinChanceByStar, b.CareerFloorByStar} {
		if len(arr) != int(b.CareerMaxStar) {
			v.add("balance.career*ByStar", "length must equal careerMaxStar")
		}
	}
	if b.CareerSkillCap <= 0 || b.CareerSkillMin <= 0 || b.CareerSkillMax > b.CareerSkillCap {
		v.add("balance.careerSkill*", "invalid skill cap / min / max")
	}
}

// balanceExtras 校验正式流程新增的数值配置：点单权重与完美动画阈值。
// coffeesAndSeasons 校验 v2.7 的 50+ 咖啡与四季配置（唯一 ID / 文案 / 单调价格 / 季节覆盖）。
func (v *validator) coffeesAndSeasons() {
	if len(v.c.Coffees) == 0 {
		v.add("coffees", "empty")
	}
	seen := map[string]bool{}
	var minPrice, maxPrice [coffeeMaxTier + 1]float64
	var hasTier [coffeeMaxTier + 1]bool
	for i := range v.c.Coffees {
		d := &v.c.Coffees[i]
		w := "coffees[" + d.ID + "]"
		if d.ID == "" || seen[d.ID] {
			v.add(w, "missing or duplicate id")
		}
		seen[d.ID] = true
		v.needKey(w+".nameKey", d.NameKey)
		if d.Tier < coffeeMinTier || d.Tier > coffeeMaxTier {
			v.add(w, "tier out of range")
		}
		if d.Cost <= 0 || d.Price <= d.Cost {
			v.add(w, "needs 0 < cost < price")
		}
		if d.OrderWeight <= 0 || d.SkillWeight <= 0 || d.BaseTime <= 0 {
			v.add(w, "weights / baseTime must be positive")
		}
		if d.UnlockWeek < coffeeMinTier || d.UnlockWeek > v.c.Balance.TotalWeeks {
			v.add(w, "unlockWeek out of range")
		}
		if _, ok := findDrink(v.c, d.Base); !ok {
			v.add(w, "unknown base "+string(d.Base))
		}
		if d.Tier >= coffeeMinTier && d.Tier <= coffeeMaxTier {
			t := int(d.Tier)
			if !hasTier[t] || d.Price < minPrice[t] {
				minPrice[t] = d.Price
			}
			if !hasTier[t] || d.Price > maxPrice[t] {
				maxPrice[t] = d.Price
			}
			hasTier[t] = true
		}
	}
	for t := coffeeMinTier + 1; t <= coffeeMaxTier; t++ {
		if hasTier[t] && hasTier[t-1] && minPrice[t] <= maxPrice[t-1] {
			v.add("coffees", "higher tier must be more expensive than all lower tiers")
		}
	}
	if len(v.c.Seasons) == 0 {
		v.add("seasons", "empty")
	}
	for i := range v.c.Seasons {
		s := &v.c.Seasons[i]
		w := "seasons[" + s.ID + "]"
		v.needKey(w+".nameKey", s.NameKey)
		if s.WeekStart < coffeeMinTier || s.WeekEnd < s.WeekStart || s.WeekEnd > v.c.Balance.TotalWeeks {
			v.add(w, "week range invalid")
		}
		if s.DemandMul <= 0 || s.TrafficMul <= 0 || len(s.HotTags) == 0 {
			v.add(w, "needs positive multipliers and hotTags")
		}
	}
}

func (v *validator) balanceExtras() {
	b := &v.c.Balance
	if b.LiveOrderWeightsEnabled && len(b.LiveOrderWeights) == 0 {
		v.add("balance.liveOrderWeights", "missing weights")
	}
	for _, d := range sortedKeys(b.LiveOrderWeights) {
		w := "balance.liveOrderWeights[" + string(d) + "]"
		if _, ok := findDrink(v.c, d); !ok {
			v.add(w, "unknown drink "+string(d))
		}
		if b.LiveOrderWeights[d] <= 0 {
			v.add(w, "weight must be positive")
		}
	}
	if b.CoffeePerfectAnimMin < 0 || b.CoffeePerfectAnimMin > coffeeScoreMax {
		v.add("balance.coffeePerfectAnimMin", "must be within 0..100")
	}
	if b.JailbreakSpotFine < 0 {
		v.add("balance.jailbreakSpotFine", "must be >= 0")
	}
}

// guests 校验 v2.3 的客人类型表（spec 3.6.1、guests.json）：
// 文本键存在、权重与 payMul 为正、数组长度等于 maxStar。
func (v *validator) guests() {
	if len(v.c.Guests) == 0 {
		v.add("guests", "empty")
		return
	}
	stars := int(v.c.Balance.MaxStar)
	seen := map[string]bool{}
	for i := range v.c.Guests {
		g := &v.c.Guests[i]
		w := "guests[" + g.ID + "]"
		if g.ID == "" {
			v.add(w, "missing id")
		}
		if seen[g.ID] {
			v.add(w, "duplicate id")
		}
		seen[g.ID] = true
		v.needKey(w, g.NameKey)
		if g.Weight <= 0 {
			v.add(w, "weight must be positive")
		}
		if len(g.PayMulByStar) != stars {
			v.add(w, "payMulByStar length must equal maxStar")
		}
		if len(g.FeedbackKeys) != stars {
			v.add(w, "feedbackKeys length must equal maxStar")
		}
		for j := range g.PayMulByStar {
			if g.PayMulByStar[j] <= 0 {
				v.add(w, "payMul must be positive")
			}
		}
		for _, key := range g.FeedbackKeys {
			v.needKey(w, key)
		}
	}
}

func (v *validator) events() {
	seen := map[string]bool{}
	for _, ev := range v.c.Events {
		w := "events[" + ev.ID + "]"
		if ev.ID == "" {
			v.add(w, "missing id")
		}
		if seen[ev.ID] {
			v.add(w, "duplicate id")
		}
		seen[ev.ID] = true
		if ev.Tag != TagInfo && ev.Tag != TagOpportunity && ev.Tag != TagWarning {
			v.add(w, "unknown tag "+ev.Tag)
		}
		v.needKey(w+".titleKey", ev.TitleKey)
		if ev.Weight < 0 || ev.CooldownDays < 0 || ev.DelayDays < 0 {
			v.add(w, "weight / cooldownDays / delayDays must be >= 0")
		}
		v.condition(w+".condition", ev.Condition)
		if ev.Scripted != "" && !slices.Contains(ScriptedNames(), ev.Scripted) {
			v.add(w, "unknown scripted "+ev.Scripted)
		}
		dogBound := ev.Visitor != nil && ev.Visitor.Sprite == SpriteDog
		v.effects(w+".default", ev.Default, dogBound)
		if len(ev.Options) > 0 {
			v.options(w, ev, dogBound)
		}
		if ev.Check != nil {
			if len(ev.Options) > 0 {
				v.add(w, "top-level check is only for events without options")
			}
			if ev.Check.Stat != CheckShiftAvgStar {
				v.add(w+".check", "top-level check only supports shiftAvgStar")
			}
			if ev.Notice == nil {
				v.add(w, "top-level check needs notice")
			} else {
				v.needKey(w+".notice.passKey", ev.Notice.PassKey)
				v.needKey(w+".notice.failKey", ev.Notice.FailKey)
			}
			v.effects(w+".pass", ev.Pass, false)
			v.effects(w+".fail", ev.Fail, false)
		}
	}
}

func (v *validator) options(w string, ev EventDef, dogBound bool) {
	if ev.Visitor == nil {
		v.add(w, "has options but no visitor")
	} else {
		v.needKey(w+".visitor.lineKey", ev.Visitor.LineKey)
		if ev.Visitor.Sprite == "" {
			v.add(w+".visitor", "missing sprite")
		}
	}
	defaults := 0
	labels := map[string]bool{}
	for i, o := range ev.Options {
		ow := w + ".options[" + strconv.Itoa(i) + "]"
		v.needKey(ow+".labelKey", o.LabelKey)
		if labels[o.LabelKey] {
			v.add(ow, "duplicate labelKey "+o.LabelKey)
		}
		labels[o.LabelKey] = true
		if o.IsDefault {
			defaults++
			if o.NeedDog || o.Check != nil {
				v.add(ow, "default option cannot needDog / check")
			}
		}
		if o.Cost < 0 {
			v.add(ow, "cost must be >= 0")
		}
		if o.Check != nil {
			switch o.Check.Stat {
			case CheckAttr, CheckAvgStar:
				if !o.NeedDog {
					v.add(ow, "check "+o.Check.Stat+" needs needDog")
				}
			case CheckShiftAvgStar:
			default:
				v.add(ow+".check", "unknown stat "+o.Check.Stat)
			}
		}
		selected := dogBound || o.NeedDog
		v.effects(ow+".effects", o.Effects, selected)
		v.effects(ow+".pass", o.Pass, selected)
		v.effects(ow+".fail", o.Fail, selected)
	}
	if defaults != 1 {
		v.add(w, "needs exactly 1 isDefault option, got "+strconv.Itoa(defaults))
	}
}

func (v *validator) condition(w string, cond Condition) {
	for _, k := range sortedKeys(cond) {
		number, ok := conditionKeyType(k)
		if !ok {
			v.add(w, "unknown condition key "+k)
			continue
		}
		switch cond[k].(type) {
		case float64:
			if !number {
				v.add(w, k+" must be a string")
			}
		case string:
			if number {
				v.add(w, k+" must be a number")
			}
		default:
			v.add(w, k+" has invalid value")
		}
	}
}

func (v *validator) effects(w string, list []EventEffect, selectedOK bool) {
	for i, e := range list {
		ew := w + "[" + strconv.Itoa(i) + "]"
		switch e.Type {
		case EffTrafficMul:
			v.positive(ew, e.Value, e.Days)
		case EffDemandMul:
			v.positive(ew, e.Value, e.Days)
			if !v.drinkOrGroup(e.Drink) {
				v.add(ew, "unknown drink "+e.Drink)
			}
		case EffCostMul:
			v.positive(ew, e.Value, e.Days)
			for _, d := range e.Drinks {
				if _, ok := findDrink(v.c, d); !ok {
					v.add(ew, "unknown drink "+string(d))
				}
			}
		case EffBreedM:
			if !v.breedTarget(e.Breed) {
				v.add(ew, "unknown breed target "+e.Breed)
			}
			if e.Value <= 0 || e.HoldDays <= 0 {
				v.add(ew, "breedM needs value > 0 and holdDays > 0")
			}
		case EffDogStat:
			v.dogStat(ew, e, selectedOK)
		case EffGold:
		default:
			v.add(ew, "unknown effect type "+e.Type)
		}
	}
}

func (v *validator) positive(w string, value float64, days int32) {
	if value <= 0 || days <= 0 {
		v.add(w, "needs value > 0 and days > 0")
	}
}

func (v *validator) dogStat(w string, e EventEffect, selectedOK bool) {
	switch e.Target {
	case DogAll, DogRandom, DogTop:
	case DogSelected:
		if !selectedOK {
			v.add(w, "target selected needs a needDog option or a dog visitor")
		}
	default:
		v.add(w, "unknown dogStat target "+e.Target)
	}
	switch e.Stat {
	case StatMood, StatLoyalty:
		if e.Delta == 0 {
			v.add(w, e.Stat+" needs delta")
		}
	case StatAttr, StatSpeed:
		if e.Mul <= 0 {
			v.add(w, e.Stat+" needs mul > 0")
		}
	default:
		v.add(w, "unknown dogStat stat "+e.Stat)
	}
}

func (v *validator) drinkOrGroup(d string) bool {
	if _, ok := findDrink(v.c, Drink(d)); ok {
		return true
	}
	_, ok := v.c.Balance.DrinkGroups[d]
	return ok
}

func (v *validator) breedTarget(t string) bool {
	switch t {
	case BreedSmall, BreedRandom2, BreedLastHot:
		return true
	}
	_, ok := findBreed(v.c, Breed(t))
	return ok
}

func (v *validator) news() {
	for _, n := range v.c.News {
		w := "news[" + n.ID + "]"
		v.needKey(w+".titleKey", n.TitleKey)
		switch n.Trigger {
		case NewsTriggerRandom, NewsTriggerCalendar, NewsTriggerFade:
		default:
			v.add(w, "unknown trigger "+n.Trigger)
		}
		for _, t := range n.Targets {
			if !v.breedTarget(t) {
				v.add(w, "unknown target "+t)
			}
		}
	}
	for _, e := range v.c.Balance.Calendar {
		if _, ok := findNews(v.c, e.News); !ok {
			v.add("balance.calendar", "unknown news "+e.News)
		}
	}
	if _, ok := findNews(v.c, v.c.Balance.FadeNews); !ok {
		v.add("balance.fadeNews", "unknown news "+v.c.Balance.FadeNews)
	}
}

func (v *validator) tells() {
	for _, t := range v.c.Tells {
		v.needKey("tells["+t.ID+"].textKey", t.TextKey)
		if t.Trait != TraitSly && t.Trait != TraitFragile {
			v.add("tells["+t.ID+"]", "trait must be sly or fragile")
		}
	}
}
