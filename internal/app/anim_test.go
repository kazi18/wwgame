package app

// S8 的 8 种动画与质感开关（spec 5.5、5.7；A181–A187）：
// 这些用例直接驱动 advance，验证逐帧字段变化、Frame 0 分配与叠加层只用 16 色。

import (
	"bytes"
	"testing"

	"wwgame/internal/app/screens"
	"wwgame/internal/core"
	"wwgame/internal/render"
)

func animState(t *testing.T) {
	t.Helper()
	mustInit(t, nil)
	StartSeed(7)
	clickHitByID(t, "popup.ok") // 关掉第 1 天开业须知
}

// #1 访客走入 + #2 说话帧 + #3 打字机（直接构造 View，避免依赖访客随机序列）。
func TestAnimVisitorWalkTalkTypewriter(t *testing.T) {
	animState(t)
	v := st.dbg.View
	v.ShowVisitor, v.DialogText, v.TypeChars = true, "hello", 0
	st.flow.visitorPhase, st.flow.visitorMs, st.flow.typeMs, st.flow.talkMs = vpWalkIn, 0, 0, 0
	l := st.dbg.Layout

	advance(100)
	if v.VisitorX != l.VisitorDoorX || v.VisitorFrame != 0 {
		t.Errorf("走路第 1 帧：x=%d frame=%d", v.VisitorX, v.VisitorFrame)
	}
	advance(300)
	if v.VisitorX != l.VisitorCounterX {
		t.Errorf("走路后半程应到柜台：x=%d", v.VisitorX)
	}
	for i := 0; i < 20; i++ {
		advance(100)
	}
	// 等待阶段按 S7 约定用 -1 表示全文（非访客画面也如此）。
	if v.TypeChars != -1 && v.TypeChars != len(v.DialogText) {
		t.Errorf("打字机应打完：chars=%d", v.TypeChars)
	}
	if st.flow.visitorPhase != vpWaiting {
		t.Errorf("打完应进入等待：phase=%d", st.flow.visitorPhase)
	}
	st.flow.typeChars = -1
	advance(16)
	if v.TypeChars != -1 {
		t.Error("点击对话框应立即显示全文")
	}
}

// #4 逐单客人 + #5 飘字 + #6 金币滚动 + #8 打烊分步。
func TestAnimOrderGoldFloatAndClose(t *testing.T) {
	animState(t)
	answerVisitorsByPointer(t, 12)
	if !applyAction(core.Action{Type: core.ActOpenShop}) {
		t.Fatalf("openShop 失败：%s", st.flow.lastReason)
	}
	v := st.dbg.View
	if !v.CustomerShow {
		t.Skip("这一天没有订单")
	}
	x0 := v.CustomerX
	advance(400)
	if v.CustomerX == x0 {
		t.Error("#4 客人应逐帧从门口向柜台移动")
	}

	// #5：serve 后上一单出现飘字，超时自动收起
	if len(st.flow.pickIDs) > 0 {
		if !applyAction(core.Action{
			Type: core.ActServe, OrderIndex: int32(firstOpenOrder(&st.flow.game)),
			DogID: st.flow.pickIDs[0],
		}) {
			t.Fatalf("serve 失败：%s", st.flow.lastReason)
		}
		v = st.dbg.View
		if !v.FloatShow || v.FloatText == "" {
			t.Error("#5 serve 后应显示出品飘字")
		}
		advance(200)
		if v.FloatY >= 0 {
			t.Error("#5 飘字应向上移动")
		}
		for i := 0; i < 10; i++ {
			advance(100)
		}
		if v.FloatShow {
			t.Error("#5 超过 floatMs 后应收起")
		}
	}

	// #6：金币文本按步号从预格式化数组取值
	steps := st.dbg.Layout.Anim.GoldSteps
	v.GoldSteps = make([]string, 0, steps)
	for i := 0; i < steps; i++ {
		v.GoldSteps = append(v.GoldSteps, "gold")
	}
	st.flow.goldMs = 0
	advance(100)
	if v.GoldText == "" {
		t.Error("#6 应显示金币滚动文本")
	}

	// #8：打烊分步棋盘
	if !applyAction(core.Action{Type: core.ActFinishDay}) {
		t.Fatalf("finishDay 失败：%s", st.flow.lastReason)
	}
	v = st.dbg.View
	for i := 0; i < 10; i++ {
		advance(100)
	}
	if v.CloseStep != st.dbg.Layout.Anim.CloseSteps {
		t.Errorf("#8 打烊应到最终步：step=%d", v.CloseStep)
	}
}

// #7 弹窗落下：打开时偏移为负，动画结束后归零。
func TestAnimPopupDrop(t *testing.T) {
	animState(t)
	st.flow.popup = popCards
	buildView()
	v := st.dbg.View
	advance(16)
	if v.PopupOffset >= 0 {
		t.Errorf("#7 弹窗应从上方落下：offset=%d", v.PopupOffset)
	}
	for i := 0; i < 10; i++ {
		advance(100)
	}
	if v.PopupOffset != 0 {
		t.Errorf("#7 落定后偏移应为 0：%d", v.PopupOffset)
	}
}

