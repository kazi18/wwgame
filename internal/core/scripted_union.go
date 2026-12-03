package core

// 狗狗工会（spec 3.7、3.8、3.12；ASSUMPTIONS A134）。与 core 同包，见 spec 3.12 的 scripted 说明。

// scriptedUnion 是 spec 3.12 规定的 scripted 入口（传入的 s 已是副本）：每天早晨检查怒气。
func scriptedUnion(s GameState, r *Rng, c *Config) GameState {
	unionDaily(&s, c)
	return s
}

// unionDaily：怒气每满 unionFlyerEvery 上一次晨报传单；怒气 ≥ unionRageTrigger 且没有待处理的
// 工会代表时立即生成访客（周结算第 6 步生成的那个已在 Queue 中，不会重复）。
func unionDaily(s *GameState, c *Config) {
	b := &c.Balance
	switch {
	case s.UnionRage < b.UnionFlyerEvery:
		clearFlag(s, FlagUnionFlyer)
	case s.Flags[FlagUnionFlyer] == 0:
		appendNews(s, NewsUnionFlyer, TagWarning, "")
		setFlagValue(s, FlagUnionFlyer, 1)
	}
	if s.UnionRage >= b.UnionRageTrigger && !hasPendingVisitor(s, VisitorUnion, 0) {
		s.Queue = append(s.Queue, newVisitor(s, VisitorUnion, SpriteUnionRep, LineUnion, nil,
			[]string{OptUnionNegotiate, OptUnionResist}))
	}
}
