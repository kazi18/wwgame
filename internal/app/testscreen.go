package app

import (
	"strconv"
	"strings"

	"wwgame/internal/render"
)

// S1 测试画面（spec 7.5 S1 第 2 条）：16 色色条、一行中文标题（来自 lines.json）、
// 指针十字、点击计数（写进存档）。另画 1 像素边框、心跳方块与一行调试信息，便于检查整数倍缩放与帧循环。
const (
	keyTitle  = "game.title"
	keyClicks = "debug.clicks"
	varN      = "{n}"
	hexDigits = "0123456789ABCDEF"

	titleScale  = 2
	titleY      = 14
	stripX      = 16
	stripY      = 52
	barW        = 28
	barH        = 56
	labelY      = stripY + barH + 4
	smallTitleY = 136
	sampleText  = "0123456789 AaBbCc #1b1420"
	clicksY     = 160
	clicksScale = 2
	debugY      = 250
	beatX       = 460
	beatY       = 12
	beatSize    = 8
	beatHalfMs  = 500
	crossArm    = 5
)

type testScreen struct {
	title       string
	clicksTpl   string
	clicksShown int32
	clicksText  string
	debugDirty  bool
	debugText   string
	debugBuf    []byte
}

func (t *testScreen) init(s *state) {
	*t = testScreen{
		title:       s.cfg.Lines[keyTitle],
		clicksTpl:   s.cfg.Lines[keyClicks],
		clicksShown: -1,
		debugDirty:  true,
		debugBuf:    make([]byte, 0, 64),
	}
}

func (t *testScreen) viewportChanged() { t.debugDirty = true }
func (t *testScreen) pointerChanged()  { t.debugDirty = true }

func (t *testScreen) draw(s *state, f *render.Frame) {
	font := s.font
	f.Clear(render.PanelDark)
	f.StrokeRect(0, 0, render.W, render.H, render.Gold)

	f.Text(font, (render.W-font.Measure(t.title, titleScale))/2, titleY, t.title, render.Milk, titleScale)

	f.StrokeRect(stripX-1, stripY-1, render.PaletteSize*barW+2, barH+2, render.Milk)
	for i, c := range render.Palette {
		x := stripX + i*barW
		f.FillRect(x, stripY, barW, barH, c)
		f.Text(font, x+(barW-font.Advance(rune(hexDigits[i])))/2, labelY, hexDigits[i:i+1], render.Milk, 1)
	}

	x := f.Text(font, stripX, smallTitleY, t.title, render.Cream, 1)
	f.Text(font, x+font.CellH, smallTitleY, sampleText, render.Latte, 1)

	if s.ui.Clicks != t.clicksShown {
		t.clicksShown = s.ui.Clicks
		t.clicksText = strings.Replace(t.clicksTpl, varN, strconv.Itoa(int(s.ui.Clicks)), 1)
	}
	f.Text(font, stripX, clicksY, t.clicksText, render.Milk, clicksScale)

	if t.debugDirty {
		t.debugDirty = false
		bx, by, bw, bh := vp.blit()
		b := t.debugBuf[:0]
		b = append(b, "scale "...)
		b = strconv.AppendInt(b, int64(vp.scale), 10)
		b = append(b, "  blit "...)
		b = strconv.AppendInt(b, int64(bx), 10)
		b = append(b, ',')
		b = strconv.AppendInt(b, int64(by), 10)
		b = append(b, ' ')
		b = strconv.AppendInt(b, int64(bw), 10)
		b = append(b, 'x')
		b = strconv.AppendInt(b, int64(bh), 10)
		if s.hasPtr {
			b = append(b, "  ptr "...)
			b = strconv.AppendInt(b, int64(s.ptrX), 10)
			b = append(b, ',')
			b = strconv.AppendInt(b, int64(s.ptrY), 10)
		}
		t.debugBuf = b
		t.debugText = string(b)
	}
	f.Text(font, stripX, debugY, t.debugText, render.Gray, 1)

	beat := render.DarkMint
	if (s.clockMs/beatHalfMs)%2 == 1 {
		beat = render.Mint
	}
	f.FillRect(beatX, beatY, beatSize, beatSize, beat)

	if s.hasPtr {
		f.HLine(1, s.ptrY, render.W-2, render.Gray)
		f.VLine(s.ptrX, 1, render.H-2, render.Gray)
		c := render.Tomato
		if s.ptrDown {
			c = render.Gold
		}
		f.FillRect(s.ptrX-crossArm, s.ptrY-1, 2*crossArm+1, 3, c)
		f.FillRect(s.ptrX-1, s.ptrY-crossArm, 3, 2*crossArm+1, c)
		f.Set(s.ptrX, s.ptrY, render.Outline)
	}
}
