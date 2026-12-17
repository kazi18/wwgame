package core

// 运行时配置（spec 4.3、4.4）。由 LoadConfig 从 config/*.json 解析；core 只读不写。
// 文本一律只存键（*Key 字段），显示文字在 lines.json。

// Balance 对应 balance.json：全局参数，键名即 spec 中的 cfg:balance.xxx（ASSUMPTIONS A36）。
type Balance struct {
	StartGold     float64 `json:"startGold"`
	StartDogCount int32   `json:"startDogCount"`
	StartDrinks   []Drink `json:"startDrinks"`
	StartStar     int32   `json:"startStar"`
	StartMood     int32   `json:"startMood"`
	StartLoyalty  int32   `json:"startLoyalty"`
	StatMin       int32   `json:"statMin"`
	StatMax       int32   `json:"statMax"`

	DaysPerWeek int32 `json:"daysPerWeek"`
	TotalWeeks  int32 `json:"totalWeeks"`
	DayMinutes  int32 `json:"dayMinutes"`

	MaxStar         int32   `json:"maxStar"`
	StarCups        []int32 `json:"starCups"`
	SkillStep       float64 `json:"skillStep"`
	WageRefP        float64 `json:"wageRefP"`
	WageStarStep    float64 `json:"wageStarStep"`
	SlyRaiseRate    float64 `json:"slyRaiseRate"`
	SlyRaiseEvery   int32   `json:"slyRaiseEvery"`
	ServeStarStep   float64 `json:"serveStarStep"`
	LowMood         int32   `json:"lowMood"`
	LowMoodSpeedMul float64 `json:"lowMoodSpeedMul"`
	SlySoloAttrMul  float64 `json:"slySoloAttrMul"`

	BaseTraffic       float64 `json:"baseTraffic"`
	RefAttr           float64 `json:"refAttr"`
	TrafficElasticity float64 `json:"trafficElasticity"`
	CapRatio          float64 `json:"capRatio"`
	// v2.4 / S8-b：以下 4 项默认保持 3.6 原行为（双路径范式 A158、A196）。
	// app 层开新局时把 DailyCupsEnabled / PaydayWeekday 改为正式流程的值。
	DailyCupsEnabled bool    `json:"dailyCupsEnabled"`
	DailyCupsByStar  []int32 `json:"dailyCupsByStar"`
	PaydayWeekday    int32   `json:"paydayWeekday"`
	T0CandidateCount int32   `json:"t0CandidateCount"`
	// live* 是正式玩家流程（app.Init）覆盖到的值，core 默认路径不用它们（A196）。
	LiveDailyCupsEnabled    bool              `json:"liveDailyCupsEnabled"`
	LivePaydayWeekday       int32             `json:"livePaydayWeekday"`
	OrderWeightsLive        bool              `json:"orderWeightsLive"`
	LiveOrderWeightsEnabled bool              `json:"liveOrderWeightsEnabled"`
	LiveOrderWeights        map[Drink]float64 `json:"liveOrderWeights"`
	MenuEnabled             bool              `json:"menuEnabled"`
	LiveMenuEnabled         bool              `json:"liveMenuEnabled"`
	MenuCap                 int32             `json:"menuCap"`
	NominateRatio           float64           `json:"nominateRatio"`
	LowMoodComplaint        float64           `json:"lowMoodComplaint"`
	ShortHoursMul           float64           `json:"shortHoursMul"`

	MoodWorkCost       int32   `json:"moodWorkCost"`
	MoodRestGain       int32   `json:"moodRestGain"`
	EqAura             int32   `json:"eqAura"`
	ComplaintMood      int32   `json:"complaintMood"`
	LeaveChance        float64 `json:"leaveChance"`
	LoyaltyFairPay     int32   `json:"loyaltyFairPay"`
	LoyaltyUnderpay    int32   `json:"loyaltyUnderpay"`
	UnderpayRatio      float64 `json:"underpayRatio"`
	RageUnderpay       int32   `json:"rageUnderpay"`
	LoyaltyRefuseRaise int32   `json:"loyaltyRefuseRaise"`

	StaffCap           int32     `json:"staffCap"`        // 编制，全程固定（3.8）
	CardCap            int32     `json:"cardCap"`         // 名片夹，全程固定
	ApplicantChance    float64   `json:"applicantChance"` // 第 2 天起每天早晨来 1 位面试者的概率
	SkillCountMin      int32     `json:"skillCountMin"`
	SkillCountMax      int32     `json:"skillCountMax"`
	StarChances        []float64 `json:"starChances"`
	IntentKeep         int32     `json:"intentKeep"`
	IntentWeekly       int32     `json:"intentWeekly"`
	IntentHotM         float64   `json:"intentHotM"`
	IntentHot          int32     `json:"intentHot"`
	IntentScandal      int32     `json:"intentScandal"`
	RaiseThreshold     float64   `json:"raiseThreshold"`
	FirePayMul         float64   `json:"firePayMul"`
	RageFireNoPay      int32     `json:"rageFireNoPay"`
	PoachLoyaltyLt     int32     `json:"poachLoyaltyLt"`
	PoachDelayDays     int32     `json:"poachDelayDays"`
	PoachRetainRaise   float64   `json:"poachRetainRaise"`
	PoachRetainLoyalty int32     `json:"poachRetainLoyalty"`
	TopSellerM         float64   `json:"topSellerM"`
	TopSellerRaise     float64   `json:"topSellerRaise"`
	UnionRageTrigger   int32     `json:"unionRageTrigger"`
	UnionTrafficMul    float64   `json:"unionTrafficMul"`
	StrikeDays         int32     `json:"strikeDays"`
	RageAfterStrike    int32     `json:"rageAfterStrike"`
	UnionFlyerEvery    int32     `json:"unionFlyerEvery"`

	SlySteal                float64 `json:"slySteal"`
	SlyIncite               float64 `json:"slyIncite"`
	EvidenceComplaints      int32   `json:"evidenceComplaints"`
	EvidenceComplaintDays   int32   `json:"evidenceComplaintDays"`
	EvidenceMoodDays        int32   `json:"evidenceMoodDays"`
	EvidenceBoardRatio      float64 `json:"evidenceBoardRatio"`
	FragileRevealComplaints int32   `json:"fragileRevealComplaints"`
	TellTrue                float64 `json:"tellTrue"`
	TellFalse               float64 `json:"tellFalse"`
	TellFalseSlyShare       float64 `json:"tellFalseSlyShare"`

	TensionStart     int32   `json:"tensionStart"`
	TensionDaily     int32   `json:"tensionDaily"`
	TensionBadHit    int32   `json:"tensionBadHit"`
	TensionOppAccept int32   `json:"tensionOppAccept"`
	TensionRef       float64 `json:"tensionRef"`
	NewsChance       float64 `json:"newsChance"`
	OppChance        float64 `json:"oppChance"`
	WarnChance       float64 `json:"warnChance"`
	WarningsPerWeek  int32   `json:"warningsPerWeek"`

	BreedMMin     float64         `json:"breedMMin"`
	BreedMMax     float64         `json:"breedMMax"`
	NewsDecay     float64         `json:"newsDecay"`
	NewsSnap      float64         `json:"newsSnap"`
	FadeThreshold float64         `json:"fadeThreshold"`
	FadeChance    float64         `json:"fadeChance"`
	FadeNews      string          `json:"fadeNews"`
	Calendar      []CalendarEntry `json:"calendar"`

	CrisisWeeks   int32   `json:"crisisWeeks"`
	CrisisDays    int32   `json:"crisisDays"`
	CrisisWageMul float64 `json:"crisisWageMul"`
	CrisisLoyalty int32   `json:"crisisLoyalty"`

	JailbreakWeekMin       int32   `json:"jailbreakWeekMin"`
	JailbreakWeekMax       int32   `json:"jailbreakWeekMax"`
	JailbreakChance        float64 `json:"jailbreakChance"`
	JailbreakWageMul       float64 `json:"jailbreakWageMul"`
	JailbreakPoliceWeekMin int32   `json:"jailbreakPoliceWeekMin"`
	JailbreakPoliceWeekMax int32   `json:"jailbreakPoliceWeekMax"`
	JailbreakCaughtChance  float64 `json:"jailbreakCaughtChance"`
	JailbreakFine          float64 `json:"jailbreakFine"`
	JailbreakBounty        float64 `json:"jailbreakBounty"`
	JailbreakAwayWeeks     int32   `json:"jailbreakAwayWeeks"`
	JailbreakReturnLoyalty int32   `json:"jailbreakReturnLoyalty"`
	RomanceSpeedMul        float64 `json:"romanceSpeedMul"`
	RomanceBreakup         float64 `json:"romanceBreakup"`
	RomanceBreakupMood     int32   `json:"romanceBreakupMood"`
	RomanceDays            int32   `json:"romanceDays"`
	JailbreakCheckDays     int32   `json:"jailbreakCheckDays"`
	DoorShibaDays          int32   `json:"doorShibaDays"`
	DoorShibaLoyalty       int32   `json:"doorShibaLoyalty"`
	DoorShibaStar          int32   `json:"doorShibaStar"`

	NamesMinPool    int32 `json:"namesMinPool"`
	NameMaxLen      int32 `json:"nameMaxLen"`
	NameSuffixStart int32 `json:"nameSuffixStart"` // 名字池用完时追加的序号从几开始（A11、A71）

	// v2.5 / S10-B：声望、好评与老王商店（A214–A217）。默认由 liveReputationEnabled 关闭，
	// app.Init 覆盖正式流程；core 默认路径恒不触发，验收 / 对账逐位不变。
	ReputationEnabled      bool      `json:"reputationEnabled"`     // core 默认路径关闭（A196/A216）
	LiveReputationEnabled  bool      `json:"liveReputationEnabled"` // 正式流程由 app.Init 覆盖上来
	ReputationInit         int32     `json:"reputationInit"`
	ReputationMin          int32     `json:"reputationMin"`
	ReputationMax          int32     `json:"reputationMax"`
	ReputationGood         int32     `json:"reputationGood"`
	ReputationBad          int32     `json:"reputationBad"`
	ReputationLow          int32     `json:"reputationLow"`
	ReputationTrafficMul   float64   `json:"reputationTrafficMul"`
	GoodReviewChance       float64   `json:"goodReviewChance"`
	ShopPromoPrice         float64   `json:"shopPromoPrice"`
	ShopPromoMul           float64   `json:"shopPromoMul"`
	ShopPromoDays          int32     `json:"shopPromoDays"`
	ShopStaffCapStart      int32     `json:"shopStaffCapStart"`
	ShopStaffPrices        []float64 `json:"shopStaffPrices"` // 4→5→6→7→8 的阶梯价格（v2.5）
	CoffeeScoreByStar      []float64 `json:"coffeeScoreByStar"`
	CoffeeRuinChanceByStar []float64 `json:"coffeeRuinChanceByStar"`
	CoffeeRuinPenalty      float64   `json:"coffeeRuinPenalty"`
	CoffeeJitter           float64   `json:"coffeeJitter"`
	CoffeePerfectMin       float64   `json:"coffeePerfectMin"`
	CoffeeGoodMin          float64   `json:"coffeeGoodMin"`
	CoffeeNormalMin        float64   `json:"coffeeNormalMin"`
	CoffeeBadMin           float64   `json:"coffeeBadMin"`
	CoffeeTipByGrade       []float64 `json:"coffeeTipByGrade"`
	CoffeeScoreFloorByStar []float64 `json:"coffeeScoreFloorByStar"` // 按星级保底分（A236）
	CoffeePerfectAnimMin   float64   `json:"coffeePerfectAnimMin"`   // 完美动画触发阈值（严格大于）
	// v2.5 / S10-B（A237）：疲劳值。core 默认路径关闭，app.Init 用 live* 覆盖。
	FatigueEnabled     bool    `json:"fatigueEnabled"`
	LiveFatigueEnabled bool    `json:"liveFatigueEnabled"`
	FatiguePerDay      int32   `json:"fatiguePerDay"`
	FatigueRest        int32   `json:"fatigueRest"`
	FatigueMax         int32   `json:"fatigueMax"`
	FatigueWarn        int32   `json:"fatigueWarn"`
	FatigueSlowMul     float64 `json:"fatigueSlowMul"`

	// v2.7：合同议价、报警、越狱犬认出、电视新闻的正式流程配置。
	OfferAnchor         float64            `json:"offerAnchor"`
	OfferScale          float64            `json:"offerScale"`
	OfferMinChance      float64            `json:"offerMinChance"`
	OfferMaxChance      float64            `json:"offerMaxChance"`
	OfferMinMul         float64            `json:"offerMinMul"`
	OfferMaxMul         float64            `json:"offerMaxMul"`
	OfferStep           float64            `json:"offerStep"`
	OfferTraitBias      map[string]float64 `json:"offerTraitBias"`
	OfferReputationBias float64            `json:"offerReputationBias"`
	OfferHighBand       float64            `json:"offerHighBand"`
	OfferMidBand        float64            `json:"offerMidBand"`
	ReportBounty        float64            `json:"reportBounty"`
	ReportFalseFine     float64            `json:"reportFalseFine"`
	JailbreakSpotFine   float64            `json:"jailbreakSpotFine"`
	JailbreakSpotChance float64            `json:"jailbreakSpotChance"`
	JailbreakSpotRep    int32              `json:"jailbreakSpotReputation"`
	JailbreakSpotMul    float64            `json:"jailbreakSpotTrafficMul"`
	JailbreakSpotDays   int32              `json:"jailbreakSpotDays"`
	TVNewsMax           int32              `json:"tvNewsMax"`

	// v2.8：忠诚度、涨薪比例、违约金与咖啡成长系统（默认路径由 live* 关闭）。
	LoyaltyEnabled          bool               `json:"loyaltyEnabled"`
	LiveLoyaltyEnabled      bool               `json:"liveLoyaltyEnabled"`
	LoyaltyStayAbove        int32              `json:"loyaltyStayAbove"`
	RaiseRefuseDropChance   float64            `json:"raiseRefuseDropChance"`
	RaiseRefuseLeaveChance  float64            `json:"raiseRefuseLeaveChance"`
	LoyaltyScoreLow         int32              `json:"loyaltyScoreLow"`
	LoyaltyScoreCritical    int32              `json:"loyaltyScoreCritical"`
	LoyaltyScorePenaltyLow  float64            `json:"loyaltyScorePenaltyLow"`
	LoyaltyScorePenaltyCrit float64            `json:"loyaltyScorePenaltyCritical"`
	LoyaltyQuitBelow        int32              `json:"loyaltyQuitBelow"`
	LoyaltyQuitChance       float64            `json:"loyaltyQuitChance"`
	FatigueLoyaltyStreak    int32              `json:"fatigueLoyaltyStreak"`
	FatigueLoyaltyLoss      int32              `json:"fatigueLoyaltyLoss"`
	PoachPenaltyWeeks       float64            `json:"poachPenaltyWeeks"`
	RaisePercentOptions     []float64          `json:"raisePercentOptions"`
	RaiseLoyaltyByPercent   map[string]float64 `json:"raiseLoyaltyByPercent"`
	CareerEnabled           bool               `json:"careerEnabled"`
	LiveCareerEnabled       bool               `json:"liveCareerEnabled"`
	CareerStarCups          []int32            `json:"careerStarCups"`
	CareerMaxStar           int32              `json:"careerMaxStar"`
	CareerSkillCap          int32              `json:"careerSkillCap"`
	CareerSkillMin          int32              `json:"careerSkillMin"`
	CareerSkillMax          int32              `json:"careerSkillMax"`
	CareerScoreByStar       []float64          `json:"careerScoreByStar"`
	CareerRuinChanceByStar  []float64          `json:"careerRuinChanceByStar"`
	CareerFloorByStar       []float64          `json:"careerFloorByStar"`

	DrinkGroups map[string][]Drink `json:"drinkGroups"` // hot / milk（只按键查找）
	BreedGroups map[string][]Breed `json:"breedGroups"` // small
}

