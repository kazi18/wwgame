package core

// 运行时状态（spec 4.1）。所有类型都是纯数据：无函数字段、无接口、无指针字段。
// 全部导出字段都进 ToJSON / FromJSON，JSON 键名为小驼峰。修改前必须先 Clone()。

type Breed string // "teddy" "tianyuan" "bichon" "golden" "corgi" "shiba" "dachs_long" "dachs_short"
type Trait string // "eq_high" "workhorse" "chill" "fragile" "sly"
type Shown string // Trait 的全部取值 + "refined" "shrewd"
type Drink string // "espresso" "americano" "latte" "cappuccino" "mocha" "coldbrew"
type Phase string // "morning" "open" "evening" "ended"

const (
	BreedTeddy      Breed = "teddy"
	BreedTianyuan   Breed = "tianyuan"
	BreedBichon     Breed = "bichon"
	BreedGolden     Breed = "golden"
	BreedCorgi      Breed = "corgi"
	BreedShiba      Breed = "shiba"
	BreedDachsLong  Breed = "dachs_long"
	BreedDachsShort Breed = "dachs_short"

	TraitEqHigh    Trait = "eq_high"
	TraitWorkhorse Trait = "workhorse"
	TraitChill     Trait = "chill"
	TraitFragile   Trait = "fragile"
	TraitSly       Trait = "sly"

	ShownRefined Shown = "refined"
	ShownShrewd  Shown = "shrewd"

	DrinkEspresso   Drink = "espresso"
	DrinkAmericano  Drink = "americano"
	DrinkLatte      Drink = "latte"
	DrinkCappuccino Drink = "cappuccino"
	DrinkMocha      Drink = "mocha"
	DrinkColdbrew   Drink = "coldbrew"

	PhaseMorning Phase = "morning"
	PhaseOpen    Phase = "open"
	PhaseEvening Phase = "evening"
	PhaseEnded   Phase = "ended"
)

const DrinkCount = 6

// AllDrinks 固定顺序，只读（D-9 允许的查表，tools/checkrules 白名单）。
var AllDrinks = [DrinkCount]Drink{DrinkEspresso, DrinkAmericano, DrinkLatte, DrinkCappuccino, DrinkMocha, DrinkColdbrew}

// DrinkIndex 返回 d 在 AllDrinks 中的下标（0–5）；未知饮品返回 -1。
func DrinkIndex(d Drink) int {
	for i, x := range AllDrinks {
		if x == d {
			return i
		}
	}
	return -1
}

// Mod 带剩余天数的临时修正。
type Mod struct {
	Source   string  `json:"source"`
	Mul      float64 `json:"mul"`
	DaysLeft int32   `json:"daysLeft"`
}

type WeekStat struct {
	Served       int32   `json:"served"`
	Revenue      float64 `json:"revenue"`
	BoardRevenue float64 `json:"boardRevenue"`
	ShiftDays    int32   `json:"shiftDays"`
}

// CoffeeSkill 是 v2.7 正式流程新增的菜单咖啡技能；经典 6 款仍用 Dog.Drinks / Stars。
type CoffeeSkill struct {
	ID   string `json:"id"`
	Star int32  `json:"star"`
}

// CareerCup 是 v2.8 每款咖啡的生涯记录：CareerCups 永久累加，LevelCups 升星后减去阈值。
type CareerCup struct {
	ID         string `json:"id"`
	CareerCups int32  `json:"careerCups"`
	LevelCups  int32  `json:"levelCups"`
	Star       int32  `json:"star"`
}

