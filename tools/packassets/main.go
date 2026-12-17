// Command packassets 检查 assets_src/ 里的 PNG 并打包成 4 位索引图集（spec 5.6、B-6）。
//
// 格式见 docs/spec.md 5.6 / ASSUMPTIONS A180：WWA1 + version + count，每个条目
// nameLen/name/frameW/frameH/frames/dataLen + 4 位索引数据。索引 0 = 透明，1..15 = 5.5 调色板的前 15 色。
// assets_src/ 为空时输出合法的空图集；运行时全部回退 placeholder.go（A179）。
//
// 只用标准库（checkrules 的第三方白名单没有给本工具留位置）。
package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const (
	atlasMagic   = "WWA1"
	atlasVersion = 1
	paletteSize  = 16
	pngSuffix    = ".png"
	uiFile       = "ui.json"
	atlasOut     = "atlas.bin"
)

type assetSpec struct {
	prefix string
	suffix string
	frameW int
	frameH int
	frames int
	exact  bool
}

// specs 对应 spec 5.6 的素材；exact 表示整名匹配，否则按前缀 / 后缀匹配。
var specs = []assetSpec{
	{"bg_cafe", "", 320, 172, 1, true},
	{"fg_counter", "", 320, 40, 1, true},
	{"cat_paws", "", 64, 24, 2, true},
	{"dog_", "_icon", 16, 16, 1, false}, // 头像优先于立绘
	{"dog_", "_id", 32, 40, 1, false},   // 证件照（名片夹 / 简历）
	{"dog_", "", 96, 120, 4, false},     // A250：单帧 96×120，整图 384×120
	{"npc_", "", 96, 120, 4, false},
	{"parrot_zhazha", "", 32, 32, 2, true},
	{"patron_", "", 96, 120, 2, false},
	{"customer_", "", 16, 24, 2, false},
	{"drink_", "", 8, 8, 1, false},
	{"tv_news", "", 64, 32, 1, true}, // v2.7：店内大电视
	{"ui_panel", "", 24, 24, 1, true},
	{"ui_button", "", 24, 12, 3, true},
	{"ui_icons", "", 8, 8, 12, true},
	{"paper_news", "", 240, 180, 1, true},
	{"paper_ledger", "", 240, 180, 1, true},
}

func main() {
	root, err := findRoot()
	if err != nil {
		fail(err)
	}
	assets, err := readAssets(filepath.Join(root, "assets_src"))
	if err != nil {
		fail(err)
	}
	palette, err := readPalette(filepath.Join(root, "config", uiFile))
	if err != nil {
		fail(err)
	}
	out, err := pack(assets, palette)
	if err != nil {
		fail(err)
	}
	dst := filepath.Join(root, "internal", "res", atlasOut)
	if err := os.WriteFile(dst, out, 0o644); err != nil {
		fail(err)
	}
	fmt.Printf("[packassets] %d assets -> internal/res/atlas.bin (%d bytes); missing ones listed in docs/ASSETS_TODO.md\n",
		len(assets), len(out))
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "[packassets] failed:", err)
	os.Exit(1)
}

// findRoot 从当前目录向上找 go.mod；go generate 的包目录与仓库根都能工作。
func findRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for i := 0; i < 8; i++ {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return "", errors.New("go.mod not found")
}

func readAssets(dir string) (map[string][]byte, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return map[string][]byte{}, nil
		}
		return nil, err
	}
	out := map[string][]byte{}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), pngSuffix) {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		out[strings.TrimSuffix(e.Name(), pngSuffix)] = b
	}
	return out, nil
}

