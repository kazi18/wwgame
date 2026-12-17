package render

import (
	"bytes"
	"encoding/binary"
	"testing"
)

// partAtlas 生成只含一个精灵 name 的图集；第 fr 帧像素 (x, y) 的索引是 ((y*W+x+fr)%15)+1，
// 两帧同一位置的颜色一定不同，用来确认裁切寻址落在正确的帧上。
func partAtlas(t *testing.T, name string, w, h, frames int) *Atlas {
	t.Helper()
	data := []byte("WWA1\x01\x00")
	data = binary.LittleEndian.AppendUint16(data, 1)
	data = append(data, byte(len(name)))
	data = append(data, name...)
	for _, n := range [3]int{w, h, frames} {
		data = binary.LittleEndian.AppendUint16(data, uint16(n))
	}
	stride := (w*h + 1) / 2
	pix := make([]byte, stride*frames)
	for fr := 0; fr < frames; fr++ {
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				idx := byte((y*w+x+fr)%15 + 1)
				i := y*w + x
				pix[fr*stride+i/2] |= byte(idx << (4 * (i % 2)))
			}
		}
	}
	data = binary.LittleEndian.AppendUint32(data, uint32(len(pix)))
	data = append(data, pix...)
	a, err := LoadAtlas(data)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

// A258：DrawSpritePart 按 4 位打包逐像素核对，精灵宽 5（奇数）时行尾半个字节与下一帧的起点最容易错位。
func TestDrawSpritePartOddWidthFrames(t *testing.T) {
	const w, h, frames = 5, 3, 2
	a := partAtlas(t, "dog_shiba", w, h, frames)
	f := NewFrame()
	f.Clear(Cream)
	const sx, sy, sw, sh, dx, dy = 2, 1, 3, 2, 10, 20
	if !f.DrawSpritePart(a, "dog_shiba", 0, sx, sy, sw, sh, dx, dy) {
		t.Fatal("DrawSpritePart 应成功")
	}
	for yy := 0; yy < h; yy++ {
		for xx := 0; xx < w; xx++ {
			want := Cream
			if xx >= sx && xx < sx+sw && yy >= sy && yy < sy+sh {
				want = Palette[(yy*w+xx)%15] // 第 0 帧：索引 ((y*W+x)%15)+1 → Palette[idx-1]
			}
			if got := f.At(dx+xx-sx, dy+yy-sy); got != want {
				t.Errorf("裁切后 (%d,%d) = %v, want %v", xx, yy, got, want)
			}
		}
	}
	if got := f.At(dx-1, dy); got != Cream {
		t.Errorf("裁切区左侧被误画：%v", got)
	}
	if got := f.At(dx, dy-1); got != Cream {
		t.Errorf("裁切区上方被误画：%v", got)
	}

	// 同一裁切取第 1 帧：每个像素都应与第 0 帧不同。
	g := NewFrame()
	g.Clear(Cream)
	if !g.DrawSpritePart(a, "dog_shiba", 1, sx, sy, sw, sh, dx, dy) {
		t.Fatal("第 1 帧裁切应成功")
	}
	if bytes.Equal(f.Pix, g.Pix) {
		t.Error("第 1 帧的裁切不应与第 0 帧相同（帧内偏移寻址错误）")
	}
	for yy := sy; yy < sy+sh; yy++ {
		for xx := sx; xx < sx+sw; xx++ {
			if want := Palette[(yy*w+xx+1)%15]; g.At(dx+xx-sx, dy+yy-sy) != want {
				t.Errorf("第 1 帧 (%d,%d) 颜色错误", xx, yy)
			}
		}
	}
}

func TestDrawSpritePartWholeFrameMatchesDrawSprite(t *testing.T) {
	a := partAtlas(t, "dog_corgi", 7, 5, 2)
	f, g := NewFrame(), NewFrame()
	f.Clear(Outline)
	g.Clear(Outline)
	if !f.DrawSpritePart(a, "dog_corgi", 1, 0, 0, 7, 5, 100, 50) ||
		!g.DrawSprite(a, "dog_corgi", 1, 100, 50) {
		t.Fatal("整帧裁切与 DrawSprite 都应成功")
	}
	if !bytes.Equal(f.Pix, g.Pix) {
		t.Error("裁切整帧应与 DrawSprite 逐像素一致")
	}
	if got := testing.AllocsPerRun(20, func() { f.DrawSpritePart(a, "dog_corgi", 0, 24, 0, 48, 48, 4, 4) }); got != 0 {
		t.Errorf("DrawSpritePart 分配 %v 次，want 0（B-8）", got)
	}
}

// 越界安全：裁切超出帧、帧号越界、缺条目、无图集都返回 false 且不画任何像素。
func TestDrawSpritePartRejectsBadCrop(t *testing.T) {
	a := partAtlas(t, "dog_shiba", 96, 120, 4)
	cases := []struct {
		name           string
		a              *Atlas
		sprite         string
		frame          int
		sx, sy, sw, sh int
	}{
		{"nil atlas", nil, "dog_shiba", 0, 0, 0, 10, 10},
		{"missing", a, "dog_teddy", 0, 0, 0, 10, 10},
		{"frame low", a, "dog_shiba", -1, 0, 0, 10, 10},
		{"frame high", a, "dog_shiba", 4, 0, 0, 10, 10},
		{"sx neg", a, "dog_shiba", 0, -1, 0, 10, 10},
		{"sy neg", a, "dog_shiba", 0, 0, -1, 10, 10},
		{"too wide", a, "dog_shiba", 0, 24, 0, 73, 48},
		{"too tall", a, "dog_shiba", 0, 24, 0, 48, 121},
		{"zero w", a, "dog_shiba", 0, 0, 0, 0, 48},
		{"zero h", a, "dog_shiba", 0, 0, 0, 48, 0},
	}
	for _, c := range cases {
		f := NewFrame()
		f.Clear(Milk)
		if f.DrawSpritePart(c.a, c.sprite, c.frame, c.sx, c.sy, c.sw, c.sh, 0, 0) {
			t.Errorf("%s：应返回 false", c.name)
		}
		for i := 0; i < len(f.Pix); i += bytesPerP {
			if got := (Color{f.Pix[i], f.Pix[i+1], f.Pix[i+2], f.Pix[i+3]}); got != Milk {
				t.Fatalf("%s：被拒绝的裁切画出了像素 %v", c.name, got)
			}
		}
	}
	// 目标越出帧缓冲：只画落在屏幕内的部分，不 panic。
	e := NewFrame()
	if !e.DrawSpritePart(a, "dog_shiba", 0, 24, 0, 48, 48, W-10, H-10) {
		t.Fatal("贴边的裁切应成功")
	}
	if e.At(W-10, H-10) == (Color{}) {
		t.Error("贴边裁切应画出屏幕内的像素")
	}
	// 配置里的两个裁切都落在 96×120 的第 0 帧内。
	for _, c := range [][4]int{{30, 0, 36, 36}, {24, 0, 48, 48}} {
		if !NewFrame().DrawSpritePart(a, "dog_shiba", 0, c[0], c[1], c[2], c[3], 0, 0) {
			t.Errorf("裁切 %v 应落在立绘第 0 帧内", c)
		}
	}
}
