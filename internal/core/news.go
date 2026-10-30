package core

// 新闻乘数、名片意向度、数值截断（spec 3.11、3.8、3.1）。S2 实现。
// 这三个函数导出给验收用例 #06、#07、#12 直接调用（ASSUMPTIONS A32）。

// DecayBreedNews 周结算第 4 步对单个品种的回落：HoldDaysLeft == 0 时
// m = 1 + (m − 1) × (1 − newsDecay)，|m − 1| < newsSnap 时 m = 1。不判定"退烧"。
func DecayBreedNews(n BreedNews, c *Config) BreedNews {
	return BreedNews{}
}

// WeeklyIntent 周结算第 3 步的名片意向度变化：intentWeekly；m ≥ intentHotM 时再加 intentHot；截断。
func WeeklyIntent(intent int32, m float64, c *Config) int32 {
	return 0
}

// ClampStat 把心情 / 忠诚 / 意向度 / 紧张度 / 工会怒气截断到 [statMin, statMax]。
func ClampStat(v int32, c *Config) int32 {
	return 0
}