// CalendarEntry 日历触发的新闻（3.10）。
type CalendarEntry struct {
	Week int32  `json:"week"`
	Day  int32  `json:"day"`
	News string `json:"news"`
}

// BreedPerk 品种特点的结构化数值（3.3，ASSUMPTIONS A37）。按饮品的 map 中没有的饮品视为 ×1 / +0。
type BreedPerk struct {
	AttrMul        float64           `json:"attrMul"`
	SpeedMul       float64           `json:"speedMul"`
	MoodCostMul    float64           `json:"moodCostMul"`
	FestivalMul    float64           `json:"festivalMul"`
	EqHighChance   float64           `json:"eqHighChance"`
	ViralWeightMul float64           `json:"viralWeightMul"`
	SpeedByDrink   map[Drink]float64 `json:"speedByDrink"`
	PriceByDrink   map[Drink]float64 `json:"priceByDrink"`
	StarBonus      map[Drink]int32   `json:"starBonus"`
}

type BreedDef struct {
	ID       Breed     `json:"id"`
	NameKey  string    `json:"nameKey"`
	PerkKey  string    `json:"perkKey"`
	P0       float64   `json:"p0"`
	BaseWage float64   `json:"baseWage"` // 3.3 的基准周薪 B
	Color    string    `json:"color"`
	Perk     BreedPerk `json:"perk"`
}

