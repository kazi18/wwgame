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
	StatusColor         render.Color
	Stars               []int
}

type ViewNews struct{ Tag, Text string }

// ViewResume 是面试者简历小卡。
type ViewResume struct {
	Breed, Trait, Wage string
	Stars              []int
}

// PopupRow 是弹窗里的一行文本；Scale=2 用于 24px 数字（5.3）。
type PopupRow struct {
	Text  string
	Color render.Color
	Scale int
}

// Popup 是当前弹窗；打开时下层不响应点击（5.4）。
type Popup struct {
	Title string
	Rows  []PopupRow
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

	VisitorBreed string
	VisitorX     int
	ShowVisitor  bool
	ShowResume   bool
	Resume       *ViewResume
	Evening      bool

	Hits      []Hit
	Popup     *Popup
	PopupHits []Hit

	SeedText    string
	HasSave     bool
	EndingTitle string
	EndingRows  []string
}

// View 非空时 DrawFlow 生效；为 nil 时 Draw(name) 画 S6 静态回归图。
