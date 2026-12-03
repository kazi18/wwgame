package core

// 内核 API（spec 2.5）。CanDo / Apply 在 actions.go，AdvanceDay 在 day.go，CreateGame 在 create.go，
// Derive 在 derive.go，序列化在 serialize.go，RunExpected 在 expected.go，ValidateConfig 在 validate.go。

// Reason 是 CanDo / Apply 的结果。Key 为空 = 允许；否则为 lines.json 的文本键，Vars 为模板变量。
type Reason struct {
	Key  string            `json:"key"`
	Vars map[string]string `json:"vars"`
}

func (r Reason) OK() bool { return r.Key == "" }