type Dog struct {
	ID              uint32            `json:"id"`
	Name            string            `json:"name"`
	Breed           Breed             `json:"breed"`
	Trait           Trait             `json:"trait"`
	Shown           Shown             `json:"shown"`
	Drinks          []Drink           `json:"drinks"` // 会做的饮品，按 AllDrinks 顺序
	Stars           [DrinkCount]int32 `json:"stars"`  // 不会做的为 0
	Cups            [DrinkCount]int32 `json:"cups"`
	Mood            int32             `json:"mood"`
	Loyalty         int32             `json:"loyalty"`
	ContractWage    float64           `json:"contractWage"`
	HiredWeek       int32             `json:"hiredWeek"`
	OnShift         bool              `json:"onShift"`
	OnLeave         bool              `json:"onLeave"`
	Investigating   bool              `json:"investigating"`
	StartsDay       int32             `json:"startsDay"`     // 第几天起可以上班（录用 = 次日）
	ComplaintsLog   []int32           `json:"complaintsLog"` // 被投诉的 day
	Week            WeekStat          `json:"week"`
	AttrMods        []Mod             `json:"attrMods"`
	SpeedMods       []Mod             `json:"speedMods"`
	Tell            string            `json:"tell"`            // 面试时露出的线索；名片、入职后原样保留（3.8，ASSUMPTIONS A95）
	Fatigue         int32             `json:"fatigue"`         // v2.5 / S10-B：疲劳值 0..fatigueMax（默认路径恒 0，A237）
	CoffeeSkills    []CoffeeSkill     `json:"coffeeSkills"`    // v2.7：正式流程的扩展咖啡技能（≤ careerSkillCap）
	Career          []CareerCup       `json:"career"`          // v2.8：每款咖啡的生涯杯数与成长星级
	FatigueHighDays int32             `json:"fatigueHighDays"` // v2.8：连续高疲劳上班天数
}

// Applicant 只存当天的面试者，最多 1 个（3.8）。Tell 与 Dog.Tell 相同。
type Applicant struct {
	Dog  Dog    `json:"dog"`
	Tell string `json:"tell"`
}

// Card 名片 = 面试时的完整 Dog 记录，ID 不变、字段冻结；只有 Intent 会变（3.8）。
type Card struct {
	Dog     Dog   `json:"dog"`
	Intent  int32 `json:"intent"`
	KeptDay int32 `json:"keptDay"`
}

type Visitor struct {
	ID            uint32            `json:"id"`
	Kind          string            `json:"kind"` // applicant / raise / poach / resign / topSeller / union / crisis / event / notice（A35）
	Evening       bool              `json:"evening"`
	Mandatory     bool              `json:"mandatory"`
	Sprite        string            `json:"sprite"` // 立绘 ID（5.6）；狗用 "dog:<breedId>"
	LineKey       string            `json:"lineKey"`
	Vars          map[string]string `json:"vars"` // 台词模板变量（只读取，不遍历）
	DogID         uint32            `json:"dogId"`
	EventID       string            `json:"eventId"`
	Options       []string          `json:"options"` // 选项文本键
	DefaultOption string            `json:"defaultOption"`
	ExpiresDay    int32             `json:"expiresDay"`
	Tell          string            `json:"tell"`
}

// Sale 一条营业时间线记录。Lost: "" / noSkill / busy。
// v2.3：成功单带 Guest；PayMul / FeedbackKey / Assigned 只在玩家 serve 后才有值（默认路径为零值）。
type Sale struct {
	Minute      int32   `json:"minute"`
	DogID       uint32  `json:"dogId"`
	Drink       Drink   `json:"drink"`
	Price       float64 `json:"price"`
	Lost        string  `json:"lost"`
	Guest       string  `json:"guest"`
	PayMul      float64 `json:"payMul"`
	FeedbackKey string  `json:"feedbackKey"`
	Assigned    bool    `json:"assigned"`
	Tip         float64 `json:"tip"`         // v2.5 / S10-B：小费（归老板，= 当单售价 − 基础价）
	CoffeeScore int32   `json:"coffeeScore"` // 0..100 好喝分数（正式流程支路）
	CoffeeGrade int32   `json:"coffeeGrade"` // 0 完美 / 1 好喝 / 2 普通 / 3 差劲 / 4 糟糕
	CoffeeID    string  `json:"coffeeId"`    // v2.7：菜单咖啡 ID（空 = 经典 6 款）
}

type DogDay struct {
	DogID   uint32  `json:"dogId"`
	Cups    int32   `json:"cups"`
	Revenue float64 `json:"revenue"`
}

