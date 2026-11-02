package core

// 期望值模式（spec 3.14）：只用于和 Excel 对账。S4 实现。

// FixtureDog 夹具中的开局狗（6.2）。Star 为所会饮品的初始星级。
type FixtureDog struct {
	ID        uint32  `json:"id"`
	Name      string  `json:"name"`
	Breed     Breed   `json:"breed"`
	Trait     Trait   `json:"trait"`
	Shown     Shown   `json:"shown"`
	Drinks    []Drink `json:"drinks"`
	Star      int32   `json:"star"`
	Mood      int32   `json:"mood"`
	Loyalty   int32   `json:"loyalty"`
	HiredWeek int32   `json:"hiredWeek"`
}

// FixtureEffect 夹具排入的效果，字段同 3.12 的效果参数。
type FixtureEffect struct {
	Type     string  `json:"type"`
	Breed    Breed   `json:"breed,omitempty"`
	Value    float64 `json:"value"`
	Days     int32   `json:"days,omitempty"`
	HoldDays int32   `json:"holdDays,omitempty"`
}

// FixtureEvent 在第 Week 周第 1 天生效的效果。
type FixtureEvent struct {
	Week   int32         `json:"week"`
	Note   string        `json:"note"`
	Effect FixtureEffect `json:"effect"`
}

// ExpectedWeek 一周（或合计）的账。合计行的 Week、GoldEnd 为 0。
type ExpectedWeek struct {
	Week    int32   `json:"week,omitempty"`
	Revenue float64 `json:"revenue"`
	Cost    float64 `json:"cost"`
	Wages   float64 `json:"wages"`
	Net     float64 `json:"net"`
	GoldEnd float64 `json:"goldEnd,omitempty"`
}

// ExpectedReport 是 RunExpected 的输出，也是夹具里的期望值。百分比字段为百分数（23.9 = 23.9%）。
type ExpectedReport struct {
	Weeks        []ExpectedWeek `json:"weeks"`
	Total        ExpectedWeek   `json:"total"`
	NetMarginPct float64        `json:"netMarginPct"`
	WageRatioPct float64        `json:"wageRatioPct"`
}

// Fixture 对账夹具（tests/fixtures/excel_8w.json，6.2）。
type Fixture struct {
	Name         string         `json:"name"`
	Source       string         `json:"source"`
	Weeks        int32          `json:"weeks"`
	StartGold    float64        `json:"startGold"`
	BaseTraffic  float64        `json:"baseTraffic"`
	CalendarNews bool           `json:"calendarNews"`
	LockedDrinks []Drink        `json:"lockedDrinks"` // 始终不解锁的饮品（3.14；对账夹具为 coldbrew）
	AllOnShift   bool           `json:"allOnShift"`
	StartDogs    []FixtureDog   `json:"startDogs"`
	Schedule     []FixtureEvent `json:"schedule"`
	Tolerance    float64        `json:"tolerance"`
	Expected     ExpectedReport `json:"expected"`
}

func RunExpected(c *Config, f Fixture) ExpectedReport {
	return ExpectedReport{}
}
