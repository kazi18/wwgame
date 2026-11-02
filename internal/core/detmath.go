package core

import "math"

// 确定性超越函数（spec 2.7 D-2）：只用 + − × ÷ 与 math.Sqrt / Floor / Ceil / Abs，
// 保证 Windows（amd64 v1）与 wasm 结果逐位相同。相对误差 < 1e-12（detmath_test）。
// 本文件不受"数字字面量"规则限制（B-7）。
//
// 定义域（ASSUMPTIONS A64）：NaN 输入返回 0；DetLog(x ≤ 0) = 0；DetPow(x, 0) = 1（精确）；
// DetPow(0, y > 0) = 0；DetPow(x < 0, y) = 0。core 里调用时 x 只会是非负的比值。

const (
	ln2Hi    = 6.93147180369123816490e-01 // ln2 的高位（fdlibm），k × ln2Hi 精确
	ln2Lo    = 1.90821492927058770002e-10
	invLn2   = 1.44269504088896338700e+00
	sqrt2    = 1.41421356237309504880
	expMax   = 709.782712893383973096 // 超过则溢出
	expMin   = -745.13321910194110842 // 低于则为 0
	expTerms = 20                     // |r| ≤ ln2/2 时 Taylor 级数到 r^20/20! < 1e-25
	logTerms = 14                     // |s| ≤ 0.1716 时 atanh 级数到 s^29/29 < 1e-24
	two      = 2.0
	half     = 0.5
)

func isNaN(x float64) bool { return x != x }

// pow2 返回 2^k（k 为整数，用平方乘法，结果精确；超出范围时为 0 或很大的有限值 / +Inf）。
func pow2(k int) float64 {
	base := two
	if k < 0 {
		base = half
		k = -k
	}
	result := 1.0
	for k > 0 {
		if k&1 == 1 {
			result *= base
		}
		base *= base
		k >>= 1
	}
	return result
}

// DetExp 返回 e^x。
func DetExp(x float64) float64 {
	switch {
	case isNaN(x):
		return 0
	case x > expMax:
		return math.MaxFloat64
	case x < expMin:
		return 0
	case x == 0:
		return 1
	}
	// x = k·ln2 + r，|r| ≤ ln2/2
	k := int(math.Floor(x*invLn2 + half))
	r := (x - float64(k)*ln2Hi) - float64(k)*ln2Lo
	// e^r：Taylor 级数，Horner 形式
	sum := 1.0
	for n := expTerms; n >= 1; n-- {
		sum = 1 + sum*r/float64(n)
	}
	// 分两步乘 2^k，避免 k 接近 1024 时 2^k 本身溢出
	h := k / 2
	return sum * pow2(h) * pow2(k-h)
}

// DetLog 返回 ln x。
func DetLog(x float64) float64 {
	if isNaN(x) || x <= 0 {
		return 0
	}
	if x == 1 {
		return 0
	}
	if x > math.MaxFloat64 {
		return expMax
	}
	// x = m · 2^e，m ∈ [√2/2, √2)；除以 / 乘以 2 都是精确运算
	e := 0
	m := x
	for m >= two {
		m *= half
		e++
	}
	for m < 1 {
		m *= two
		e--
	}
	if m > sqrt2 {
		m *= half
		e++
	}
	// ln m = 2·atanh(s)，s = (m − 1)/(m + 1)，|s| ≤ 0.1716
	s := (m - 1) / (m + 1)
	s2 := s * s
	sum := 0.0
	for n := logTerms; n >= 1; n-- {
		sum = 1/float64(2*n+1) + s2*sum
	}
	lnm := two * s * (1 + s2*sum)
	fe := float64(e)
	return fe*ln2Hi + (lnm + fe*ln2Lo)
}

// DetPow 返回 x^y = e^(y·ln x)。
func DetPow(x, y float64) float64 {
	switch {
	case isNaN(x) || isNaN(y):
		return 0
	case y == 0:
		return 1
	case x == 1:
		return 1
	case x < 0:
		return 0
	case x == 0:
		if y > 0 {
			return 0
		}
		return math.MaxFloat64
	}
	return DetExp(y * DetLog(x))
}