// TraitEffects 性格效果（3.3）。ComplaintMood / LeaveChance 为空时用 balance 的默认值。
type TraitEffects struct {
	SpeedMul      float64  `json:"speedMul"`
	MoodCostMul   float64  `json:"moodCostMul"`
	Aura          bool     `json:"aura"`
	ComplaintMood *int32   `json:"complaintMood,omitempty"`
	LeaveChance   *float64 `json:"leaveChance,omitempty"`
}

type TraitDef struct {
	ID        Trait        `json:"id"`
	NameKey   string       `json:"nameKey"`
	EffectKey string       `json:"effectKey"`
	C         float64      `json:"c"`
	S         float64      `json:"s"`
	Shown     Shown        `json:"shown"`
	Effects   TraitEffects `json:"effects"`
}

type DrinkDef struct {
	ID          Drink   `json:"id"`
	NameKey     string  `json:"nameKey"`
	Cost        float64 `json:"cost"`
	Price       float64 `json:"price"`
	BaseTime    float64 `json:"baseTime"`
	OrderWeight float64 `json:"orderWeight"`
	UnlockWeek  int32   `json:"unlockWeek"` // 第几周起可点单（3.4）
}

// NewsDef 品种新闻（3.11）。Targets：品种 id，或 small / random2 / lastHot。
type NewsDef struct {
	ID       string   `json:"id"`
	TitleKey string   `json:"titleKey"`
	Targets  []string `json:"targets"`
	M        float64  `json:"m"`
	HoldDays int32    `json:"holdDays"`
	Weight   float64  `json:"weight"`
	Trigger  string   `json:"trigger"` // random / calendar / fade
	Viral    bool     `json:"viral"`   // "走红"类，受柴犬 viralWeightMul 影响（A04、A39）
}

