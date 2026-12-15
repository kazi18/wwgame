package screens

// S7 的 ViewModel（ASSUMPTIONS A146、A147）：app 层在 Apply / 读档 / 初始化时构造一次并缓存，
// Frame 只读不分配（B-8）。静态调试图仍由 Mock 构造，二者共用本包唯一的绘制实现。

import "wwgame/internal/render"

// Hit 是一个可点击区域。Draw=false 表示纯命中区（员工名字、今日事项条目、对话框等）。
type Hit struct {
	ID       string
	R        Rect
	Label    string
	Disabled bool
	Reason   string
	Draw     bool
}

// ViewStaff 是员工列表的一行。
type ViewStaff struct {
	Name, Status, Breed string
	Mood                int
	Fatigue             int // v2.5：疲劳值 0..100（员工列表右侧格子，A237）
	StatusColor         render.Color
	Stars               []int
}

type ViewNews struct{ Tag, Text string }

// ViewResume 是面试者简历小卡。
type ViewResume struct {
	Breed, Trait, Wage string
	Stars              []int
	Skills             []string // v2.5（A242）：预格式化的「饮品 星级」行，代替 6 格数字格
}

// PopupRow 是弹窗里的一行文本；Scale=2 用于 24px 数字（5.3）。
type PopupRow struct {
	Text  string
	Color render.Color
	Scale int
}

// PopupTable 是弹窗内的列对齐表格（v2.5：选狗弹窗的饮品星级矩阵，A240）。
type PopupTable struct {
	Head     []string   // 列头
	Widths   []int      // 每列像素宽（由 app 预先算好）
	Rows     [][]string // 数据行，每行与 Head 对齐
	Disabled []bool     // 行是否置灰（不能指派）
}

// Popup 是当前弹窗；打开时下层不响应点击（5.4）。
type Popup struct {
	Title string
	Rows  []PopupRow
	Table *PopupTable
	Hint  string
}

// View 是绘制一帧所需的全部数据。字符串全部在 buildView 时格式化好（5.8）。
type View struct {
	Screen string // "title" / "morning" / "open" / "evening" / "ended"

	TopWeek, TopPhase, TopGold string
	StaffTitle, TodayTitle     string
	VisitorsText, CardsText    string

	// S7b 逐单订单卡（3.6.1、5.3）
	OrderIdx, OrderTotal                                          int
	OrderTitle, OrderGuest, OrderDrink, OrderPrice, OrderFeedback string
	OrderPickReason                                               string
	OrderLost, OrderDone, OrderAssigned, OrderPickDisabled        bool

	Staff []ViewStaff
	News  []ViewNews

	DialogName, DialogText, DialogTell string
	DialogReason, MainReason           string
	TypeChars                          int // <0 = 全文

	VisitorBreed  string
	VisitorSprite string // buildView 预拼接的图集名，Frame 不做字符串拼接（B-8）
	VisitorX      int
	ShowVisitor   bool
	ShowResume    bool
	Resume        *ViewResume
	Evening       bool

	// S8 逐帧动画（5.7、A183–A187）：字符串全部在 buildView 预格式化，Frame 只改整数 / 布尔。
	VisitorFrame  int  // #1/#2 精灵帧号（走路复用待机 2 帧；说话取后 2 帧）
	CustomerShow  bool // #4 当前订单的客人
	CustomerX     int
	CustomerFrame int
	CustomerLost  bool
	FloatShow     bool // #5 上一单出品飘字
	FloatText     string
	FloatY        int
	FloatColor    render.Color
	GoldText      string   // #6 当前显示的金币文本
	GoldSteps     []string // #6 预格式化的中间值
	PopupOffset   int      // #7 弹窗落下偏移（负值 = 在上方）
	CloseStep     int      // #8 打烊分步棋盘

	Hits      []Hit
	Popup     *Popup
	PopupHits []Hit

	SeedText    string
	HasSave     bool
	EndingTitle string
	EndingRows  []string
}

// View 非空时 DrawFlow 生效；为 nil 时 Draw(name) 画 S6 静态回归图。
