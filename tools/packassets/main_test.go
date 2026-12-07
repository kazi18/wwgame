package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testPalette(t *testing.T) [paletteSize][3]byte {
	t.Helper()
	root, err := findRoot()
	if err != nil {
		t.Fatal(err)
	}
	pal, err := readPalette(filepath.Join(root, "config", uiFile))
	if err != nil {
		t.Fatal(err)
	}
	return pal
}

func encodePNG(t *testing.T, w, h int, set func(x, y int) color.NRGBA) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetNRGBA(x, y, set(x, y))
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestPackEmptyAtlas(t *testing.T) {
	out, err := pack(map[string][]byte{}, testPalette(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 8 || string(out[:4]) != atlasMagic {
		t.Fatalf("空图集 = %x", out)
	}
	if binary.LittleEndian.Uint16(out[4:6]) != atlasVersion ||
		binary.LittleEndian.Uint16(out[6:8]) != 0 {
		t.Errorf("version/count = %d/%d", binary.LittleEndian.Uint16(out[4:6]),
			binary.LittleEndian.Uint16(out[6:8]))
	}
}

func TestPackRoundTrip(t *testing.T) {
	pal := testPalette(t)
	transparent := color.NRGBA{}
	gold := color.NRGBA{R: pal[12][0], G: pal[12][1], B: pal[12][2], A: 255}
	pngBytes := encodePNG(t, 8, 8, func(x, y int) color.NRGBA {
		if x == 0 && y == 0 {
			return gold
		}
		return transparent
	})
	out, err := pack(map[string][]byte{"drink_latte": pngBytes}, pal)
	if err != nil {
		t.Fatal(err)
	}
	if string(out[:4]) != atlasMagic || binary.LittleEndian.Uint16(out[6:8]) != 1 {
		t.Fatalf("头部 = %x", out[:8])
	}
	p := 8
	nameLen := int(out[p])
	p++
	if string(out[p:p+nameLen]) != "drink_latte" {
		t.Errorf("名字 = %q", out[p:p+nameLen])
	}
	p += nameLen
	if w, h, frames := binary.LittleEndian.Uint16(out[p:p+2]),
		binary.LittleEndian.Uint16(out[p+2:p+4]), binary.LittleEndian.Uint16(out[p+4:p+6]); w != 8 || h != 8 || frames != 1 {
		t.Errorf("尺寸 = %d×%d×%d", w, h, frames)
	}
	dataLen := binary.LittleEndian.Uint32(out[p+6 : p+10])
	p += 10
	if int(dataLen) != 32 || p+int(dataLen) != len(out) {
		t.Fatalf("dataLen = %d, 总长 %d", dataLen, len(out))
	}
	if out[p]&0x0f != 13 { // 调色板下标 12 → 索引 13
		t.Errorf("首像素索引 = %d, want 13", out[p]&0x0f)
	}
	if out[p]>>4 != 0 {
		t.Errorf("第二像素应为透明，实际 %d", out[p]>>4)
	}
}

func TestPackRejectsInvalidColor(t *testing.T) {
	pngBytes := encodePNG(t, 8, 8, func(x, y int) color.NRGBA {
		return color.NRGBA{R: 1, G: 2, B: 3, A: 255}
	})
	_, err := pack(map[string][]byte{"drink_latte": pngBytes}, testPalette(t))
	if err == nil || !strings.Contains(err.Error(), "palette colors") || !strings.Contains(err.Error(), "(0,0)") {
		t.Fatalf("应报色越界并列出坐标，实际 %v", err)
	}
}

func TestPackRejectsWrongSizeAndUnknownName(t *testing.T) {
	pal := testPalette(t)
	pngBytes := encodePNG(t, 9, 8, func(x, y int) color.NRGBA { return color.NRGBA{} })
	if _, err := pack(map[string][]byte{"drink_latte": pngBytes}, pal); err == nil || !strings.Contains(err.Error(), "want 8x8") {
		t.Fatalf("应报尺寸不符，实际 %v", err)
	}
	if _, err := pack(map[string][]byte{"not_in_spec": pngBytes}, pal); err == nil || !strings.Contains(err.Error(), "spec 5.6") {
		t.Fatalf("应报未知素材名，实际 %v", err)
	}
}

func TestAtlasBinUpToDate(t *testing.T) {
	root, err := findRoot()
	if err != nil {
		t.Fatal(err)
	}
	assets, err := readAssets(filepath.Join(root, "assets_src"))
	if err != nil {
		t.Fatal(err)
	}
	pal, err := readPalette(filepath.Join(root, "config", uiFile))
	if err != nil {
		t.Fatal(err)
	}
	want, err := pack(assets, pal)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(root, "internal", "res", atlasOut))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("internal/res/atlas.bin 已过期，请运行 go generate ./...（got %d bytes, want %d）",
			len(got), len(want))
	}
}
