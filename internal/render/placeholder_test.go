package render

import "testing"

// 占位图（5.7）只能使用 5.5 的 16 色。
func TestPlaceholderPaletteOnly(t *testing.T) {
	f := NewFrame()
	f.Clear(Cream)
	f.PlaceholderBackground(0, 0, 320, 172)
	f.PlaceholderCounter(0, 132, 320, 40)
	f.PlaceholderDog(24, 60, 64, 80, Coffee)
	f.PlaceholderNPC(128, 60, 64, 80, DarkMint)
	f.PlaceholderIcon(0, 0, 8, Gold)
	f.PlaceholderCustomer(200, 100, Mint)
	f.Dim(0, 0, W, H)
	for i := 0; i < len(f.Pix); i += 4 {
		got := Color{R: f.Pix[i], G: f.Pix[i+1], B: f.Pix[i+2], A: f.Pix[i+3]}
		ok := false
		for _, c := range Palette {
			if c == got {
				ok = true
				break
			}
		}
		if !ok {
			t.Fatalf("像素 %d 不在 16 色调色板里：%+v", i/4, got)
		}
	}
}

func TestPlaceholderDogBounds(t *testing.T) {
	f := NewFrame()
	f.Clear(Outline)
	f.PlaceholderDog(24, 60, 64, 80, Coffee)
	if f.At(23, 60) != Outline || f.At(24+64, 60) != Outline {
		t.Error("狗立绘应限制在 64×80 内")
	}
	if f.At(24+32, 60+80) != Outline {
		t.Error("狗立绘不应超出高度")
	}
}

func TestColorByHex(t *testing.T) {
	if c, ok := ColorByHex("#8a5a3c"); !ok || c != Coffee {
		t.Errorf("breeds.json 的品种色应映射到 16 色：%+v %v", c, ok)
	}
	for _, bad := range []string{"#ffffff", "8a5a3c", "#zzzzzz", ""} {
		if _, ok := ColorByHex(bad); ok {
			t.Errorf("%q 不应在调色板里", bad)
		}
	}
}

func TestDimChangesHalfPixels(t *testing.T) {
	f := NewFrame()
	f.Clear(Milk)
	f.Dim(0, 0, 2, 2)
	if f.At(0, 0) != Night || f.At(1, 1) != Night ||
		f.At(1, 0) != Milk || f.At(0, 1) != Milk {
		t.Error("压暗应是 50% 夜色棋盘，且只用调色板颜色")
	}
}
