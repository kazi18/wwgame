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

func TestPackDogIDPhotoSpec(t *testing.T) {
	pal := testPalette(t)
	valid := encodePNG(t, 32, 40, func(x, y int) color.NRGBA { return color.NRGBA{} })
	if _, err := pack(map[string][]byte{"dog_teddy_id": valid}, pal); err != nil {
		t.Fatalf("dog_*_id 32×40 应通过打包：%v", err)
	}
	wrong := encodePNG(t, 96, 120, func(x, y int) color.NRGBA { return color.NRGBA{} })
	if _, err := pack(map[string][]byte{"dog_teddy_id": wrong}, pal); err == nil || !strings.Contains(err.Error(), "want 32x40") {
		t.Fatalf("dog_*_id 尺寸错误应被拒绝，实际 %v", err)
	}
}

func TestPackTVNewsSpec(t *testing.T) {
	pal := testPalette(t)
	valid := encodePNG(t, 64, 32, func(x, y int) color.NRGBA { return color.NRGBA{} })
	if _, err := pack(map[string][]byte{"tv_news": valid}, pal); err != nil {
		t.Fatalf("tv_news 64×32 应通过打包：%v", err)
	}
	wrong := encodePNG(t, 96, 120, func(x, y int) color.NRGBA { return color.NRGBA{} })
	if _, err := pack(map[string][]byte{"tv_news": wrong}, pal); err == nil || !strings.Contains(err.Error(), "want 64x32") {
		t.Fatalf("电视素材尺寸错误应被拒绝，实际 %v", err)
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

func TestPackPatronSheets(t *testing.T) {
	pal := testPalette(t)
	var names = [...]string{
		"patron_01", "patron_02", "patron_03", "patron_04", "patron_05",
		"patron_06", "patron_07", "patron_08", "patron_09", "patron_10",
		"patron_11", "patron_12", "patron_13", "patron_14", "patron_15",
		"patron_16", "patron_17", "patron_18", "patron_19", "patron_20",
	}
	transparent := func(x, y int) color.NRGBA { return color.NRGBA{} }
	valid := encodePNG(t, 192, 120, transparent)
	assets := make(map[string][]byte, len(names))
	for _, name := range names {
		assets[name] = valid
	}
	out, err := pack(assets, pal)
	if err != nil {
		t.Fatal(err)
	}
	if count := binary.LittleEndian.Uint16(out[6:8]); int(count) != len(names) {
		t.Errorf("packed %d patrons, want %d", count, len(names))
	}
	wrongSize := encodePNG(t, 96, 120, transparent)
	if _, err := pack(map[string][]byte{"patron_01": wrongSize}, pal); err == nil || !strings.Contains(err.Error(), "want 192x120") {
		t.Fatalf("expected wrong portrait sheet size to be rejected, got %v", err)
	}
	for _, name := range []string{"patron_00", "patron_1", "patron_21", "patron_1z", "patron_aa"} {
		if _, err := pack(map[string][]byte{name: valid}, pal); err == nil || !strings.Contains(err.Error(), "spec 5.6") {
			t.Errorf("expected invalid portrait name %q to be rejected, got %v", name, err)
		}
	}
	night := pal[paletteSize-1]
	unencodable := encodePNG(t, 192, 120, func(x, y int) color.NRGBA {
		if x == 97 && y == 1 {
			return color.NRGBA{R: night[0], G: night[1], B: night[2], A: 255}
		}
		return color.NRGBA{}
	})
	if _, err := pack(map[string][]byte{"patron_20": unencodable}, pal); err == nil || !strings.Contains(err.Error(), "(97,1)") {
		t.Errorf("expected WWA1 to reject night color with its sheet coordinate, got %v", err)
	}
}

// A250：dog_ / npc_ 立绘单帧 96×120、4 帧横排（整图 384×120）；头像仍是 16×16。
func TestPackPortraitSheets(t *testing.T) {
	pal := testPalette(t)
	transparent := func(x, y int) color.NRGBA { return color.NRGBA{} }
	sheet := encodePNG(t, 384, 120, transparent)
	for _, name := range []string{"npc_laowang", "npc_mole_bean", "dog_shiba"} {
		out, err := pack(map[string][]byte{name: sheet}, pal)
		if err != nil {
			t.Fatalf("%s 384×120 应被接受，实际 %v", name, err)
		}
		p := 8
		nameLen := int(out[p])
		p += 1 + nameLen
		w, h, frames := binary.LittleEndian.Uint16(out[p:p+2]),
			binary.LittleEndian.Uint16(out[p+2:p+4]), binary.LittleEndian.Uint16(out[p+4:p+6])
		if w != 96 || h != 120 || frames != 4 {
			t.Errorf("%s 头部 = %d×%d×%d, want 96×120×4", name, w, h, frames)
		}
		if dataLen := binary.LittleEndian.Uint32(out[p+6 : p+10]); int(dataLen) != 4*((96*120+1)/2) {
			t.Errorf("%s dataLen = %d, want %d", name, dataLen, 4*((96*120+1)/2))
		}
	}
	old := encodePNG(t, 256, 80, transparent) // A249 的 64×80 整图，不再接受
	if _, err := pack(map[string][]byte{"npc_laowang": old}, pal); err == nil || !strings.Contains(err.Error(), "want 384x120") {
		t.Errorf("64×80 的旧立绘应按 384×120 报错，实际 %v", err)
	}
	icon := encodePNG(t, 16, 16, transparent)
	if _, err := pack(map[string][]byte{"dog_shiba_icon": icon, "dog_shiba": sheet}, pal); err != nil {
		t.Errorf("16×16 头像应不受影响，实际 %v", err)
	}
	if _, err := pack(map[string][]byte{"dog_shiba_icon": sheet}, pal); err == nil || !strings.Contains(err.Error(), "want 16x16") {
		t.Errorf("头像尺寸不符应报错，实际 %v", err)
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
