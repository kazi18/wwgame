package app

// S9：5.9 的「最小屏幕按 scale = 2 设计」与 2.9 安全区的自动化回归。
// 帧缓冲恒为 480×270，视口只影响 BlitRect 与 Pointer 的物理→逻辑换算；
// 这里把每个命中区中心换算成物理坐标再验算回来，并用真实 Pointer 点一次齿轮。

import (
	"testing"

	"wwgame/internal/app/screens"
)

func TestSmallScreenPointerMapping(t *testing.T) {
	cases := []struct {
		name                 string
		w, h, sx, sy, sw, sh int32
	}{
		{"scale2", 1334, 750, 0, 0, 1334, 750},
		{"safeArea4", 2400, 1080, 88, 0, 2224, 1080},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mustInit(t, nil)
			StartSeed(7)
			clickHitByID(t, "popup.ok")
			SetViewport(tc.w, tc.h, tc.sx, tc.sy, tc.sw, tc.sh)
			v := st.dbg.View
			if v == nil || len(v.Hits) == 0 {
				t.Fatal("应有可点击的命中表")
			}
			if vp.scale < 1 {
				t.Fatalf("scale = %d", vp.scale)
			}
			for _, hit := range v.Hits {
				r := screens.HitRect(hit.R, st.dbg.Layout)
				cx, cy := r.X+r.W/2, r.Y+r.H/2
				px := vp.x + int32(cx)*vp.scale
				py := vp.y + int32(cy)*vp.scale
				lx, ly, ok := vp.toLogical(px, py)
				if !ok || lx != cx || ly != cy {
					t.Errorf("%s: 物理 (%d,%d) → 逻辑 (%d,%d,%v), want (%d,%d,true)",
						hit.ID, px, py, lx, ly, ok, cx, cy)
				}
				if _, found := hitTest(lx, ly); !found {
					t.Errorf("%s 的中心 (%d,%d) 应落在有效命中区内", hit.ID, lx, ly)
				}
			}
			if _, _, ok := vp.toLogical(vp.x-1, vp.y); ok {
				t.Error("画面外的指针事件应被忽略")
			}
		})
	}
}

func TestSmallScreenGearClick(t *testing.T) {
	mustInit(t, nil)
	StartSeed(7)
	clickHitByID(t, "popup.ok")
	SetViewport(1334, 750, 0, 0, 1334, 750)
	gear := screens.GearRect(st.dbg.Layout)
	px := vp.x + int32(gear.X+gear.W/2)*vp.scale
	py := vp.y + int32(gear.Y+gear.H/2)*vp.scale
	Pointer(pointerDown, px, py)
	if st.flow.popup != popSettings {
		t.Errorf("scale=2 下点齿轮应打开设置弹窗，实际 popup=%s", st.flow.popup)
	}
}
