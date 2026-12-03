package core

import (
	"math"
	"slices"
)

// 事件效果（spec 3.12）：只允许 6 种，每种一个函数。同类乘数在读取时相乘（derive.go 的 trafficMul / effectsMul），
// 到期由早晨第 ④ 步的 tickEffects / tickMods 移除（A85）。

const (
	EffTrafficMul = "trafficMul"
	EffDemandMul  = "demandMul"
	EffBreedM     = "breedM"
	EffCostMul    = "costMul"
	EffDogStat    = "dogStat"
	EffGold       = "gold"

	DogAll      = "all"
	DogRandom   = "random"
	DogSelected = "selected"
	DogTop      = "top"

	StatMood    = "mood"
	StatLoyalty = "loyalty"
	StatAttr    = "attr"
	StatSpeed   = "speed"

	BreedSmall   = "small"
	BreedRandom2 = "random2"
	BreedLastHot = "lastHot"
	random2Count = 2
)

// effCtx 是一次效果执行的上下文。
type effCtx struct {
	source   string // 事件 id，写进 Effect.Target（trafficMul）/ Mod.Source
	dogID    uint32 // dogStat selected 的狗（needDog 选项选的狗，或访客本身绑定的狗）
	viral    bool   // dogStat random 按品种 viralWeightMul 加权（只有 EVT_VIRAL，Q2）
	startDay int32  // 效果从哪天开始生效：早晨 = 今天；打烊时 = 明天（A114）
}

// applyEffects 按顺序执行效果列表。直接修改 s；随机数只在 random / random2 目标时消耗。
func applyEffects(s *GameState, r *Rng, list []EventEffect, ctx effCtx, c *Config) {
	for _, e := range list {
		switch e.Type {
		case EffTrafficMul:
			effTraffic(s, e, ctx)
		case EffDemandMul:
			effDemand(s, e, ctx)
		case EffBreedM:
			effBreedM(s, r, e, c)
		case EffCostMul:
			effCost(s, e, ctx)
		case EffDogStat:
			effDogStat(s, r, e, ctx, c)
		case EffGold:
			effGold(s, e)
		}
	}
}

// effectDays：效果在打烊时加入（startDay = 明天）时，Effect 的 startsDay 保证明天才开始递减；
// 狗身上的 Mod 每天早晨都递减，所以要多给 (startDay − 今天) 天。days = 0 表示永久。
func effectDays(days int32) int32 {
	if days <= 0 {
		return permanentDays
	}
	return days
}

func effTraffic(s *GameState, e EventEffect, ctx effCtx) {
	s.Effects = append(s.Effects, Effect{Type: effTrafficMul, Target: ctx.source, Value: e.Value,
		DaysLeft: effectDays(e.Days), StartsDay: ctx.startDay})
}

// effDemand：drink 为饮品 id 或 drinkGroups 的组名（hot / milk）。
func effDemand(s *GameState, e EventEffect, ctx effCtx) {
	s.Effects = append(s.Effects, Effect{Type: effDemandMul, Target: e.Drink, Value: e.Value,
		DaysLeft: effectDays(e.Days), StartsDay: ctx.startDay})
}

// effCost：可选 drinks 列表，每款一条；没有列表时作用于全部饮品（Target = ""）。
func effCost(s *GameState, e EventEffect, ctx effCtx) {
	targets := []string{""}
	if len(e.Drinks) > 0 {
		targets = targets[:0]
		for _, d := range e.Drinks {
			targets = append(targets, string(d))
		}
	}
	for _, t := range targets {
		s.Effects = append(s.Effects, Effect{Type: effCostMul, Target: t, Value: e.Value,
			DaysLeft: effectDays(e.Days), StartsDay: ctx.startDay})
	}
}

// effBreedM：设置新闻乘数（3.11），目标见 resolveBreedTargets。
func effBreedM(s *GameState, r *Rng, e EventEffect, c *Config) {
	for _, b := range resolveBreedTargets(s, r, []string{e.Breed}, c) {
		setBreedNews(s, b, e.Value, e.HoldDays, false, c)
	}
}

