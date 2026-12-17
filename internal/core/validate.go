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
	return v.errs
}

// balanceExtras 校验正式流程新增的数值配置：点单权重与完美动画阈值。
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
