// Package app 是屏幕流程与平台边界（spec 2.2、2.6）。两个平台的外壳只调用本文件导出的函数。
//
// 不做 IO、不做规则计算；文字一律取自 config/lines.json（5.8）。
// S7 起 Init(nil) 默认走 5.4 的正式流程；DebugScreen("test") 保留 S1 测试画面，
// DebugScreen(<8 个静态画面名>) 保留 S6 的布局回归截图（ASSUMPTIONS A137、A144、A146）。
package app

import (
	"wwgame/config"
	"wwgame/internal/app/screens"
	"wwgame/internal/core"
	"wwgame/internal/render"
	"wwgame/internal/res"
)

const (
	maxDtMs     = 100
	pointerDown = 0
	pointerMove = 1
	pointerUp   = 2
)

type state struct {
	ready bool
	cfg   core.Config
	font  *render.Font
	ui    uiState
	dirty bool

	clockMs        int64
	hasPtr         bool
	ptrX           int
	ptrY           int
	ptrDown        bool
	hoverText      string
	hoverX, hoverY int
	clicks         int32
	saveData       []byte

	scr testScreen

	dbgScreen   string
	showRegions bool
	dbg         screens.Context
	flow        flowState
}

// fb 在包初始化时分配一次，之后地址不变（2.6）。
var (
	fb = render.NewFrame()
	vp = defaultViewport()
	st state
)

// Init 加载配置、字体与存档（save 可为 nil）。存档损坏或版本不符时丢弃，回到开局页（4.5）。
func Init(save []byte) error {
	files, err := config.Files()
	if err != nil {
		return err
	}
	cfg, err := core.LoadConfig(files)
	if err != nil {
		return err
	}
	font, err := render.LoadFont(res.FontBin)
	if err != nil {
		return err
	}
	atlas, err := render.LoadAtlas(res.AtlasBin) // S8：缺素材时是空图集，绘制自动回退
	if err != nil {
		return err
	}
	game, ui, ok := parseSave(save)
	layout, mock, err := loadDebugUI(&cfg, files)
	if err != nil {
		return err
	}
	st = state{
		ready: true, cfg: cfg, font: font, ui: ui,
		dbg: screens.Context{
			F: fb, Font: font, Lines: cfg.Lines, Layout: layout, Mock: mock,
			Atlas: atlas, Effects: render.NewEffects(layout.GrainStrength, layout.VignetteRadius),
		},
	}
	// v2.4 / S8-b：正式玩家流程开启新支路（数值来自 balance.json 的 live* 键）。
	// core 默认路径（验收 / 对账 / DebugSimHash / checkwasm smoke）仍用关闭 + 第 7 天，逐位不变。
	st.cfg.Balance.DailyCupsEnabled = st.cfg.Balance.LiveDailyCupsEnabled
	st.cfg.Balance.PaydayWeekday = st.cfg.Balance.LivePaydayWeekday
	st.cfg.Balance.ReputationEnabled = st.cfg.Balance.LiveReputationEnabled // v2.5 / S10-B
	st.cfg.Balance.FatigueEnabled = st.cfg.Balance.LiveFatigueEnabled       // v2.5 / S10-B：疲劳值
	st.cfg.Balance.OrderWeightsLive = st.cfg.Balance.LiveOrderWeightsEnabled
	st.cfg.Balance.MenuEnabled = st.cfg.Balance.LiveMenuEnabled
	st.cfg.Balance.LoyaltyEnabled = st.cfg.Balance.LiveLoyaltyEnabled
	st.cfg.Balance.CareerEnabled = st.cfg.Balance.LiveCareerEnabled
	st.scr.init(&st)
	if ok {
		st.flow = flowState{hasGame: true, seed: game.Seed, screen: scrMorning}
		st.flow.game = game
		st.flow.derived = core.Derive(&game, &cfg)
		syncScreen()
		if st.flow.screen == scrMorning {
			restorePopups()
		}
		if st.flow.screen == scrOpen {
			st.flow.orderIndex = firstOpenOrder(&st.flow.game) // 读档回到第一张未处理订单（A149）
		}
	} else {
		st.flow = flowState{screen: scrTitle}
	}
	// v2.7：旧存档 / 早晨读档时用现有员工技能初始化默认菜单（新 Action，默认路径不触发）。
	if st.flow.hasGame && st.flow.game.Phase == core.PhaseMorning && len(st.flow.game.Menu) == 0 {
		applyAction(core.Action{Type: core.ActMenuInit})
	}
	buildView()
	return nil
}

// DebugScreen 是 S6 的调试入口（ASSUMPTIONS A136）：选择 8 张静态画面 / S1 测试画面、开关区域框。
// 只由 cmd/sim 与 cmd/wwgame 调用，不改存档、不绘制像素，也不改变 2.6 的 wasm 导出列表。
func DebugScreen(name string, showRegions bool) bool {
	if !st.ready || (name != "" && name != "test" && name != "flow" && !screens.Valid(name)) {
		return false
	}
	if name != "" {
		if name == "flow" {
			name = "" // 回到正式流程（供 cmd/sim 生成流程截图）
		}
		st.dbgScreen = name
	}
	st.showRegions = showRegions
	st.dbg.ShowRegions = showRegions
	return true
}

// SetViewport 设置物理屏幕与安全区（物理像素）。
func SetViewport(physW, physH, safeX, safeY, safeW, safeH int32) {
	vp = computeViewport(physW, physH, safeX, safeY, safeW, safeH)
	st.scr.viewportChanged()
}

