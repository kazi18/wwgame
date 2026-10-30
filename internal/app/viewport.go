package app

import "wwgame/internal/render"

// 视口（spec 5.1）：帧缓冲按整数倍放大，居中放在安全区内；其余区域由平台层填 #1b1420。
type viewport struct {
	physW, physH int32
	scale        int32
	x, y         int32 // 放大后的帧缓冲左上角（物理像素，可为负，见 ASSUMPTIONS A50）
}

func defaultViewport() viewport {
	return computeViewport(render.W, render.H, 0, 0, render.W, render.H)
}

// computeViewport：scale = max(1, floor(min(安全区宽 / 480, 安全区高 / 270)))，居中余数向下取整。
// 安全区宽或高 ≤ 0 时视为整个屏幕。
func computeViewport(physW, physH, safeX, safeY, safeW, safeH int32) viewport {
	if safeW <= 0 || safeH <= 0 {
		safeX, safeY, safeW, safeH = 0, 0, physW, physH
	}
	scale := safeW / render.W
	if s := safeH / render.H; s < scale {
		scale = s
	}
	if scale < 1 {
		scale = 1
	}
	w, h := render.W*scale, render.H*scale
	return viewport{
		physW: physW,
		physH: physH,
		scale: scale,
		x:     safeX + floorDiv2(safeW-w),
		y:     safeY + floorDiv2(safeH-h),
	}
}

// floorDiv2 = floor(v / 2)，负数也向下取整。
func floorDiv2(v int32) int32 {
	if v >= 0 {
		return v / 2
	}
	return -((-v + 1) / 2)
}

func (v viewport) blit() (x, y, w, h int32) {
	return v.x, v.y, render.W * v.scale, render.H * v.scale
}

// toLogical 把物理像素坐标换算成逻辑坐标；落在画面外时 ok = false。
func (v viewport) toLogical(px, py int32) (x, y int, ok bool) {
	dx, dy := px-v.x, py-v.y
	if dx < 0 || dy < 0 {
		return 0, 0, false
	}
	lx, ly := dx/v.scale, dy/v.scale
	if lx >= render.W || ly >= render.H {
		return 0, 0, false
	}
	return int(lx), int(ly), true
}