type TellDef struct {
	ID      string `json:"id"`
	Trait   Trait  `json:"trait"`
	TextKey string `json:"textKey"`
}

// Condition 事件条件（3.12）。用 map 保存，未知键留给 ValidateConfig 报错；只按键查找，遍历先 sortedKeys。
type Condition map[string]any

// EventEffect 6 种效果（3.12）。按 type 使用其中的字段。
type EventEffect struct {
	Type     string  `json:"type"`
	Drink    string  `json:"drink,omitempty"`
	Drinks   []Drink `json:"drinks,omitempty"`
	Breed    string  `json:"breed,omitempty"`
	Target   string  `json:"target,omitempty"`
	Stat     string  `json:"stat,omitempty"`
	Value    float64 `json:"value,omitempty"`
	Delta    float64 `json:"delta,omitempty"`
	Mul      float64 `json:"mul,omitempty"`
	Days     int32   `json:"days,omitempty"`
	HoldDays int32   `json:"holdDays,omitempty"`
}

type EventCheck struct {
	Stat string  `json:"stat"`
	Gte  float64 `json:"gte"`
}

type EventOption struct {
	LabelKey  string        `json:"labelKey"`
	IsDefault bool          `json:"isDefault,omitempty"`
	Cost      float64       `json:"cost,omitempty"`
	NeedDog   bool          `json:"needDog,omitempty"`
	Effects   []EventEffect `json:"effects,omitempty"`
	Check     *EventCheck   `json:"check,omitempty"`
	Pass      []EventEffect `json:"pass,omitempty"`
	Fail      []EventEffect `json:"fail,omitempty"`
}

