package core

// 内核 API（spec 2.5）。S0 只有签名：函数体返回零值或 Reason{Key: err.not_implemented}。

// Reason 是 CanDo / Apply 的结果。Key 为空 = 允许；否则为 lines.json 的文本键，Vars 为模板变量。
type Reason struct {
	Key  string            `json:"key"`
	Vars map[string]string `json:"vars"`
}

func (r Reason) OK() bool { return r.Key == "" }

func notImplemented() Reason { return Reason{Key: ErrNotImplemented} }

// ValidateConfig 返回错误列表，空 = 合法（4.4）。S5 实现。
func ValidateConfig(c *Config) []string {
	return []string{ErrNotImplemented}
}

// CanDo 判断操作是否允许（3.2、4.2）。S3 实现。
func CanDo(s *GameState, a Action, c *Config) Reason {
	return notImplemented()
}

// Apply 执行操作；不修改 *s，返回深拷贝后的新状态。不允许时返回 s.Clone() 与非空 Reason。S3 实现。
func Apply(s *GameState, a Action, c *Config) (GameState, Reason) {
	return s.Clone(), notImplemented()
}

// AdvanceDay 脚本用：访客全选 default、全员上班，openShop → finishDay → nextDay。S3 实现。
func AdvanceDay(s *GameState, c *Config) GameState {
	return GameState{}
}