func effGold(s *GameState, e EventEffect) {
	s.Gold += e.Value
	s.Today.EventGold += e.Value
}

// effDogStat：target all / random / selected / top；stat mood / loyalty 用 delta，attr / speed 用 mul（+ days，A118）。
func effDogStat(s *GameState, r *Rng, e EventEffect, ctx effCtx, c *Config) {
	for _, i := range dogTargets(s, r, e.Target, ctx, c) {
		d := &s.Dogs[i]
		switch e.Stat {
		case StatMood:
			addMood(d, int32(math.Round(e.Delta)), c)
		case StatLoyalty:
			addLoyalty(d, int32(math.Round(e.Delta)), c)
		case StatAttr, StatSpeed:
			days := effectDays(e.Days)
			if days > 0 {
				days += ctx.startDay - s.Day
			}
			m := Mod{Source: ctx.source, Mul: e.Mul, DaysLeft: days}
			if e.Stat == StatAttr {
				d.AttrMods = append(d.AttrMods, m)
			} else {
				d.SpeedMods = append(d.SpeedMods, m)
			}
		}
	}
}

// dogTargets 返回 s.Dogs 中的下标。random：员工中按权重抽 1 只（viral 时柴犬 ×viralWeightMul，其余 ×1）；
// top：本周个人营收最高（并列取 id 小的）；selected：ctx.dogID（不在职则没有）。
func dogTargets(s *GameState, r *Rng, target string, ctx effCtx, c *Config) []int {
	switch target {
	case DogAll:
		out := make([]int, len(s.Dogs))
		for i := range s.Dogs {
			out[i] = i
		}
		return out
	case DogRandom:
		if i := pickDogIndex(s, r, ctx.viral, c); i >= 0 {
			return []int{i}
		}
	case DogSelected:
		if i := slices.IndexFunc(s.Dogs, func(d Dog) bool { return d.ID == ctx.dogID }); i >= 0 && ctx.dogID != 0 {
			return []int{i}
		}
	case DogTop:
		best := -1
		for i := range s.Dogs {
			d := &s.Dogs[i]
			if best < 0 || d.Week.Revenue > s.Dogs[best].Week.Revenue ||
				(d.Week.Revenue == s.Dogs[best].Week.Revenue && d.ID < s.Dogs[best].ID) {
				best = i
			}
		}
		if best >= 0 {
			return []int{best}
		}
	}
	return nil
}

// pickDogIndex：在全部员工中按权重抽 1 只（viral 时乘品种 viralWeightMul）。没有员工返回 −1。
func pickDogIndex(s *GameState, r *Rng, viral bool, c *Config) int {
	w := make([]float64, len(s.Dogs))
	for i := range s.Dogs {
		w[i] = 1
		if viral {
			if b, ok := findBreed(c, s.Dogs[i].Breed); ok {
				w[i] = b.Perk.ViralWeightMul
			}
		}
	}
	return r.WeightedPick(w)
}

// resolveBreedTargets：品种 id、small（balance.breedGroups.small）、random2（按配置顺序等概率抽 2 个不同品种，
// 消耗 2 个随机数）、lastHot（LastHotBreed，为空时没有目标）（A119）。
func resolveBreedTargets(s *GameState, r *Rng, targets []string, c *Config) []Breed {
	var out []Breed
	for _, t := range targets {
		switch t {
		case BreedSmall:
			out = append(out, c.Balance.BreedGroups[BreedSmall]...)
		case BreedRandom2:
			pool := make([]Breed, 0, len(c.Breeds))
			for _, b := range c.Breeds {
				pool = append(pool, b.ID)
			}
			for k := 0; k < random2Count && len(pool) > 0; k++ {
				j := r.NextInt(len(pool))
				out = append(out, pool[j])
				pool = slices.Delete(pool, j, j+1)
			}
		case BreedLastHot:
			if s.LastHotBreed != "" {
				out = append(out, s.LastHotBreed)
			}
		default:
			out = append(out, Breed(t))
		}
	}
	return out
}