// Frame 推进动画并重绘；dt 截断到 [0, 100] 毫秒。
func Frame(dtMs int32) {
	if dtMs < 0 {
		dtMs = 0
	}
	if dtMs > maxDtMs {
		dtMs = maxDtMs
	}
	if !st.ready {
		fb.Clear(render.Outline)
		return
	}
	st.clockMs += int64(dtMs)
	if st.dbgScreen == "test" {
		st.scr.draw(&st, fb)
		if st.showRegions {
			screens.DrawRegions(&st.dbg)
		}
		return
	}
	if st.dbgScreen != "" {
		screens.Draw(st.dbgScreen, &st.dbg)
		return
	}
	st.dbg.Grain = st.ui.Grain // 设置弹窗里切换颗粒开关后立即生效
	advance(dtMs)
	screens.DrawFlow(&st.dbg)
}

// DebugReloadConfig 是 F5 的仅调试入口（2.10、A186）：平台层负责读磁盘，
// app 只重建配置 / 布局 / 假数据 / 质感表并刷新 ViewModel；字体仍是内嵌的 font.bin。
// cmd/wwgame-wasm 与 game.js 不调用，2.6 导出表不变。
func DebugReloadConfig(files map[string][]byte) bool {
	if !st.ready {
		return false
	}
	cfg, err := core.LoadConfig(files)
	if err != nil {
		return false
	}
	layout, mock, err := loadDebugUI(&cfg, files)
	if err != nil {
		return false
	}
	st.cfg = cfg
	st.cfg.Balance.DailyCupsEnabled = st.cfg.Balance.LiveDailyCupsEnabled
	st.cfg.Balance.PaydayWeekday = st.cfg.Balance.LivePaydayWeekday
	st.cfg.Balance.ReputationEnabled = st.cfg.Balance.LiveReputationEnabled
	st.cfg.Balance.FatigueEnabled = st.cfg.Balance.LiveFatigueEnabled
	st.cfg.Balance.OrderWeightsLive = st.cfg.Balance.LiveOrderWeightsEnabled
	st.cfg.Balance.MenuEnabled = st.cfg.Balance.LiveMenuEnabled
	st.cfg.Balance.LoyaltyEnabled = st.cfg.Balance.LiveLoyaltyEnabled
	st.cfg.Balance.CareerEnabled = st.cfg.Balance.LiveCareerEnabled
	st.dbg.Lines = cfg.Lines
	st.dbg.Layout = layout
	st.dbg.Mock = mock
	st.dbg.Effects = render.NewEffects(layout.GrainStrength, layout.VignetteRadius)
	buildView()
	return true
}

// Framebuffer 返回 480×270×4 字节的 RGBA 帧缓冲；地址在整个生命周期内不变。
func Framebuffer() []byte { return fb.Pix }

// BlitRect 返回帧缓冲放大后在屏幕上的物理像素矩形。
func BlitRect() (x, y, w, h int32) { return vp.blit() }

// Pointer 转发指针事件：kind 0 按下、1 移动、2 抬起；坐标为物理像素。画面外的事件忽略。
func Pointer(kind int32, physX, physY int32) {
	if !st.ready {
		return
	}
	x, y, ok := vp.toLogical(physX, physY)
	if !ok {
		if kind == pointerUp {
			st.ptrDown = false
		}
		return
	}
	st.hasPtr, st.ptrX, st.ptrY = true, x, y
	switch kind {
	case pointerDown, pointerMove:
		st.hoverX, st.hoverY = x, y
		if h, ok := hitTest(x, y); ok {
			st.hoverText = h.Tooltip
		} else {
			st.hoverText = ""
		}
		if st.dbg.View != nil {
			st.dbg.View.Tooltip = st.hoverText
			st.dbg.View.TooltipX, st.dbg.View.TooltipY = x, y
		}
		if kind == pointerDown {
			st.ptrDown = true
			st.clicks++
			st.dirty = true
			click(x, y)
			if st.dbg.View != nil {
				st.dbg.View.Tooltip = st.hoverText
				st.dbg.View.TooltipX, st.dbg.View.TooltipY = x, y
			}
		}
	case pointerUp:
		st.ptrDown = false
		st.hoverText = ""
		if st.dbg.View != nil {
			st.dbg.View.Tooltip = ""
		}
	}
	st.scr.pointerChanged()
}

// SaveDirty 报告是否有待写的存档。
func SaveDirty() bool { return st.dirty }

// SaveData 返回当前存档（只含 ASCII）。返回的切片在下一次调用 SaveData 前保持有效。
func SaveData() []byte {
	if st.flow.hasGame {
		st.saveData = encodeSave(&st.flow.game, st.ui)
	} else {
		st.saveData = encodeSave(nil, st.ui)
	}
	return st.saveData
}

// SaveAck 平台层写完存档后调用。
func SaveAck() { st.dirty = false }

// DebugSimHash 用 seed 开局，按默认操作跑 weeks 周，返回 core.StateHash（B-3 用）。
func DebugSimHash(seed uint32, weeks int32) uint64 {
	if !st.ready {
		return 0
	}
	return DebugSimHashDays(seed, weeks*st.cfg.Balance.DaysPerWeek)
}

// DebugSimHashDays 同 DebugSimHash，但按天数推进（AdvanceDay 调用 days 次，已结束则停），
// 供 checkwasm hash 定位第一个不同的天（ASSUMPTIONS A110）。
func DebugSimHashDays(seed uint32, days int32) uint64 {
	if !st.ready {
		return 0
	}
	cfg := &st.cfg
	s := core.CreateGame(seed, cfg)
	for i := int32(0); i < days && s.Phase != core.PhaseEnded; i++ {
		s = core.AdvanceDay(&s, cfg)
	}
	return core.StateHash(&s)
}
