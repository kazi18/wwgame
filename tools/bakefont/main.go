// Command bakefont 把 fonts/ 下的像素字体烘焙成 1 位位图 internal/res/font.bin（spec 2.8、5.1、5.8、B-5）。
//
// 字符集 = config/*.json 中出现的全部字符（键和值）+ tools/bakefont/charset_extra.txt。
// 字体缺字、字形宽度不是 6 / 12、或出现半透明像素（没对齐像素网格）时报错退出。
// 挂在 internal/res/embed.go 的 //go:generate 上。
//
// font.bin 格式（小端）：
//
//	0..3   "WWF1"
//	4      cellH：字形格高度（像素）
//	5      baseline：基线在格内的行号（从顶部数）
//	6..7   保留，0
//	8..11  count：字形数（uint32）
//	之后 count 条记录，按码点升序，每条 4 + 1 + 1 + cellH×2 字节：
//	  rune uint32、advance uint8（像素）、保留 uint8、cellH 行 × uint16（bit 15 = 最左像素）
package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

const (
	fontFile   = "fonts/fusion-pixel-12px-monospaced-zh_hans.ttf"
	configDir  = "config"
	extraFile  = "tools/bakefont/charset_extra.txt"
	outFile    = "internal/res/font.bin"
	magic      = "WWF1"
	pixelSize  = 12
	halfWidth  = 6
	fullWidth  = 12
	maxWidth   = 16
	alphaOn    = 128 // ≥ 128 视为点亮
	grayLow    = 64  // 64 ≤ alpha < 192 视为半透明像素：字形没对齐网格
	grayHigh   = 192
	headerSize = 12
)

func main() {
	root, err := findRoot()
	if err != nil {
		fail(err)
	}
	out, n, err := Bake(root)
	if err != nil {
		fail(err)
	}
	if err := os.WriteFile(filepath.Join(root, outFile), out, 0o644); err != nil {
		fail(err)
	}
	fmt.Printf("[bakefont] %d 个字形 → %s（%d 字节）\n", n, outFile, len(out))
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "[bakefont] 错误：", err)
	os.Exit(1)
}

// Bake 收集字符集并烘焙，返回 font.bin 内容与字形数。
func Bake(root string) ([]byte, int, error) {
	chars, err := Charset(root)
	if err != nil {
		return nil, 0, err
	}
	ttf, err := os.ReadFile(filepath.Join(root, fontFile))
	if err != nil {
		return nil, 0, err
	}
	out, err := Render(ttf, chars)
	if err != nil {
		return nil, 0, err
	}
	return out, len(chars), nil
}

// Charset 返回需要烘焙的全部字符（升序、去重、不含控制字符）。
func Charset(root string) ([]rune, error) {
	set := map[rune]bool{}
	add := func(s string) {
		for _, r := range s {
			if r == utf8.RuneError || unicode.IsControl(r) {
				continue
			}
			set[r] = true
		}
	}
	files, err := filepath.Glob(filepath.Join(root, configDir, "*.json"))
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		var v any
		if err := json.Unmarshal(b, &v); err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
		walk(v, add)
	}
	extra, err := os.ReadFile(filepath.Join(root, extraFile))
	if err != nil {
		return nil, err
	}
	add(string(extra))
	out := make([]rune, 0, len(set))
	for r := range set {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out, nil
}

func walk(v any, add func(string)) {
	switch x := v.(type) {
	case string:
		add(x)
	case []any:
		for _, e := range x {
			walk(e, add)
		}
	case map[string]any:
		for k, e := range x {
			add(k)
			walk(e, add)
		}
	}
}

// Render 用 opentype 以 12px 栅格化 chars，输出 font.bin。
func Render(ttf []byte, chars []rune) ([]byte, error) {
	f, err := opentype.Parse(ttf)
	if err != nil {
		return nil, err
	}
	face, err := opentype.NewFace(f, &opentype.FaceOptions{Size: pixelSize, DPI: 72, Hinting: font.HintingNone})
	if err != nil {
		return nil, err
	}
	defer face.Close()
	m := face.Metrics()
	ascent, descent := m.Ascent.Round(), m.Descent.Round()
	cellH := ascent + descent
	if cellH != pixelSize {
		return nil, fmt.Errorf("字体行高 %d（ascent %d + descent %d），应为 %d", cellH, ascent, descent, pixelSize)
	}

	var buf sfnt.Buffer
	var missing, badWidth, gray []string
	var body bytes.Buffer
	cell := image.NewAlpha(image.Rect(0, 0, maxWidth, cellH))
	for _, r := range chars {
		idx, err := f.GlyphIndex(&buf, r)
		if err != nil {
			return nil, err
		}
		if idx == 0 && r != ' ' {
			missing = append(missing, describe(r))
			continue
		}
		adv, ok := face.GlyphAdvance(r)
		if !ok {
			missing = append(missing, describe(r))
			continue
		}
		w := adv.Round()
		if adv != fixed.I(w) || (w != halfWidth && w != fullWidth) {
			badWidth = append(badWidth, fmt.Sprintf("%s=%v", describe(r), adv))
			continue
		}
		draw.Draw(cell, cell.Bounds(), image.Transparent, image.Point{}, draw.Src)
		d := font.Drawer{Dst: cell, Src: image.Opaque, Face: face, Dot: fixed.P(0, ascent)}
		d.DrawString(string(r))

		var rec [6]byte
		binary.LittleEndian.PutUint32(rec[0:4], uint32(r))
		rec[4] = byte(w)
		body.Write(rec[:])
		isGray := false
		for y := 0; y < cellH; y++ {
			var row uint16
			for x := 0; x < maxWidth; x++ {
				a := cell.AlphaAt(x, y).A
				if a >= grayLow && a < grayHigh {
					isGray = true
				}
				if a >= alphaOn {
					if x >= w {
						isGray = true // 墨迹超出步进宽度
					}
					row |= 1 << (maxWidth - 1 - x)
				}
			}
			var rb [2]byte
			binary.LittleEndian.PutUint16(rb[:], row)
			body.Write(rb[:])
		}
		if isGray {
			gray = append(gray, describe(r))
		}
	}
	var errs []string
	if len(missing) > 0 {
		errs = append(errs, "字体缺字（B-5）："+strings.Join(missing, " "))
	}
	if len(badWidth) > 0 {
		errs = append(errs, "字形宽度不是 6 / 12："+strings.Join(badWidth, " "))
	}
	if len(gray) > 0 {
		errs = append(errs, "字形没对齐像素网格："+strings.Join(gray, " "))
	}
	if len(errs) > 0 {
		return nil, errors.New(strings.Join(errs, "\n"))
	}

	var out bytes.Buffer
	out.WriteString(magic)
	out.WriteByte(byte(cellH))
	out.WriteByte(byte(ascent))
	out.Write([]byte{0, 0})
	var cnt [4]byte
	binary.LittleEndian.PutUint32(cnt[:], uint32(len(chars)))
	out.Write(cnt[:])
	out.Write(body.Bytes())
	if out.Len() != headerSize+len(chars)*(6+2*cellH) {
		return nil, errors.New("内部错误：font.bin 长度不符")
	}
	return out.Bytes(), nil
}

func describe(r rune) string {
	return fmt.Sprintf("%q(U+%04X)", r, r)
}

func findRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("找不到 go.mod（请在仓库内运行）")
		}
		dir = parent
	}
}
