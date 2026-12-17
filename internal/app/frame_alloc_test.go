package app

// B-8（spec 6.3、7.5 S7）：稳定运行时 app.Frame 每帧堆分配 ≤20 次，
// 在早晨 / 营业 / 打烊三个画面各测一次。实现目标仍是 0 次（A153）。

import (
	"testing"

	"wwgame/internal/core"
)

func TestFrameAllocsMorningOpenEvening(t *testing.T) {
	cases := []struct {
		name  string
		setup func(t *testing.T)
	}{
		{"morning", func(t *testing.T) {
			mustInit(t, nil)
			StartSeed(7)
		}},
		{"open", func(t *testing.T) {
			mustInit(t, nil)
			StartSeed(7)
			clickHitByID(t, "popup.ok")
			if !applyAction(core.Action{Type: core.ActOpenShop}) {
				t.Fatal("openShop 失败")
			}
		}},
		{"open-served", func(t *testing.T) { // S7b：逐单指派后的营业画面
			mustInit(t, nil)
			StartSeed(7)
			clickHitByID(t, "popup.ok")
			if !applyAction(core.Action{Type: core.ActOpenShop}) {
				t.Fatal("openShop 失败")
			}
			idx := firstOpenOrder(&st.flow.game)
			if idx < len(st.flow.game.Today.Timeline) && len(st.flow.pickIDs) > 0 {
				applyAction(core.Action{
					Type: core.ActServe, OrderIndex: int32(idx), DogID: st.flow.pickIDs[0],
				})
			}
		}},
		{"evening", func(t *testing.T) {
			mustInit(t, nil)
			StartSeed(7)
			clickHitByID(t, "popup.ok")
			applyAction(core.Action{Type: core.ActOpenShop})
			if !applyAction(core.Action{Type: core.ActFinishDay}) {
				t.Fatal("finishDay 失败")
			}
		}},
		{"shop", func(t *testing.T) { // A250：老王商店弹窗带名片卡
			mustInit(t, nil)
			StartSeed(7)
			clickHitByID(t, "t0.skip")
			st.flow.popup = popShop
			buildView()
		}},
		{"popup-anim", func(t *testing.T) { // S8：#7 弹窗落下动画进行中
			mustInit(t, nil)
			StartSeed(7)
			clickHitByID(t, "popup.ok")
			st.flow.popup = popCards
			buildView()
		}},
		{"raise-tooltip", func(t *testing.T) { // v2.8：涨薪弹窗 + 悬停提示
			mustInit(t, nil)
			StartSeed(7)
			clickHitByID(t, "popup.ok")
			v28Visitor(t, core.VisitorRaise, core.LineRaise,
				[]string{core.OptRaiseAccept, core.OptRaiseRefuse})
			clickHitByID(t, "opt:0")
			st.hoverText = "获得 300 违约金"
			st.hoverX, st.hoverY = 100, 100
			buildView()
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			c.setup(t)
			SetViewport(1440, 810, 0, 0, 1440, 810)
			Frame(16)
			if n := testing.AllocsPerRun(50, func() { Frame(16) }); n > 20 {
				t.Errorf("%s：稳定帧堆分配 %v 次，B-8 要求 ≤20", c.name, n)
			}
		})
	}
}

func TestFrameAllocsStableNoAlloc(t *testing.T) {
	mustInit(t, nil)
	StartSeed(11)
	SetViewport(960, 540, 0, 0, 960, 540)
	Frame(16)
	if n := testing.AllocsPerRun(50, func() { Frame(16) }); n != 0 {
		t.Errorf("早晨稳定帧堆分配 %v 次, want 0", n)
	}
}