// DayReport 当天经营结果。净利 = Revenue − Cost + EventGold − Wages。
type DayReport struct {
	Day         int32    `json:"day"`
	Customers   int32    `json:"customers"`
	LostNoSkill int32    `json:"lostNoSkill"`
	LostBusy    int32    `json:"lostBusy"`
	Revenue     float64  `json:"revenue"`
	Cost        float64  `json:"cost"`
	EventGold   float64  `json:"eventGold"`
	Wages       float64  `json:"wages"`
	GoldAfter   float64  `json:"goldAfter"`
	PerDog      []DogDay `json:"perDog"` // 按 DogID 升序
	Leaves      []uint32 `json:"leaves"`
	Notes       []string `json:"notes"` // 文本模板键
	Timeline    []Sale   `json:"timeline"`
}

type WeekReport struct {
	Week      int32     `json:"week"`
	Revenue   float64   `json:"revenue"`
	Cost      float64   `json:"cost"`
	Wages     float64   `json:"wages"`
	EventGold float64   `json:"eventGold"`
	Net       float64   `json:"net"`
	GoldEnd   float64   `json:"goldEnd"`
	PerDog    []DogWeek `json:"perDog"` // 按 DogID 升序
}

type DogWeek struct {
	DogID   uint32  `json:"dogId"`
	Revenue float64 `json:"revenue"`
	Board   float64 `json:"board"`
}

type NewsItem struct {
	ID   string            `json:"id"`
	Tag  string            `json:"tag"`
	Vars map[string]string `json:"vars"`
}

type BreedNews struct {
	M            float64 `json:"m"`
	HoldDaysLeft int32   `json:"holdDaysLeft"`
}

type Effect struct {
	Type      string  `json:"type"`
	Target    string  `json:"target"`
	Value     float64 `json:"value"`
	DaysLeft  int32   `json:"daysLeft"`
	StartsDay int32   `json:"startsDay"`
}

type GameState struct {
	Seed             uint32              `json:"seed"`
	RngState         uint32              `json:"rngState"`
	NextDogID        uint32              `json:"nextDogId"`
	NextVisitorID    uint32              `json:"nextVisitorId"`
	Phase            Phase               `json:"phase"`
	Day              int32               `json:"day"`
	Week             int32               `json:"week"`
	Gold             float64             `json:"gold"`
	Dogs             []Dog               `json:"dogs"`       // len ≤ staffCap(5)，不变式（3.8）
	Cards            []Card              `json:"cards"`      // len ≤ cardCap(5)，不变式；按收下顺序
	Applicants       []Applicant         `json:"applicants"` // len ≤ 1；只在当天早晨非空
	Visitors         []Visitor           `json:"visitors"`   // 今天还没答复的访客，按上门顺序
	BreedM           map[Breed]BreedNews `json:"breedM"`     // 遍历时先 sortedKeys（D-5）
	LastHotBreed     Breed               `json:"lastHotBreed"`
	Tension          int32               `json:"tension"`
	UnionRage        int32               `json:"unionRage"`
	WarningsThisWeek int32               `json:"warningsThisWeek"`
	CrisisWeeksLeft  int32               `json:"crisisWeeksLeft"`
	Effects          []Effect            `json:"effects"`
	Cooldowns        map[string]int32    `json:"cooldowns"`
	Today            DayReport           `json:"today"`
	Yesterday        DayReport           `json:"yesterday"`
	HasYesterday     bool                `json:"hasYesterday"`
	Newspaper        []NewsItem          `json:"newspaper"`
	History          []WeekReport        `json:"history"`
	Flags            map[string]int32    `json:"flags"`
	SeenTells        []string            `json:"seenTells"`
	UsedNames        []string            `json:"usedNames"`
	Ending           string              `json:"ending"` // "" / complete / bankrupt

	// 以下字段 4.1 没有，S3 的规则需要（ASSUMPTIONS A75）。
	Queue          []Visitor     `json:"queue"`          // 顺延到之后早晨的访客 + 周结算生成的访客，按上门顺序
	StrikeDaysLeft int32         `json:"strikeDaysLeft"` // 工会硬扛后剩余的罢工营业日
	ShiftLog       [][]uint32    `json:"shiftLog"`       // 本周每个营业日当班的狗 id（抢功用）
	MoodLog        []float64     `json:"moodLog"`        // 最近几天营业后的全店平均心情（前兆 ②）
	WeekAcc        WeekReport    `json:"weekAcc"`        // 本周已结束各天的营收 / 成本 / 事件收支 / 工资累计
	Pending        []Pending     `json:"pending"`        // 挂起的延时事项（S5，ASSUMPTIONS A113）
	Scripted       ScriptedState `json:"scripted"`       // 4 条 scripted 事件链的进度（S5b，ASSUMPTIONS A135）

	// v2.4 / S8-b：T-0 开局招聘候选，独立字段、不占 Applicants / Visitors；
	// 默认路径恒为零值（空 / false），旧存档缺字段按零值读入（4.5）。
	T0Candidates []Dog `json:"t0Candidates"`
	T0Done       bool  `json:"t0Done"`

	// v2.5 / S10-B：声望 / 次日晨报评价 / 老王商店额外编制。
	// 默认路径（AdvanceDay 全选默认）从不发 ActServe / ActShopBuy，三者恒为初值或零值（A216）。
	Reputation    int32 `json:"reputation"`
	PendingReview int32 `json:"pendingReview"` // 0 无 / 1 好评 / 2 差评，次日晨报消费
	ExtraStaff    int32 `json:"extraStaff"`    // 旧字段保留兼容（不再由商店使用）
	StaffCapLive  int32 `json:"staffCapLive"`  // v2.5 / S10-B：正式流程的咖啡师上限（4→8）

	// v2.7：正式流程扩展，默认路径恒为空，旧存档缺字段按零值读入。
	Menu   []string   `json:"menu"`   // 当前菜单（≤ menuCap）
	TVNews []NewsItem `json:"tvNews"` // 店内大电视新闻
}

