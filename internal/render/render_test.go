package render

import (
	"encoding/json"
	"fmt"
	"testing"

	"wwgame/config"
	"wwgame/internal/res"
)

func TestPaletteMatchesUIConfig(t *testing.T) {
	b, err := config.FS.ReadFile("ui.json")
	if err != nil {
		t.Fatal(err)
	}
	var ui struct {
		Palette []string `json:"palette"`
	}
	if err := json.Unmarshal(b, &ui); err != nil {
		t.Fatal(err)
	}
	if len(ui.Palette) != PaletteSize {
		t.Fatalf("ui.json palette 有 %d 色, want %d", len(ui.Palette), PaletteSize)
	}
	for i, c := range Palette {
		if got := fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B); got != ui.Palette[i] || c.A != 0xff {
			t.Errorf("Palette[%d] = %s, ui.json = %s", i, got, ui.Palette[i])
		}
	}
}

func loadFont(t *testing.T) *Font {
	t.Helper()
	f, err := LoadFont(res.FontBin)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// lines.json 的全部文字都在字体里（运行时一侧的 B-5）。
func TestFontCoversLines(t *testing.T) {
	f := loadFont(t)
	b, err := config.FS.ReadFile("lines.json")
	if err != nil {
		t.Fatal(err)
	}
	var lines map[string]string
	if err := json.Unmarshal(b, &lines); err != nil {
		t.Fatal(err)
	}
	for k, s := range lines {
		for _, r := range s {
			if !f.Has(r) {
				t.Errorf("lines.json[%s] 的 %q 不在字体里", k, r)
			}
		}
	}
	if !f.Has(FallbackRune) {
		t.Error("字体缺少替代字形 ？")
	}
}

func TestFontMetricsAndDraw(t *testing.T) {
	f := loadFont(t)
	const px, half, full = 12, 6, 12
	if f.CellH != px {
		t.Fatalf("CellH = %d, want %d", f.CellH, px)
	}
	if f.Advance('8') != half || f.Advance('喵') != full {
		t.Errorf("数字 / 汉字宽度 = %d / %d, want %d / %d", f.Advance('8'), f.Advance('喵'), half, full)
	}
	if w := f.Measure("喵1", 2); w != (full+half)*2 {
		t.Errorf("Measure(喵1, 2) = %d", w)
	}
	if f.Advance('\u2212') != full { // 缺字按全角问号
		t.Errorf("缺字的步进 = %d, want %d", f.Advance('\u2212'), full)
	}

	fr := NewFrame()
	fr.Clear(Outline)
	end := fr.Text(f, 10, 10, "喵A", Milk, 1)
	if end != 10+full+half {
		t.Errorf("Text 返回 x = %d", end)
	}
	lit := 0
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			c := fr.At(x, y)
			switch c {
			case Milk:
				if x < 10 || x >= end || y < 10 || y >= 10+px {
					t.Fatalf("像素 (%d,%d) 画到了字形格外", x, y)
				}
				lit++
			case Outline:
			default:
				t.Fatalf("像素 (%d,%d) 出现调色板外的颜色 %v（应为 1 位位图）", x, y, c)
			}
		}
	}
	if lit == 0 {
		t.Fatal("文字没有画出任何像素")
	}

	fr.Clear(Outline)
	fr.Text(f, 0, 0, "喵", Milk, 2)
	lit2 := 0
	for y := 0; y < px*2; y++ {
		for x := 0; x < full*2; x++ {
			if fr.At(x, y) == Milk {
				lit2++
			}
		}
	}
	fr.Clear(Outline)
	fr.Text(f, 0, 0, "喵", Milk, 1)
	lit1 := 0
	for y := 0; y < px; y++ {
		for x := 0; x < full; x++ {
			if fr.At(x, y) == Milk {
				lit1++
			}
		}
	}
	if lit2 != lit1*4 {
		t.Errorf("2 倍字形像素 %d，应为 1 倍的 4 倍（%d）", lit2, lit1*4)
	}
}

func TestClipping(t *testing.T) {
	fr := NewFrame()
	fr.FillRect(-10, -10, W+20, H+20, Gold)
	fr.StrokeRect(W-1, H-1, 5, 5, Tomato)
	fr.Set(-1, 0, Tomato)
	fr.Set(W, 0, Tomato)
	if fr.At(0, 0) != Gold || fr.At(W-1, H-1) != Tomato {
		t.Error("裁剪后的边缘像素不对")
	}
	if len(fr.Pix) != W*H*4 {
		t.Errorf("帧缓冲长度 = %d", len(fr.Pix))
	}
}
