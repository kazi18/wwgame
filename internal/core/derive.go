package core

// 派生数值（spec 3.5）：每次读取时实时计算，不缓存进 GameState。S2 实现。

// DogDerived 一只狗的派生数值。
type DogDerived struct {
	DogID         uint32  `json:"dogId"`
	AvgStar       float64 `json:"avgStar"`
	SkillCoef     float64 `json:"skillCoef"`
	P             float64 `json:"p"` // 当前人气 p0 × m
	Attr          float64 `json:"attr"`
	ExpectedWage  float64 `json:"expectedWage"`
	WeeksEmployed int32   `json:"weeksEmployed"`
}

// Derived 界面需要的派生数值。Dogs 按 DogID 升序，与 GameState.Dogs 一一对应。
type Derived struct {
	Dogs            []DogDerived `json:"dogs"`
	ShiftAttrSum    float64      `json:"shiftAttrSum"`    // 当班（上班且未请假）狗的 Σattr
	ExpectedTraffic float64      `json:"expectedTraffic"` // 3.6 的期望日客流 expected
}

func Derive(s *GameState, c *Config) Derived {
	return Derived{}
}
