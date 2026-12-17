package screens

// S9 / 5.9：把"小屏 scale=2 下的命中区域"变成可自动检查的断言。
// 全部命中矩形扩 hitPad 后必须 ≥ minHit×minHit、落在 480×270 帧缓冲内；
// 同排按钮的中心点只能命中自己，不会被相邻按钮的扩大命中区吃掉。

import (
	"testing"

	"wwgame/internal/render"
)

func TestHitRectPadAndMinSize(t *testing.T) {
	l := testContext(t, false).Layout
	got := HitRect(Rect{100, 100, 4, 4}, l)
	want := Rect{100 - l.HitPad, 100 - l.HitPad, l.MinHit, l.MinHit}
	if got != want {
		t.Errorf("HitRect(4x4) = %+v, want %+v", got, want)
	}
	big := HitRect(Rect{100, 100, 40, 40}, l)
	if big.W != 40+2*l.HitPad || big.H != 40+2*l.HitPad {
		t.Errorf("大按钮扩 pad 后 = %+v", big)
	}
}

// 订单按钮文案必须完整放得下：未完成时「指定员工 / 下一单 / 打烊」，完成后「查看账本 / 打烊」。
func TestOrderButtonLabelsFit(t *testing.T) {
	c := testContext(t, false)
	left, right := OrderTopRects(c.Layout)
	rects := []Rect{left, right, OrderBottomRect(c.Layout), OrderLedgerRect(c.Layout)}
	keys := [4]string{"ui.order.pick", "ui.order.next", "ui.order.finish", "ui.order.sales"}
	for i, r := range rects {
		label := c.Lines[keys[i]]
		w := c.Font.Measure(label, 1)
		if w > r.W-4 {
			t.Errorf("%s = %q 宽 %dpx，按钮只有 %dpx 可用", keys[i], label, w, r.W-4)
		}
	}
}

func TestAllHitGroupsMeetMinSize(t *testing.T) {
	l := testContext(t, false).Layout
	start, cont := TitleStartRects(l, l.Popup)
	cards, book := ActionSmallRects(l)
	calDays := CalendarDayRects(l)
	raiseRects := RaiseOptionRects(l)
	left, right := PopupFooterRects(l)
	groups := map[string][]Rect{
		"titleKeys":     TitleKeyRects(l, l.Popup),
		"titleStart":    {start, cont},
		"dialogOptions": DialogOptionRects(l, l.DialogMaxOptions),
		"actionSmall":   {cards, book},
		"actionMain":    {ActionMainRect(l)},
		"orderButtons":  SpeedRects(l),
		"orderBottom":   {OrderBottomRect(l), OrderLedgerRect(l)},
		"calendarDay":   calDays[:],
		"calendarBtn":   {CalendarButtonRect(l)},
		"menuButton":    {MenuButtonRect(l)},
		"tv":            {TVRect(l)},
		"raiseOptions":  raiseRects[:],
		"staffIcons":    StaffIconRects(l, l.StaffRowsMax),
		"staffNames":    StaffNameRects(l, l.StaffRowsMax),
		"newsRows":      NewsRowRects(l, 3),
		"popupFooter":   {left, right},
		"popupButtons":  PopupButtonRects(l, 3),
		"popupRows":     PopupRowRects(l, 5),
		"gear":          {GearRect(l)},
	}
	for name, group := range groups {
		if len(group) == 0 {
			t.Errorf("%s 没有命中区", name)
			continue
		}
		for i, r := range group {
			h := HitRect(r, l)
			if h.W < l.MinHit || h.H < l.MinHit {
				t.Errorf("%s[%d] 扩 pad 后只有 %d×%d，小于 minHit=%d",
					name, i, h.W, h.H, l.MinHit)
			}
			if h.X < 0 || h.Y < 0 || h.X+h.W > render.W || h.Y+h.H > render.H {
				t.Errorf("%s[%d] 命中区越出帧缓冲：%+v", name, i, h)
			}
		}
	}

	// 同排按钮：中心点不得落进其它按钮的扩大命中区。
	rowGroups := []string{
		"titleKeys", "titleStart", "dialogOptions",
		"actionSmall", "orderButtons", "orderBottom", "calendarDay", "raiseOptions",
		"popupFooter", "popupButtons",
	}
	for _, name := range rowGroups {
		group := groups[name]
		for i, r := range group {
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			for j, other := range group {
				if j == i {
					continue
				}
				h := HitRect(other, l)
				if cx >= h.X && cx < h.X+h.W && cy >= h.Y && cy < h.Y+h.H {
					t.Errorf("%s[%d] 中心 (%d,%d) 被 %s[%d] 的扩大命中区覆盖",
						name, i, cx, cy, name, j)
				}
			}
		}
	}
}
