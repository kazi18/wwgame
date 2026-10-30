// Package render 是 480×270 RGBA 软件帧缓冲（spec 2.1、2.2、5.1）。
//
// 只依赖 internal/core（只读类型）与 internal/res；不做 IO。所有绘制都裁剪到帧缓冲内。
package render

// W、H 是逻辑分辨率（5.1）。
const (
	W         = 480
	H         = 270
	bytesPerP = 4
)

// Frame 是一块 W×H 的 RGBA 帧缓冲。Pix 只分配一次，地址在整个生命周期内不变（2.6）。
type Frame struct {
	Pix []byte
}

// NewFrame 分配一块全透明的帧缓冲。
func NewFrame() *Frame {
	return &Frame{Pix: make([]byte, W*H*bytesPerP)}
}

// Clear 用 c 填满整个帧缓冲。
func (f *Frame) Clear(c Color) {
	p := f.Pix
	for i := 0; i < len(p); i += bytesPerP {
		p[i], p[i+1], p[i+2], p[i+3] = c.R, c.G, c.B, c.A
	}
}

// Set 画一个像素；越界忽略。
func (f *Frame) Set(x, y int, c Color) {
	if x < 0 || y < 0 || x >= W || y >= H {
		return
	}
	i := (y*W + x) * bytesPerP
	f.Pix[i], f.Pix[i+1], f.Pix[i+2], f.Pix[i+3] = c.R, c.G, c.B, c.A
}

// At 读一个像素；越界返回零值。
func (f *Frame) At(x, y int) Color {
	if x < 0 || y < 0 || x >= W || y >= H {
		return Color{}
	}
	i := (y*W + x) * bytesPerP
	return Color{f.Pix[i], f.Pix[i+1], f.Pix[i+2], f.Pix[i+3]}
}

// FillRect 填充矩形 (x, y, w, h)，裁剪到帧缓冲内。
func (f *Frame) FillRect(x, y, w, h int, c Color) {
	x0, y0, x1, y1 := clip(x, y, w, h)
	for yy := y0; yy < y1; yy++ {
		i := (yy*W + x0) * bytesPerP
		for xx := x0; xx < x1; xx++ {
			f.Pix[i], f.Pix[i+1], f.Pix[i+2], f.Pix[i+3] = c.R, c.G, c.B, c.A
			i += bytesPerP
		}
	}
}

// HLine 画 1 像素水平线。
func (f *Frame) HLine(x, y, w int, c Color) { f.FillRect(x, y, w, 1, c) }

// VLine 画 1 像素竖直线。
func (f *Frame) VLine(x, y, h int, c Color) { f.FillRect(x, y, 1, h, c) }

// StrokeRect 画 1 像素矩形边框。
func (f *Frame) StrokeRect(x, y, w, h int, c Color) {
	if w <= 0 || h <= 0 {
		return
	}
	f.HLine(x, y, w, c)
	f.HLine(x, y+h-1, w, c)
	f.VLine(x, y, h, c)
	f.VLine(x+w-1, y, h, c)
}

func clip(x, y, w, h int) (x0, y0, x1, y1 int) {
	x0, y0, x1, y1 = x, y, x+w, y+h
	if x0 < 0 {
		x0 = 0
	}
	if y0 < 0 {
		y0 = 0
	}
	if x1 > W {
		x1 = W
	}
	if y1 > H {
		y1 = H
	}
	if x1 < x0 {
		x1 = x0
	}
	if y1 < y0 {
		y1 = y0
	}
	return
}
