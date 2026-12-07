package render

// 颗粒质感与暗角（spec 5.5、ASSUMPTIONS A181）：
// 固定整数哈希在初始化时预计算一张 W×H 掩码，逐帧只读查表、不生成对象、不逐帧变化。
// 叠加像素仍只取调色板内的 Outline（噪点）与 Night（暗角），整帧保持 16 色。
// 静态回归图 / 测试 Context 通过 Context.Grain=false 关闭。

const (
	grainHashA     = 2654435761
	grainHashB     = 2246822519
	grainHashShift = 16
	grainHashDenom = 10000
	vignetteSteps  = 4
)

const (
	maskGrain    = 1
	maskVignette = 2
)

// Effects 是只读的叠加掩码；NewEffects 之后不再修改。
type Effects struct {
	Mask []byte
}

func NewEffects(grainStrength, vignetteRadius float64) *Effects {
	mask := make([]byte, W*H)
	if grainStrength < 0 {
		grainStrength = 0
	}
	if grainStrength > 1 {
		grainStrength = 1
	}
	if vignetteRadius <= 0 || vignetteRadius > 1 {
		vignetteRadius = 1
	}
	threshold := vignetteRadius * 2 // 归一化距离平方，四角 ≈ 2
	cx, cy := float64(W)/2, float64(H)/2
	i := 0
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			h := uint32(x)*grainHashA ^ uint32(y)*grainHashB
			h ^= h >> grainHashShift
			if float64(h%grainHashDenom)/grainHashDenom < grainStrength {
				mask[i] |= maskGrain
			}
			dx := float64(x) - cx
			dy := float64(y) - cy
			d := dx*dx/(cx*cx) + dy*dy/(cy*cy)
			if d > threshold && (x+y)%vignetteSteps < 1 {
				mask[i] |= maskVignette
			}
			i++
		}
	}
	return &Effects{Mask: mask}
}

// ApplyEffects 把预计算的噪点 / 暗角叠加到帧缓冲；纯循环，不做堆分配。
// 亮色文字 / 按钮（Milk / Cream / Gold）跳过，保证弹窗与对话框可读（A181）。
func (f *Frame) ApplyEffects(e *Effects) {
	if e == nil || len(e.Mask) != W*H {
		return
	}
	for i, m := range e.Mask {
		if m == 0 {
			continue
		}
		off := i * bytesPerP
		cur := Color{R: f.Pix[off], G: f.Pix[off+1], B: f.Pix[off+2], A: f.Pix[off+3]}
		if cur == Milk || cur == Cream || cur == Gold {
			continue
		}
		c := PanelDark
		if m&maskVignette != 0 {
			c = Night
		}
		f.Pix[off], f.Pix[off+1], f.Pix[off+2], f.Pix[off+3] = c.R, c.G, c.B, c.A
	}
}

// DimStep 是 5.7 #8 的逐帧打烊叠加：step 从 0 到 steps，棋盘覆盖率线性增加，
// 最终等于 50% 的 Dim。只用调色板颜色，不做 alpha 混合（A182）。
func (f *Frame) DimStep(x, y, w, h, step, steps int) {
	if step <= 0 || steps <= 0 {
		return
	}
	if step > steps {
		step = steps
	}
	x0, y0, x1, y1 := clip(x, y, w, h)
	for yy := y0; yy < y1; yy++ {
		for xx := x0; xx < x1; xx++ {
			if (xx+yy)%2 == 0 && (xx+yy*3)%steps < step {
				f.Set(xx, yy, Night)
			}
		}
	}
}
