package core

// 全局不变式（spec 3.8；S3 提示词 5c）：len(Dogs) ≤ staffCap、len(Cards) ≤ cardCap、Applicants ≤ 1。
// Apply / AdvanceDay 末尾调用 debugAssertInvariants。只在 -tags wwdebug 构建中启用（tools/build 的 test 步骤带上），
// 不满足时 invariantFailed panic；正常构建为空操作（ASSUMPTIONS A97）。

const maxApplicants = 1

func debugAssertInvariants(s *GameState, c *Config) {
	if !invariantsEnabled {
		return
	}
	if v := invariantViolation(s, c); v != "" {
		invariantFailed(v)
	}
}

// invariantViolation 返回第一条被违反的不变式，全部满足时返回 ""。
func invariantViolation(s *GameState, c *Config) string {
	switch {
	case len(s.Dogs) > staffCap(c):
		return "invariant: len(Dogs) > staffCap"
	case len(s.Cards) > cardCap(c):
		return "invariant: len(Cards) > cardCap"
	case len(s.Applicants) > maxApplicants:
		return "invariant: len(Applicants) > 1"
	}
	return ""
}
