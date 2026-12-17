package render

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func testAtlas(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	buf.WriteString(atlasMagic)
	_ = binary.Write(&buf, binary.LittleEndian, uint16(atlasVersion))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1))
	name := "drink_latte"
	buf.WriteByte(byte(len(name)))
	buf.WriteString(name)
	for _, v := range []uint16{2, 2, 1} { // 2×2，1 帧
		_ = binary.Write(&buf, binary.LittleEndian, v)
	}
	_ = binary.Write(&buf, binary.LittleEndian, uint32(2))
	buf.Write([]byte{0x0d, 0x10}) // idx13, 0, 0, idx1
	return buf.Bytes()
}

func TestLoadEmptyAtlas(t *testing.T) {
	a, err := LoadAtlas([]byte{'W', 'W', 'A', '1', 1, 0, 0, 0})
	if err != nil {
		t.Fatal(err)
	}
	if a.Has("bg_cafe") {
		t.Error("空图集不应有精灵")
	}
	f := NewFrame()
	if f.DrawSprite(a, "bg_cafe", 0, 0, 0) {
		t.Error("缺素材应返回 false，由调用方回退占位图")
	}
	if _, err := LoadAtlas([]byte("BAD!")); err == nil {
		t.Error("坏 magic 应报错")
	}
}

func TestDrawSpriteFromAtlas(t *testing.T) {
	a, err := LoadAtlas(testAtlas(t))
	if err != nil {
		t.Fatal(err)
	}
	if !a.Has("drink_latte") {
		t.Fatal("应能查到 drink_latte")
	}
	f := NewFrame()
	f.Clear(Cream)
	if !f.DrawSprite(a, "drink_latte", 0, 0, 0) {
		t.Fatal("DrawSprite 应成功")
	}
	if got := f.At(0, 0); got != Palette[12] {
		t.Errorf("(0,0) = %v, want %v", got, Palette[12])
	}
	if got := f.At(1, 0); got != Cream {
		t.Errorf("透明像素不应覆盖底色，实际 %v", got)
	}
	if got := f.At(1, 1); got != Palette[0] {
		t.Errorf("(1,1) = %v, want %v", got, Palette[0])
	}
	if f.DrawSprite(a, "drink_latte", 1, 0, 0) {
		t.Error("越界帧号应返回 false")
	}
}

func TestIndexAtStartsEachFrameOnItsOwnByte(t *testing.T) {
	s := &Sprite{W: 3, H: 1, Frames: 2, Data: []byte{0x21, 0x03, 0x54, 0x06}}
	for i, want := range []byte{1, 2, 3, 4, 5, 6} {
		if got := indexAt(s, i/3, i%3, 0); got != want {
			t.Errorf("pixel %d = %d, want %d", i, got, want)
		}
	}
}

func TestDrawPanelAndButtonFallback(t *testing.T) {
	f := NewFrame()
	if f.DrawPanel9(nil, "ui_panel", 0, 0, 40, 40) {
		t.Error("无图集应返回 false")
	}
	if f.DrawButton3(nil, "ui_button", 0, 0, 40, 14, 1) {
		t.Error("无图集应返回 false")
	}
}

func TestEffectsOnlyUsePalette(t *testing.T) {
	e := NewEffects(0.02, 0.78)
	if len(e.Mask) != W*H {
		t.Fatalf("掩码大小 = %d", len(e.Mask))
	}
	f := NewFrame()
	f.Clear(Cream)
	f.ApplyEffects(e)
	for i := 0; i < len(f.Pix); i += bytesPerP {
		got := Color{R: f.Pix[i], G: f.Pix[i+1], B: f.Pix[i+2], A: f.Pix[i+3]}
		ok := false
		for _, c := range Palette {
			if c == got {
				ok = true
				break
			}
		}
		if !ok {
			t.Fatalf("叠加后出现调色板外的颜色 %v", got)
		}
	}
	changed := 0
	for _, m := range e.Mask {
		if m != 0 {
			changed++
		}
	}
	if changed == 0 || changed > W*H/2 {
		t.Errorf("叠加像素数 = %d，应在 0 与半屏之间", changed)
	}
	if !bytes.Equal(e.Mask, NewEffects(0.02, 0.78).Mask) {
		t.Error("噪点表必须是固定哈希、两次生成一致")
	}
}

func TestDimStepMatchesDimAtLastStep(t *testing.T) {
	f, g := NewFrame(), NewFrame()
	f.Clear(Milk)
	g.Clear(Milk)
	f.DimStep(0, 0, 8, 8, 4, 4)
	g.Dim(0, 0, 8, 8)
	if !bytes.Equal(f.Pix, g.Pix) {
		t.Error("step=steps 时应与 50% Dim 完全相同")
	}
	h := NewFrame()
	h.Clear(Milk)
	before := append([]byte(nil), h.Pix...)
	h.DimStep(0, 0, 8, 8, 0, 4)
	if !bytes.Equal(h.Pix, before) {
		t.Error("step=0 时不应有任何覆盖")
	}
}
