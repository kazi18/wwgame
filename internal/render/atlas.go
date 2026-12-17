package render

// 4 位索引图集（spec 5.6、ASSUMPTIONS A180）：tools/packassets 生成，internal/res 内嵌。
// 本文件只解码字节、不做 IO；索引 0 = 透明，1..15 = Palette[0..14]。
// 缺条目 / 缺帧时一律返回 false，由调用方回退 placeholder.go。

import (
	"bytes"
	"encoding/binary"
	"errors"
)

const (
	atlasMagic      = "WWA1"
	atlasVersion    = 1
	atlasHeaderSize = 8
)

// Sprite 是一张横排精灵表的运行时表示；Data 按帧连续，每帧 ceil(W*H/2) 字节。
type Sprite struct {
	W, H, Frames int
	Data         []byte
}

// Atlas 只持有只读查找表，LoadAtlas 之后不再分配（B-8）。
type Atlas struct {
	sprites map[string]*Sprite
}

func LoadAtlas(b []byte) (*Atlas, error) {
	if len(b) < atlasHeaderSize || string(b[:4]) != atlasMagic {
		return nil, errors.New("atlas: bad magic")
	}
	if binary.LittleEndian.Uint16(b[4:6]) != atlasVersion {
		return nil, errors.New("atlas: unsupported version")
	}
	count := int(binary.LittleEndian.Uint16(b[6:8]))
	r := bytes.NewReader(b[atlasHeaderSize:])
	a := &Atlas{sprites: make(map[string]*Sprite, count)}
	for i := 0; i < count; i++ {
		nameLen, err := r.ReadByte()
		if err != nil {
			return nil, errors.New("atlas: truncated name length")
		}
		name := make([]byte, int(nameLen))
		if _, err := r.Read(name); err != nil {
			return nil, errors.New("atlas: truncated name")
		}
		var w, h, frames uint16
		var dataLen uint32
		for _, dst := range []*uint16{&w, &h, &frames} {
			if err := binary.Read(r, binary.LittleEndian, dst); err != nil {
				return nil, errors.New("atlas: truncated entry header")
			}
		}
		if err := binary.Read(r, binary.LittleEndian, &dataLen); err != nil {
			return nil, errors.New("atlas: truncated entry header")
		}
		perFrame := (int(w)*int(h) + 1) / 2
		if int(dataLen) != perFrame*int(frames) {
			return nil, errors.New("atlas: data length mismatch")
		}
		data := make([]byte, int(dataLen))
		if _, err := r.Read(data); err != nil {
			return nil, errors.New("atlas: truncated data")
		}
		a.sprites[string(name)] = &Sprite{W: int(w), H: int(h), Frames: int(frames), Data: data}
	}
	return a, nil
}

func (a *Atlas) Has(name string) bool {
	if a == nil {
		return false
	}
	_, ok := a.sprites[name]
	return ok
}

func (a *Atlas) sprite(name string, frame int) (*Sprite, int, bool) {
	if a == nil {
		return nil, 0, false
	}
	s, ok := a.sprites[name]
	if !ok || frame < 0 || frame >= s.Frames {
		return nil, 0, false
	}
	return s, frame, true
}

func indexAt(s *Sprite, frame, x, y int) byte {
	if x < 0 || y < 0 || x >= s.W || y >= s.H {
		return 0
	}
	perFrame := (s.W*s.H + 1) / 2
	n := y*s.W + x
	b := s.Data[frame*perFrame+n/2]
	if n%2 == 0 {
		return b & 0x0f
	}
	return b >> 4
}

// blitIndexed 把精灵的一块源矩形原样画到目标位置（最近邻，不缩放）。
func (f *Frame) blitIndexed(s *Sprite, frame, sx, sy, sw, sh, dx, dy int) {
	for yy := 0; yy < sh; yy++ {
		for xx := 0; xx < sw; xx++ {
			idx := indexAt(s, frame, sx+xx, sy+yy)
			if idx == 0 {
				continue
			}
			f.Set(dx+xx, dy+yy, Palette[idx-1])
		}
	}
}

