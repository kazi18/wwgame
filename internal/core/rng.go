package core

// 随机数（spec 2.7 D-1）：只用 mulberry32，状态存在 GameState.RngState。
//
// 用法：r := Rng{State: s.RngState}; ...; s.RngState = r.State
// 抽取顺序一经确定不得改动（ASSUMPTIONS A61），否则同一种子的结果会变。

const (
	mulberryInc uint32 = 0x6D2B79F5
	mulberryS1         = 15
	mulberryS2         = 7
	mulberryS3         = 14
	mulberryOr2 uint32 = 61
	twoPow32           = 4294967296.0
	u32Shift           = 32
	noPick             = -1
)

// Rng 是 mulberry32 生成器。State 就是 GameState.RngState。
type Rng struct {
	State uint32
}

// NextU32 返回下一个 32 位无符号整数（与 JS 标准实现 mulberry32 逐位相同）。
func (r *Rng) NextU32() uint32 {
	r.State += mulberryInc
	t := r.State
	t = (t ^ (t >> mulberryS1)) * (t | 1)
	t = (t + (t^(t>>mulberryS2))*(t|mulberryOr2)) ^ t
	return t ^ (t >> mulberryS3)
}

// Next01 返回 [0, 1) 的浮点数（spec 中的 rng()）。
func (r *Rng) Next01() float64 {
	return float64(r.NextU32()) / twoPow32
}

// NextInt 返回 [0, n) 的整数，只用整数运算：(u32 × n) >> 32。n ≤ 0 时返回 0 且不消耗随机数。
func (r *Rng) NextInt(n int) int {
	if n <= 0 {
		return 0
	}
	return int((uint64(r.NextU32()) * uint64(n)) >> u32Shift)
}

// IntRange 返回 [lo, hi] 的整数（等概率）；hi < lo 时返回 lo 且不消耗随机数。
func (r *Rng) IntRange(lo, hi int32) int32 {
	if hi < lo {
		return lo
	}
	return lo + int32(r.NextInt(int(hi-lo)+1))
}

// Chance 以概率 p 返回 true（rng() < p）。总是消耗 1 个随机数。
func (r *Rng) Chance(p float64) bool {
	return r.Next01() < p
}

// WeightedPick 是全项目统一的加权抽取（spec 3.6 末尾）：按 w 的顺序遍历，r = rng() × Σw，
// 取第一个累计和 > r 的项。Σw ≤ 0 时返回 -1 且不消耗随机数。负权重按 0 处理。
// 浮点舍入导致没有项被选中时，返回最后一个权重 > 0 的项。
func (r *Rng) WeightedPick(w []float64) int {
	sum := 0.0
	for _, x := range w {
		if x > 0 {
			sum += x
		}
	}
	if sum <= 0 {
		return noPick
	}
	target := r.Next01() * sum
	acc := 0.0
	last := noPick
	for i, x := range w {
		if x <= 0 {
			continue
		}
		acc += x
		last = i
		if acc > target {
			return i
		}
	}
	return last
}