// ScriptedState 保存 4 条事件链的进度；全部为纯数据，GameState.Clone 会深拷贝其中的 Dog。
type ScriptedState struct {
	RomanceA           uint32 `json:"romanceA"`
	RomanceB           uint32 `json:"romanceB"`
	DoorShibaDay       int32  `json:"doorShibaDay"`       // 0 = 未开始 / 已结束；1..doorShibaDays 连续出现
	DoorShibaStartDay  int32  `json:"doorShibaStartDay"`  // 首次出现的绝对天数，用于避免当天重复上晨报
	JailbreakDogID     uint32 `json:"jailbreakDogId"`     // 越狱狗的 ID（面试者 / 名片 / 员工 / 待归来）
	JailbreakPoliceDay int32  `json:"jailbreakPoliceDay"` // 警犬上门的绝对天数，0 = 未安排
	JailbreakReturn    Dog    `json:"jailbreakReturn"`    // 劝它自首后、离开期间不占编制的完整档案
}

// Pending 一条挂起的延时事项（S5，A113）。只存键和下标，效果列表在结算时从 config 读取。
//
//	effects：第 Day 天早晨第 ④ 步，执行事件 EventID 的效果列表 Branch（default / option / pass / fail，Option 为选项下标）
//	check：第 Day 天打烊时，按事件的顶层 check 判定，执行 pass / fail 并生成晚间通报访客（EVT_CRITIC）
//	poach：第 Day 天打烊时，DogID 若仍在职且合同工资 < Value × (1 + poachRetainRaise)，递辞呈（EVT_POACH，3.8）
//	fade：第 Day 天早晨，品种 Target 出"热潮退烧"新闻（3.11）
type Pending struct {
	Kind    string  `json:"kind"`
	EventID string  `json:"eventId"`
	Branch  string  `json:"branch"`
	Option  int32   `json:"option"`
	Day     int32   `json:"day"`
	DogID   uint32  `json:"dogId"`
	Target  string  `json:"target"`
	Value   float64 `json:"value"`
}
