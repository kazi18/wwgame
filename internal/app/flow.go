package app

// S7 一天流程状态机（spec 5.4、3.2；ASSUMPTIONS A144、A148、A149）。
// app 层只调用 core.CreateGame / Derive / CanDo / Apply，不自行计算规则（铁律 7）。

import (
	"strconv"
	"strings"

	"wwgame/internal/app/screens"
	"wwgame/internal/core"
)

const (
	scrTitle   = "title"
	scrMorning = "morning"
	scrOpen    = "open"
	scrEvening = "evening"
	scrEnded   = "ended"

	popIntro     = "intro"
	popLedger    = "ledger"
	popNews      = "news"
	popSettings  = "settings"
	popNewGame   = "newgame"
	popCards     = "cards"
	popBook      = "book"
	popDog       = "dog"
	popDiscard   = "discard"
	popPickDog   = "pickdog"
	popPickOrder = "pickorder" // S7b：逐单指派选狗
	popT0        = "t0"        // S8-b：开局招聘 T-0
	popReview    = "review"    // S10-B：指派后的客人反馈
	popShop      = "shop"      // S10-B：老王特殊商店
	popSales     = "sales"     // 今日销售记录（查看账本）
	popCalendar  = "calendar"  // 营业日历
	popMenu      = "menu"      // v2.7：调整菜单
	popOffer     = "offer"     // v2.7：合同薪资议价
	popTV        = "tv"        // v2.7：大电视新闻
	popRaise     = "raise"     // v2.8：涨薪方案

	// shopOwnerSprite 是老王名片卡与立绘的图集名（A250）。
	shopOwnerSprite = "npc_laowang"
	popRest         = "rest" // v2.5：打烊后安排明天休息

	vpWalkIn = iota
	vpTyping
	vpWaiting
	vpWalkOut
)

// flowState 全是 UI 状态，不进 GameState、不进存档（A149）。
type flowState struct {
	game    core.GameState
	derived core.Derived
	hasGame bool
	seed    uint32
	digits  string
	hasSave bool

	screen string
	popup  string
	page   int

	dogIndex       int
	cardIndex      int
	lastReason     string
	pickAction     core.Action
	pickIDs        []uint32
	pickReasons    []string // S10-B：与 pickIDs 一一对应的 CanDo 置灰原因
	t0Index        int      // S10-B：T-0 逐位面试的当前候选下标（UI 状态）
	reviewOrder    int      // S10-B：反馈弹窗显示的是哪一单
	calWeek        int32    // 日历弹窗当前浏览的周
	calSelDay      int      // 日历弹窗选中的星期下标 0..6
	offerDogID     uint32   // v2.7：正在议价的面试者
	offerWage      float64  // v2.7：当前开价
	offerExpect    float64  // v2.7：该面试者的期望周薪
	raiseVisitorID uint32   // v2.8：正在涨薪的访客

	visitorIndex int
	visitorPhase int
	visitorMs    int64
	typeMs       int64
	typeChars    int
	leaveMs      int64
	visitorFrame int

	orderIndex int // S7b：当前订单游标（UI 状态，不进 GameState / 存档，A149）

	// S8 的 8 种动画计时器，全部是 UI 状态、不进存档（A149、A187）。
	talkMs, floatMs, goldMs, popupMs, closeMs, customerMs int64
	goldStep, popupStep, closeStep                        int
	floatDone                                             bool
	goldShown                                             float64
	lastOrderIdx                                          int
	lastPopup, lastScreen                                 string

	view *screens.View
}

func (f *flowState) fmt(tpl string, kv map[string]string) string {
	return screens.Format(tpl, kv)
}

func (f *flowState) line(key string) string { return st.cfg.Lines[key] }

func (f *flowState) n(v int) string { return strconv.Itoa(v) }

// reasonText 把 CanDo 的 Reason 变成可显示文本（A147、A152）。
func (f *flowState) reasonText(r core.Reason) string {
	if r.OK() {
		return ""
	}
	vars := r.Vars
	if vars == nil {
		vars = map[string]string{}
	}
	switch r.Key {
	case core.ErrStaffFull:
		vars["n"] = f.n(len(f.game.Dogs))
		vars["m"] = f.n(int(st.cfg.Balance.StaffCap))
		return f.fmt(f.line("ui.reason.staff_full"), vars)
	case core.ErrCardsFull:
		vars["n"] = f.n(len(f.game.Cards))
		vars["m"] = f.n(int(st.cfg.Balance.CardCap))
		return f.fmt(f.line("ui.reason.cards_full"), vars)
	}
	return f.fmt(f.line(r.Key), vars)
}