type EventVisitor struct {
	Sprite  string `json:"sprite"`
	LineKey string `json:"lineKey"`
}

// EventNotice 无选项、带顶层 check 的事件（EVT_CRITIC）判定后的晚间通报访客（ASSUMPTIONS A115）。
type EventNotice struct {
	Sprite  string `json:"sprite"`
	PassKey string `json:"passKey"`
	FailKey string `json:"failKey"`
}

// EventDef 事件（3.12、4.4）。Visitor.Sprite = "dog" 表示生成时随机选一只员工，由它上门（狗狗生日，A116）。
// 顶层 Check / Pass / Fail / Notice 只用于无选项事件：在 delayDays 那天打烊时判定（EVT_CRITIC，A115）。
// Viral = true：dogStat 的 random 目标按品种 perk.viralWeightMul 加权（只有 EVT_VIRAL，A04、Q2）。
type EventDef struct {
	ID           string        `json:"id"`
	Tag          string        `json:"tag"` // info / opportunity / warning
	TitleKey     string        `json:"titleKey"`
	Condition    Condition     `json:"condition,omitempty"`
	Weight       float64       `json:"weight"`
	CooldownDays int32         `json:"cooldownDays"`
	DelayDays    int32         `json:"delayDays,omitempty"`
	Visitor      *EventVisitor `json:"visitor,omitempty"`
	Default      []EventEffect `json:"default,omitempty"`
	Options      []EventOption `json:"options,omitempty"`
	Scripted     string        `json:"scripted,omitempty"`
	Viral        bool          `json:"viral,omitempty"`
	Check        *EventCheck   `json:"check,omitempty"`
	Pass         []EventEffect `json:"pass,omitempty"`
	Fail         []EventEffect `json:"fail,omitempty"`
	Notice       *EventNotice  `json:"notice,omitempty"`
}

