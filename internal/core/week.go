package core

// 周结算（spec 3.2 的 10 步）。S3 实现。

// SlySteal 周结算第 2 步的"抢功"转移部分（3.9）：把 victim 本周 Week.Revenue 的 slySteal
// 从 victim.Week.BoardRevenue 移到 sly.Week.BoardRevenue。只改排行榜数字，不改营收和金币。
// 选谁做 victim 由周结算决定；本函数导出给验收用例 #11（ASSUMPTIONS A32）。不修改 *s。
func SlySteal(s *GameState, slyID, victimID uint32, c *Config) GameState {
	return GameState{}
}