func TestArtViewUsesExistingFrameClockAndOrder(t *testing.T) {
	animState(t)
	st.flow.popup = popNews
	st.flow.game.Visitors = []core.Visitor{{Sprite: core.SpriteFoxHunter}}
	st.flow.visitorIndex = 0
	buildView()
	v := st.dbg.View
	if v.VisitorSprite != core.SpriteFoxHunter || v.VisitorMark != st.cfg.Lines["ui.npc.fox_hunter"] {
		t.Errorf("view visitor sprite = %q, mark = %q", v.VisitorSprite, v.VisitorMark)
	}
	if v.Popup.Paper != screens.PaperNews {
		t.Errorf("news popup paper = %q", v.Popup.Paper)
	}
	st.flow.popup = popLedger
	buildView()
	if st.dbg.View.Popup.Paper != screens.PaperLedger {
		t.Errorf("ledger popup paper = %q", st.dbg.View.Popup.Paper)
	}
	step := int64(st.dbg.Layout.Anim.WalkMs)
	st.clockMs = step - 1
	Frame(0)
	if st.dbg.View.AmbientFrame != 0 {
		t.Error("ambient sprite switched early")
	}
	Frame(1)
	if st.dbg.View.AmbientFrame != 1 {
		t.Error("ambient sprite did not advance with Frame")
	}
	st.clockMs = 2*step - 1
	Frame(1)
	if st.dbg.View.AmbientFrame != 0 {
		t.Error("ambient sprite did not loop")
	}

	f := &st.flow
	f.game.Today.Timeline = []core.Sale{
		{Drink: "latte", Assigned: true}, {Drink: "latte", Assigned: true},
		{Drink: "latte", Assigned: true}, {Drink: "latte", Assigned: true}, {Drink: "latte", Assigned: true},
	}
	before := f.game.RngState
	for i := range f.game.Today.Timeline {
		f.orderIndex = i
		v := &screens.View{}
		buildOrderView(f, v)
		want, fallback := screens.CustomerSprites(f.game.Seed, f.game.Day, i)
		if v.CustomerSprite != want || v.CustomerFallback != fallback || v.OrderDrinkSprite != "drink_latte" {
			t.Errorf("order %d uses %q, fallback %q and %q", i, v.CustomerSprite, v.CustomerFallback, v.OrderDrinkSprite)
		}
		rebuilt := &screens.View{}
		buildOrderView(f, rebuilt)
		if rebuilt.CustomerSprite != v.CustomerSprite || rebuilt.CustomerFallback != v.CustomerFallback {
			t.Errorf("order %d changed appearance on rebuild", i)
		}
	}
	if f.game.RngState != before {
		t.Error("building the order view advanced the gameplay RNG")
	}
}

func TestLostCustomerTurnsThenDisappears(t *testing.T) {
	animState(t)
	f := &st.flow
	f.game.Today.Timeline = []core.Sale{{Lost: core.LostBusy}}
	f.orderIndex, f.screen = 0, scrOpen
	buildView()
	v, l := st.dbg.View, st.dbg.Layout
	want := v.CustomerSprite
	walk := int32(l.Anim.WalkMs)
	advance(walk/2 - 1)
	if !v.CustomerShow || v.CustomerTurn || v.CustomerX != l.VisitorDoorX {
		t.Fatalf("before midpoint: show=%v turn=%v x=%d", v.CustomerShow, v.CustomerTurn, v.CustomerX)
	}
	advance(1)
	if !v.CustomerShow || !v.CustomerTurn || v.CustomerX != (l.VisitorDoorX+l.VisitorCounterX)/2 || v.CustomerSprite != want {
		t.Fatalf("at midpoint: show=%v turn=%v x=%d sprite=%q", v.CustomerShow, v.CustomerTurn, v.CustomerX, v.CustomerSprite)
	}
	advance(walk - walk/2)
	if v.CustomerShow || !v.OrderLost {
		t.Fatalf("after walk: show=%v lost order=%v", v.CustomerShow, v.OrderLost)
	}
}

// 颗粒 / 暗角开关生效，且叠加后整帧仍只用 5.5 的 16 色（A181）。
func TestGrainToggleOnlyUsesPalette(t *testing.T) {
	animState(t)
	SetViewport(960, 540, 0, 0, 960, 540)
	st.ui.Grain = true
	Frame(16)
	on := append([]byte(nil), Framebuffer()...)
	st.ui.Grain = false
	Frame(16)
	off := append([]byte(nil), Framebuffer()...)
	if bytes.Equal(on, off) {
		t.Error("颗粒 / 暗角开关应改变画面")
	}
	for i := 0; i < len(on); i += 4 {
		got := render.Color{R: on[i], G: on[i+1], B: on[i+2], A: on[i+3]}
		ok := false
		for _, c := range render.Palette {
			if c == got {
				ok = true
				break
			}
		}
		if !ok {
			t.Fatalf("叠加后出现调色板外的颜色 %v", got)
		}
	}
}
