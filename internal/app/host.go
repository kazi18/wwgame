// Package app 是屏幕流程与平台边界（spec 2.2、2.6）。两个平台的外壳只调用本文件导出的函数。
//
// 不做 IO、不做规则计算；文字一律取自 config/lines.json（5.8）。
// S6 起：Init(nil) 默认仍是 S1 测试画面；8 张静态布局由 DebugScreen 选择（S7 接流程时替换）。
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

	clockMs  int64
	hasPtr   bool
	ptrX     int
	ptrY     int
	ptrDown  bool
	saveData []byte

	scr testScreen

	dbgScreen   string // S6 静态画面名；空 = S1 测试画面（A137）
	showRegions bool   // F1 / --show-regions（A141）
	dbg         screens.Context
}

// fb 在包初始化时分配一次，之后地址不变（2.6）。
var (
	fb = render.NewFrame()
	vp = defaultViewport()
	st state
)

// Init 加载配置、字体与存档（save 可为 nil）。存档损坏或版本不符时丢弃，不算错误（4.5）。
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
	ui, _ := parseSave(save)
	layout, mock, err := loadDebugUI(&cfg)
	if err != nil {
		return err
	}
	st = state{
		ready: true, cfg: cfg, font: font, ui: ui,
		dbg: screens.Context{F: fb, Font: font, Lines: cfg.Lines, Layout: layout, Mock: mock},
	}
	st.scr.init(&st)
	return nil
}

// DebugScreen 是 S6 的调试入口（ASSUMPTIONS A136）：选择 8 张静态画面之一、开关 5.2 的区域框。
// name 为空时保持当前画面（默认仍是 S1 测试画面）；只由 cmd/sim 与 cmd/wwgame 调用，
// 不改存档、不绘制像素，也不改变 2.6 的 wasm 导出列表。
func DebugScreen(name string, showRegions bool) bool {
	if !st.ready || (name != "" && !screens.Valid(name)) {
		return false
	}
	if name != "" {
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
	if st.dbgScreen != "" {
		screens.Draw(st.dbgScreen, &st.dbg)
		return
	}
	st.scr.draw(&st, fb)
	if st.showRegions {
		screens.DrawRegions(&st.dbg)
	}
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
	case pointerDown:
		st.ptrDown = true
		st.ui.Clicks++
		st.dirty = true
	case pointerUp:
		st.ptrDown = false
	}
	st.scr.pointerChanged()
}

// SaveDirty 报告是否有待写的存档。
func SaveDirty() bool { return st.dirty }

// SaveData 返回当前存档（只含 ASCII）。返回的切片在下一次调用 SaveData 前保持有效。
func SaveData() []byte {
	st.saveData = encodeSave(st.ui)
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
