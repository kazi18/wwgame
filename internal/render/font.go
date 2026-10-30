package render

import (
	"encoding/binary"
	"errors"
	"sort"
)

// 位图字体（spec 5.1）：tools/bakefont 生成的 font.bin，格式见该工具的包注释。
const (
	fontMagic      = "WWF1"
	fontHeaderSize = 12
	fontRecFixed   = 6
	fontRowBits    = 16
	// FallbackRune 是字体里没有的字的替代字形：U+FF1F 全角问号（写成码点，避免非 ASCII 字面量，B-7）。
	FallbackRune rune = 0xFF1F
)

var errFontFormat = errors.New("render: bad font.bin")

// Font 是解析后的 1 位位图字体。所有切片在 LoadFont 时一次分配，绘制时不再分配。
type Font struct {
	CellH    int // 字形格高度 = 字号（12）
	Baseline int
	runes    []rune
	widths   []uint8
	rows     []uint16 // len = len(runes) × CellH
	fallback int
}

// LoadFont 解析 font.bin。
func LoadFont(b []byte) (*Font, error) {
	if len(b) < fontHeaderSize || string(b[:4]) != fontMagic {
		return nil, errFontFormat
	}
	cellH := int(b[4])
	n := int(binary.LittleEndian.Uint32(b[8:12]))
	rec := fontRecFixed + 2*cellH
	if cellH <= 0 || len(b) != fontHeaderSize+n*rec {
		return nil, errFontFormat
	}
	f := &Font{
		CellH:    cellH,
		Baseline: int(b[5]),
		runes:    make([]rune, n),
		widths:   make([]uint8, n),
		rows:     make([]uint16, n*cellH),
		fallback: -1,
	}
	for i := 0; i < n; i++ {
		p := b[fontHeaderSize+i*rec:]
		f.runes[i] = rune(binary.LittleEndian.Uint32(p))
		f.widths[i] = p[4]
		if i > 0 && f.runes[i] <= f.runes[i-1] {
			return nil, errFontFormat
		}
		for y := 0; y < cellH; y++ {
			f.rows[i*cellH+y] = binary.LittleEndian.Uint16(p[fontRecFixed+2*y:])
		}
	}
	f.fallback = f.index(FallbackRune)
	return f, nil
}

func (f *Font) index(r rune) int {
	i := sort.Search(len(f.runes), func(i int) bool { return f.runes[i] >= r })
	if i < len(f.runes) && f.runes[i] == r {
		return i
	}
	return -1
}

// Has 报告字体里是否有 r。
func (f *Font) Has(r rune) bool { return f.index(r) >= 0 }

func (f *Font) glyph(r rune) int {
	if i := f.index(r); i >= 0 {
		return i
	}
	return f.fallback
}

// Advance 返回 r 的步进宽度（1 倍）；没有的字按替代字形算。
func (f *Font) Advance(r rune) int {
	i := f.glyph(r)
	if i < 0 {
		return 0
	}
	return int(f.widths[i])
}

// Measure 返回 s 在 scale 倍下的宽度（像素）。
func (f *Font) Measure(s string, scale int) int {
	w := 0
	for _, r := range s {
		w += f.Advance(r)
	}
	return w * scale
}

// Text 在 (x, y) 处（左上角）画 s，scale 为整数倍（24px 标题 = 12px 字形 × 2，5.1）。
// 返回画完后的 x。字体里没有的字画成全角问号。
func (fr *Frame) Text(f *Font, x, y int, s string, c Color, scale int) int {
	if scale < 1 {
		scale = 1
	}
	for _, r := range s {
		i := f.glyph(r)
		if i < 0 {
			continue
		}
		w := int(f.widths[i])
		base := i * f.CellH
		for gy := 0; gy < f.CellH; gy++ {
			row := f.rows[base+gy]
			if row == 0 {
				continue
			}
			for gx := 0; gx < w; gx++ {
				if row&(1<<(fontRowBits-1-gx)) != 0 {
					if scale == 1 {
						fr.Set(x+gx, y+gy, c)
					} else {
						fr.FillRect(x+gx*scale, y+gy*scale, scale, scale, c)
					}
				}
			}
		}
		x += w * scale
	}
	return x
}
