package render

// Color 是一个 RGBA 像素。
type Color struct{ R, G, B, A uint8 }

func rgb(v uint32) Color {
	return Color{uint8(v >> 16), uint8(v >> 8), uint8(v), 0xff}
}

// 调色板（spec 5.5）。顺序与 config/ui.json 的 palette 一致，由 render_test 校验。
var (
	Outline   = rgb(0x1b1420) // 描边 / 最深底色；画面外的填充色
	PanelDark = rgb(0x3a2a32) // 深棕紫（面板底）
	DarkBrown = rgb(0x5c3d2e) // 深咖啡
	Coffee    = rgb(0x8a5a3c) // 咖啡
	Caramel   = rgb(0xc08552) // 焦糖
	Latte     = rgb(0xe3b27a) // 拿铁
	Cream     = rgb(0xf5e6c8) // 奶油（墙面、正文底）
	Pink      = rgb(0xf0a6a0) // 粉
	Milk      = rgb(0xfff8ec) // 牛奶白（高光）
	Mint      = rgb(0x7fbfa4) // 薄荷（上班、正向）
	DarkMint  = rgb(0x4e8a74) // 深薄荷
	Tomato    = rgb(0xe86a5c) // 番茄红（⚠️、支出、心情低）
	Gold      = rgb(0xf2c14e) // 金币金（💡、收入、3★）
	NewsBlue  = rgb(0x6c8fd1) // 晨报蓝（📰）
	Gray      = rgb(0x9a8c98) // 灰（休息、禁用）
	Night     = rgb(0x2b2440) // 夜色（打烊叠加）
)

// PaletteSize 是调色板颜色数。
const PaletteSize = 16

// Palette 按 5.5 / ui.json 的顺序列出 16 色（只读）。
var Palette = [PaletteSize]Color{
	Outline, PanelDark, DarkBrown, Coffee, Caramel, Latte, Cream, Pink,
	Milk, Mint, DarkMint, Tomato, Gold, NewsBlue, Gray, Night,
}

// ColorByHex 把 "#rrggbb" 映射到 5.5 的 16 色；不在调色板里返回 false。
// app 层用它把 breeds.json 的 color 传给占位图，render 仍不依赖 config。
func ColorByHex(s string) (Color, bool) {
	if len(s) != 7 || s[0] != '#' {
		return Color{}, false
	}
	v := uint32(0)
	for i := 1; i < len(s); i++ {
		d := hexDigit(s[i])
		if d < 0 {
			return Color{}, false
		}
		v = v<<4 | uint32(d)
	}
	want := rgb(v)
	for _, c := range Palette {
		if c == want {
			return c, true
		}
	}
	return Color{}, false
}

func hexDigit(b byte) int {
	switch {
	case b >= '0' && b <= '9':
		return int(b - '0')
	case b >= 'a' && b <= 'f':
		return int(b-'a') + 10
	case b >= 'A' && b <= 'F':
		return int(b-'A') + 10
	}
	return -1
}