// UIConfig 是 ui.json 中 core 需要读的部分；布局坐标由 app 层自行解析。
type UIConfig struct {
	MaxVisitors int32   `json:"maxVisitors"`
	EffWarn     float64 `json:"effWarn"`
	OpenSeconds float64 `json:"openSeconds"`
}

// GuestDef 是 v2.3 逐单指派的客人类型（spec 3.6.1、guests.json）。
// PayMulByStar / FeedbackKeys 的长度都等于 balance.maxStar，下标 = 星级 - 1。
type GuestDef struct {
	ID           string    `json:"id"`
	NameKey      string    `json:"nameKey"`
	Tag          string    `json:"tag"`
	Weight       float64   `json:"weight"`
	PayMulByStar []float64 `json:"payMulByStar"`
	FeedbackKeys []string  `json:"feedbackKeys"`
}

// CoffeeDef 是 v2.7 菜单咖啡（config/coffees.json）。Base 是 6 款经典饮品之一，
// 用于复用星级 / 熟练度 / 出品速度等原有规则。
type CoffeeDef struct {
	ID          string   `json:"id"`
	NameKey     string   `json:"nameKey"`
	Tier        int32    `json:"tier"`
	Cost        float64  `json:"cost"`
	Price       float64  `json:"price"`
	BaseTime    float64  `json:"baseTime"`
	OrderWeight float64  `json:"orderWeight"`
	SkillWeight float64  `json:"skillWeight"`
	SeasonTags  []string `json:"seasonTags"`
	UnlockWeek  int32    `json:"unlockWeek"`
	Icon        string   `json:"icon"`
	Base        Drink    `json:"base"`
}

// SeasonDef 是 v2.7 季节（config/seasons.json）。只在正式流程支路生效。
type SeasonDef struct {
	ID         string   `json:"id"`
	NameKey    string   `json:"nameKey"`
	WeekStart  int32    `json:"weekStart"`
	WeekEnd    int32    `json:"weekEnd"`
	HotTags    []string `json:"hotTags"`
	DemandMul  float64  `json:"demandMul"`
	TrafficMul float64  `json:"trafficMul"`
}

type Config struct {
	Balance Balance
	Breeds  []BreedDef
	Traits  []TraitDef
	Drinks  []DrinkDef
	Coffees []CoffeeDef
	Seasons []SeasonDef
	News    []NewsDef
	Events  []EventDef
	Tells   []TellDef
	Guests  []GuestDef
	Lines   map[string]string
	UI      UIConfig
	Names   []string
}