// applyAction 是唯一的规则入口：CanDo → Apply → 重建 ViewModel → dirty=true（4.5）。
func applyAction(a core.Action) bool {
	f := &st.flow
	if !f.hasGame {
		return false
	}
	if r := core.CanDo(&f.game, a, &st.cfg); !r.OK() {
		f.lastReason = f.reasonText(r)
		return false
	}
	next, r := core.Apply(&f.game, a, &st.cfg)
	if !r.OK() {
		return false
	}
	f.game = next
	f.derived = core.Derive(&next, &st.cfg)
	f.lastReason = ""
	f.visitorIndex, f.visitorPhase, f.visitorMs, f.typeMs, f.typeChars, f.leaveMs = 0, vpWalkIn, 0, 0, 0, 0
	f.visitorFrame, f.talkMs, f.floatMs, f.popupMs, f.customerMs = 0, 0, 0, 0, 0
	f.floatDone = false
	// #1 答复后反向走出（S8）；下一帧 advance 会在 walkMs/2 后切回新访客走入。
	switch a.Type {
	case core.ActAnswer, core.ActHire, core.ActKeepCard, core.ActRejectApplicant:
		f.visitorPhase, f.leaveMs = vpWalkOut, 0
	}
	if a.Type == core.ActOpenShop {
		f.orderIndex = firstOpenOrder(&f.game)
	}
	if a.Type == core.ActServe {
		f.reviewOrder, f.popup = int(a.OrderIndex), popReview // S10-B：立刻弹客人反馈
		f.orderIndex++
	}
	st.dirty = true
	syncScreen()
	if a.Type == core.ActFinishDay && f.screen == scrEvening {
		f.popup = popRest // v2.5：打烊后弹出休息安排（A237）
	}
	if a.Type == core.ActNextDay && f.screen == scrMorning {
		openMorningPopups()
	}
	buildView()
	return true
}

// syncScreen 由 GameState.Phase 推导画面（5.4）。
func syncScreen() {
	f := &st.flow
	switch f.game.Phase {
	case core.PhaseOpen:
		f.screen = scrOpen
	case core.PhaseEvening:
		f.screen = scrEvening
	case core.PhaseEnded:
		f.screen, f.popup = scrEnded, ""
	default:
		f.screen = scrMorning
	}
}

// openMorningPopups：第 1 天开业须知；否则账本 → 晨报（M-3 依赖 ui.*SeenDay）。
func openMorningPopups() {
	f := &st.flow
	day := f.game.Day
	switch {
	case day == 1:
		f.popup = popIntro
	case st.ui.LedgerSeenDay < day:
		f.popup = popLedger
	case st.ui.NewsSeenDay < day:
		f.popup = popNews
	default:
		f.popup = ""
	}
	f.page = 0
}

// restorePopups 读档后按 ui.*SeenDay 恢复弹窗，保证账本 / 晨报不重复弹（M-3）。
func restorePopups() {
	f := &st.flow
	day := f.game.Day
	switch {
	case day == 1 && !f.game.T0Done && len(f.game.T0Candidates) > 0:
		f.popup = popT0 // S8-b：读档恢复未完成的 T-0
	case day == 1 && st.ui.LedgerSeenDay < day && st.ui.NewsSeenDay < day:
		f.popup = popIntro
	case st.ui.LedgerSeenDay < day:
		f.popup = popLedger
	case st.ui.NewsSeenDay < day:
		f.popup = popNews
	default:
		f.popup = ""
	}
	f.page = 0
}

// startGame 开新局（开局页「开始」或 --seed）。
func startGame(seed uint32) {
	st.flow = flowState{
		hasGame: true, seed: seed, screen: scrMorning,
	}
	st.flow.game = core.CreateGame(seed, &st.cfg)
	st.flow.derived = core.Derive(&st.flow.game, &st.cfg)
	st.ui.LedgerSeenDay, st.ui.NewsSeenDay = 0, 0
	st.dirty = true
	openMorningPopups()
	// v2.4 / S8-b：第 1 天开张前的 T-0 招聘，随机 3 只候选供玩家选聘。
	if applyAction(core.Action{Type: core.ActT0Start}) {
		st.flow.popup = popT0
	}
	if len(st.flow.game.Menu) == 0 {
		applyAction(core.Action{Type: core.ActMenuInit})
	}
	buildView()
}

// StartSeed 是 --seed N 的入口（A154）：跳过开局页直接开局。只由 cmd/wwgame / cmd/sim 调用。
func StartSeed(seed uint32) bool {
	if !st.ready {
		return false
	}
	startGame(seed)
	return true
}

// randomSeed 用 clockMs + 指针坐标 + 点击计数做固定整数哈希（A155），不引入系统随机。
func randomSeed() uint32 {
	h := uint32(st.clockMs&0xffffffff) ^ uint32(st.ptrX)*2654435761 ^ uint32(st.ptrY)*2246822519
	h ^= uint32(len(st.flow.digits)) * 3266489917
	h ^= h >> 16
	h *= 2246822519
	h ^= h >> 13
	return h
}

// seedValue 解析数字键盘当前输入。
func (f *flowState) seedValue() uint32 {
	if f.digits == "" {
		return f.seed
	}
	v, err := strconv.ParseUint(f.digits, 10, 32)
	if err != nil {
		return 0
	}
	return uint32(v)
}

// hitPrefix 取 ID 的冒号前缀（仅输入事件用，不在 Frame 里调用）。
func hitPrefix(id string) string {
	if i := strings.IndexByte(id, ':'); i >= 0 {
		return id[:i]
	}
	return id
}

func hitArg(id string) string {
	if i := strings.IndexByte(id, ':'); i >= 0 {
		return id[i+1:]
	}
	return ""
}