func readPalette(path string) ([paletteSize][3]byte, error) {
	var out [paletteSize][3]byte
	b, err := os.ReadFile(path)
	if err != nil {
		return out, err
	}
	var raw struct {
		Palette []string `json:"palette"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return out, err
	}
	if len(raw.Palette) != paletteSize {
		return out, fmt.Errorf("ui.json palette has %d colors, want %d", len(raw.Palette), paletteSize)
	}
	for i, s := range raw.Palette {
		r, g, bb, ok := hexRGB(s)
		if !ok {
			return out, fmt.Errorf("ui.json palette[%d] = %q is not #rrggbb", i, s)
		}
		out[i] = [3]byte{r, g, bb}
	}
	return out, nil
}

func hexRGB(s string) (byte, byte, byte, bool) {
	if len(s) != 7 || s[0] != '#' {
		return 0, 0, 0, false
	}
	v := [3]byte{}
	for i := 0; i < 3; i++ {
		hi, ok := hexDigit(s[1+i*2])
		if !ok {
			return 0, 0, 0, false
		}
		lo, ok := hexDigit(s[2+i*2])
		if !ok {
			return 0, 0, 0, false
		}
		v[i] = hi<<4 | lo
	}
	return v[0], v[1], v[2], true
}

func hexDigit(b byte) (byte, bool) {
	switch {
	case b >= '0' && b <= '9':
		return b - '0', true
	case b >= 'a' && b <= 'f':
		return b - 'a' + 10, true
	case b >= 'A' && b <= 'F':
		return b - 'A' + 10, true
	}
	return 0, false
}

func specFor(name string) (assetSpec, bool) {
	for _, s := range specs {
		if s.exact {
			if name == s.prefix {
				return s, true
			}
			continue
		}
		if !strings.HasPrefix(name, s.prefix) {
			continue
		}
		if s.prefix == "patron_" && (len(name) != len("patron_01") || name < "patron_01" || name > "patron_20" || name[len(name)-1] < '0' || name[len(name)-1] > '9') {
			return assetSpec{}, false
		}
		if s.suffix != "" && !strings.HasSuffix(name, s.suffix) {
			continue
		}
		return s, true
	}
	return assetSpec{}, false
}

func paletteIndex(c color.NRGBA, pal [paletteSize][3]byte) (byte, bool) {
	// Index zero is transparent; a nibble has only 15 other values.
	for i := 0; i < paletteSize-1; i++ {
		if pal[i][0] == c.R && pal[i][1] == c.G && pal[i][2] == c.B {
			return byte(i + 1), true
		}
	}
	return 0, false
}

// pack 是纯函数：不读磁盘、不写文件，便于单测（TestAtlasBinUpToDate 直接比对生成物）。
func pack(assets map[string][]byte, palette [paletteSize][3]byte) ([]byte, error) {
	names := make([]string, 0, len(assets))
	for name := range assets {
		names = append(names, name)
	}
	sort.Strings(names)

	var buf bytes.Buffer
	buf.WriteString(atlasMagic)
	_ = binary.Write(&buf, binary.LittleEndian, uint16(atlasVersion))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(len(names)))
	for _, name := range names {
		sp, ok := specFor(name)
		if !ok {
			return nil, fmt.Errorf("%s.png: not in spec 5.6 asset list", name)
		}
		if len(name) > 255 {
			return nil, fmt.Errorf("%s.png: name too long", name)
		}
		img, err := png.Decode(bytes.NewReader(assets[name]))
		if err != nil {
			return nil, fmt.Errorf("%s.png: %w", name, err)
		}
		bounds := img.Bounds()
		wantW, wantH := sp.frameW*sp.frames, sp.frameH
		if bounds.Dx() != wantW || bounds.Dy() != wantH {
			return nil, fmt.Errorf("%s.png: size %dx%d, want %dx%d (%d frames of %dx%d)",
				name, bounds.Dx(), bounds.Dy(), wantW, wantH, sp.frames, sp.frameW, sp.frameH)
		}
		data, err := indexImage(img, palette, sp, name)
		if err != nil {
			return nil, err
		}
		buf.WriteByte(byte(len(name)))
		buf.WriteString(name)
		_ = binary.Write(&buf, binary.LittleEndian, uint16(sp.frameW))
		_ = binary.Write(&buf, binary.LittleEndian, uint16(sp.frameH))
		_ = binary.Write(&buf, binary.LittleEndian, uint16(sp.frames))
		_ = binary.Write(&buf, binary.LittleEndian, uint32(len(data)))
		buf.Write(data)
	}
	return buf.Bytes(), nil
}

// indexImage 把 PNG 转成 4 位索引：每帧行优先展平，两个相邻像素打包成 1 字节。
func indexImage(img image.Image, palette [paletteSize][3]byte, sp assetSpec, name string) ([]byte, error) {
	b := img.Bounds()
	perFrame := sp.frameW * sp.frameH
	data := make([]byte, sp.frames*((perFrame+1)/2))
	for f := 0; f < sp.frames; f++ {
		base := f * ((perFrame + 1) / 2)
		n := 0
		for y := 0; y < sp.frameH; y++ {
			for x := 0; x < sp.frameW; x++ {
				px := color.NRGBAModel.Convert(img.At(b.Min.X+f*sp.frameW+x, b.Min.Y+y)).(color.NRGBA)
				idx := byte(0)
				if px.A > 0 {
					var ok bool
					idx, ok = paletteIndex(px, palette)
					if !ok {
						return nil, fmt.Errorf("%s.png: pixel (%d,%d) = #%02x%02x%02x is not one of the 15 encodable palette colors",
							name, f*sp.frameW+x, y, px.R, px.G, px.B)
					}
				}
				if n%2 == 0 {
					data[base+n/2] = idx
				} else {
					data[base+n/2] |= idx << 4
				}
				n++
			}
		}
	}
	return data, nil
}
