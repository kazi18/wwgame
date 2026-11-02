package core

// 新闻乘数、名片意向度、数值截断（spec 3.11、3.8、3.1）。
// DecayBreedNews / WeeklyIntent / ClampStat 导出给验收用例 #06、#07、#12（ASSUMPTIONS A32）。
// 新闻的抽取、日历、"退烧"与 small / random2 / lastHot 目标解析在 S5（newspaper.go）。

// ClampStat 把心情 / 忠诚 / 意向度 / 紧张度 / 工会怒气截断到 [statMin, statMax]。
func ClampStat(v int32, c *Config) int32 {
	return clampI32(v, c.Balance.StatMin, c.Balance.StatMax)
}

// DecayBreedNews 周结算第 4 步对单个品种的回落：HoldDaysLeft == 0 时
// m = 1 + (m − 1) × (1 − newsDecay)，|m − 1| < newsSnap 时 m = 1。持续期未结束时原样返回。不判定"退烧"。
func DecayBreedNews(n BreedNews, c *Config) BreedNews {
	if n.HoldDaysLeft > 0 {
		return n
	}
	b := &c.Balance
	n.M = 1 + (n.M-1)*(1-b.NewsDecay)
	if d := n.M - 1; d < b.NewsSnap && -d < b.NewsSnap {
		n.M = 1
	}
	return n
}

// WeeklyIntent 周结算第 3 步的名片意向度变化：+intentWeekly（负数）；该品种 m ≥ intentHotM 时再 +intentHot；截断。
// 降到 0 时由周结算把名片作废。
func WeeklyIntent(intent int32, m float64, c *Config) int32 {
	b := &c.Balance
	intent += b.IntentWeekly
	if m >= b.IntentHotM {
		intent += b.IntentHot
	}
	return ClampStat(intent, c)
}

// breedM 返回品种当前的新闻乘数 m；没有记录时为 1（3.11 默认 { 1, 0 }）。
func breedM(s *GameState, b Breed) float64 {
	if n, ok := s.BreedM[b]; ok {
		return n.M
	}
	return 1
}

// setBreedNews 新闻触发（3.11）：m = clamp(新闻值, breedMMin, breedMMax)，holdDaysLeft = 持续天数，覆盖旧值。
// festival = 节日新闻：该品种 m = 1 + (新闻值 − 1) × perk.festivalMul（比熊 ×2）后再截断（A03）。直接修改 s。
func setBreedNews(s *GameState, breed Breed, value float64, holdDays int32, festival bool, c *Config) {
	if festival {
		if def, ok := findBreed(c, breed); ok {
			value = 1 + (value-1)*def.Perk.FestivalMul
		}
	}
	if s.BreedM == nil {
		s.BreedM = map[Breed]BreedNews{}
	}
	s.BreedM[breed] = BreedNews{
		M:            clampF64(value, c.Balance.BreedMMin, c.Balance.BreedMMax),
		HoldDaysLeft: holdDays,
	}
}

// tickBreedNews 早晨第 ④ 步：每个品种 holdDaysLeft = max(0, holdDaysLeft − 1)。直接修改 s。
func tickBreedNews(s *GameState) {
	for _, b := range sortedKeys(s.BreedM) {
		n := s.BreedM[b]
		if n.HoldDaysLeft > 0 {
			n.HoldDaysLeft--
			s.BreedM[b] = n
		}
	}
}

// weeklyBreedDecay 周结算第 4 步：holdDaysLeft == 0 的品种按 DecayBreedNews 回落（按品种 id 升序）。
// "退烧"追加新闻在 S5 接入。直接修改 s。
func weeklyBreedDecay(s *GameState, c *Config) {
	for _, b := range sortedKeys(s.BreedM) {
		s.BreedM[b] = DecayBreedNews(s.BreedM[b], c)
	}
}