// DrawSprite 画一整帧；找不到素材返回 false（调用方回退占位图）。
func (f *Frame) DrawSprite(a *Atlas, name string, frame, x, y int) bool {
	s, fr, ok := a.sprite(name, frame)
	if !ok {
		return false
	}
	f.blitIndexed(s, fr, 0, 0, s.W, s.H, x, y)
	return true
}

// DrawSpritePart draws one crop (sx, sy, sw, sh) of a frame at 1:1 without scaling
// (A250: the shop owner's face card). It returns false when the sprite, the frame
// or the crop is missing so the caller falls back to a placeholder.
func (f *Frame) DrawSpritePart(a *Atlas, name string, frame, sx, sy, sw, sh, x, y int) bool {
	s, fr, ok := a.sprite(name, frame)
	if !ok || sx < 0 || sy < 0 || sw <= 0 || sh <= 0 || sx+sw > s.W || sy+sh > s.H {
		return false
	}
	f.blitIndexed(s, fr, sx, sy, sw, sh, x, y)
	return true
}

// DrawSpriteFlipped draws a horizontally mirrored frame at the same anchor.
func (f *Frame) DrawSpriteFlipped(a *Atlas, name string, frame, x, y int) bool {
	s, fr, ok := a.sprite(name, frame)
	if !ok {
		return false
	}
	for yy := 0; yy < s.H; yy++ {
		for xx := 0; xx < s.W; xx++ {
			if idx := indexAt(s, fr, s.W-1-xx, yy); idx != 0 {
				f.Set(x+xx, y+yy, Palette[idx-1])
			}
		}
	}
	return true
}

// drawNine 用九宫格平铺精灵的一帧；edge 是边宽（ui_panel=8、ui_button=4）。
func (f *Frame) drawNine(s *Sprite, frame, edge, x, y, w, h int) {
	midW, midH := s.W-2*edge, s.H-2*edge
	if midW <= 0 || midH <= 0 || w <= 0 || h <= 0 {
		return
	}
	innerW, innerH := w-2*edge, h-2*edge
	// 四角
	f.blitIndexed(s, frame, 0, 0, edge, edge, x, y)
	f.blitIndexed(s, frame, s.W-edge, 0, edge, edge, x+w-edge, y)
	f.blitIndexed(s, frame, 0, s.H-edge, edge, edge, x, y+h-edge)
	f.blitIndexed(s, frame, s.W-edge, s.H-edge, edge, edge, x+w-edge, y+h-edge)
	// 上下边 / 左右边 / 中心：按 mid 块平铺
	for tx := 0; tx < innerW; tx += midW {
		sw := minInt(midW, innerW-tx)
		f.blitIndexed(s, frame, edge, 0, sw, edge, x+edge+tx, y)
		f.blitIndexed(s, frame, edge, s.H-edge, sw, edge, x+edge+tx, y+h-edge)
	}
	for ty := 0; ty < innerH; ty += midH {
		sh := minInt(midH, innerH-ty)
		f.blitIndexed(s, frame, 0, edge, edge, sh, x, y+edge+ty)
		f.blitIndexed(s, frame, s.W-edge, edge, edge, sh, x+w-edge, y+edge+ty)
		for tx := 0; tx < innerW; tx += midW {
			f.blitIndexed(s, frame, edge, edge,
				minInt(midW, innerW-tx), sh, x+edge+tx, y+edge+ty)
		}
	}
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// DrawPanel9 画九宫格面板；找不到 ui_panel 返回 false。
func (f *Frame) DrawPanel9(a *Atlas, name string, x, y, w, h int) bool {
	s, fr, ok := a.sprite(name, 0)
	if !ok {
		return false
	}
	edge := s.W / 3
	f.drawNine(s, fr, edge, x, y, w, h)
	return true
}

// DrawButton3 画三态按钮（常态 / 按下 / 禁用）；找不到 ui_button 返回 false。
func (f *Frame) DrawButton3(a *Atlas, name string, x, y, w, h, state int) bool {
	if state < 0 || state >= 3 {
		state = 0
	}
	s, fr, ok := a.sprite(name, state)
	if !ok {
		return false
	}
	edge := s.W / 6
	f.drawNine(s, fr, edge, x, y, w, h)
	return true
}
