package core

import (
	"math"
	"testing"
)

// 参考值：mulberry32 的标准 JS 实现（node 运行）的前 8 个 uint32 输出。
func TestMulberry32MatchesJS(t *testing.T) {
	want := map[uint32][]uint32{
		0:          {1144304738, 1416247, 958946056, 627933444, 2007157716, 2340967985, 2642484575, 2787370982},
		1:          {2693262067, 11749833, 2265367787, 4213581821, 4159151403, 1207330352, 2632122864, 3095568220},
		12345:      {4207900869, 1317490944, 2079646450, 3513001552, 2187978186, 1492380277, 316786230, 3291647763},
		4294967295: {3850105811, 813802916, 3073704848, 4054706436, 3630262831, 2315588663, 2922715533, 2042566601},
	}
	for _, seed := range []uint32{0, 1, 12345, 4294967295} {
		r := Rng{State: seed}
		for i, w := range want[seed] {
			if got := r.NextU32(); got != w {
				t.Fatalf("seed %d 第 %d 个 = %d, want %d", seed, i, got, w)
			}
		}
	}
}

func TestRngRanges(t *testing.T) {
	r := Rng{State: 7}
	counts := make([]int, 5)
	for i := 0; i < 50000; i++ {
		f := r.Next01()
		if f < 0 || f >= 1 {
			t.Fatalf("Next01 = %v", f)
		}
		n := r.NextInt(5)
		if n < 0 || n >= 5 {
			t.Fatalf("NextInt(5) = %d", n)
		}
		counts[n]++
		if v := r.IntRange(2, 4); v < 2 || v > 4 {
			t.Fatalf("IntRange(2,4) = %d", v)
		}
	}
	for i, c := range counts {
		if c < 9000 || c > 11000 {
			t.Errorf("NextInt(5) 取 %d 的次数 %d，不够均匀", i, c)
		}
	}
	before := r.State
	if r.NextInt(0) != 0 || r.IntRange(3, 2) != 3 || r.State != before {
		t.Error("NextInt(0) / 空区间不应消耗随机数")
	}
}

func TestWeightedPick(t *testing.T) {
	r := Rng{State: 99}
	before := r.State
	if got := r.WeightedPick([]float64{0, 0}); got != -1 || r.State != before {
		t.Errorf("Σw = 0 应返回 -1 且不消耗随机数，got %d", got)
	}
	if got := r.WeightedPick(nil); got != -1 {
		t.Errorf("空列表应返回 -1，got %d", got)
	}
	for i := 0; i < 100; i++ {
		if got := r.WeightedPick([]float64{0, 3, 0}); got != 1 {
			t.Fatalf("唯一非零权重应总选中下标 1，got %d", got)
		}
	}
	counts := make([]int, 3)
	for i := 0; i < 60000; i++ {
		counts[r.WeightedPick([]float64{1, 0, 2})]++
	}
	if counts[1] != 0 || counts[0] < 19000 || counts[0] > 21000 {
		t.Errorf("按 1:0:2 抽取的分布 = %v", counts)
	}

	// 统一算法：取第一个累计和 > r 的项。构造 r = rng() × Σw 恰好落在边界上的情形。
	probe := Rng{State: 5}
	x := probe.Next01()
	r2 := Rng{State: 5}
	if got := r2.WeightedPick([]float64{x, 1 - x}); got != 1 {
		t.Errorf("累计和等于 r 时不应选中该项（要求 > r），got %d", got)
	}
}

func relErr(got, want float64) float64 {
	if want == 0 {
		return math.Abs(got)
	}
	return math.Abs(got-want) / math.Abs(want)
}

func TestDetExp(t *testing.T) {
	worst := 0.0
	for x := -700.0; x <= 700; x += 0.37 {
		if e := relErr(DetExp(x), math.Exp(x)); e > worst {
			worst = e
		}
	}
	for x := -2.0; x <= 2; x += 0.001 {
		if e := relErr(DetExp(x), math.Exp(x)); e > worst {
			worst = e
		}
	}
	if worst >= 1e-12 {
		t.Errorf("DetExp 最大相对误差 %.3g ≥ 1e-12", worst)
	}
	if DetExp(0) != 1 || DetExp(-800) != 0 || DetExp(math.NaN()) != 0 || DetExp(800) != math.MaxFloat64 {
		t.Error("DetExp 特殊值不对")
	}
}

func TestDetLog(t *testing.T) {
	worst := 0.0
	for x := 1e-300; x < 1e300; x *= 1.37 {
		if e := relErr(DetLog(x), math.Log(x)); e > worst {
			worst = e
		}
	}
	for x := 0.5; x <= 2; x += 0.0007 {
		if math.Abs(x-1) < 1e-9 {
			continue
		}
		if e := relErr(DetLog(x), math.Log(x)); e > worst {
			worst = e
		}
	}
	if worst >= 1e-12 {
		t.Errorf("DetLog 最大相对误差 %.3g ≥ 1e-12", worst)
	}
	if DetLog(1) != 0 || DetLog(0) != 0 || DetLog(-3) != 0 || DetLog(math.NaN()) != 0 {
		t.Error("DetLog 特殊值不对")
	}
}

func TestDetPow(t *testing.T) {
	worst := 0.0
	for x := 1e-3; x <= 1e3; x *= 1.07 {
		for y := -3.0; y <= 3; y += 0.05 {
			if e := relErr(DetPow(x, y), math.Pow(x, y)); e > worst {
				worst = e
			}
		}
	}
	// 3.6 的实际用法：Σattr / 280 的 0.8 次方
	for s := 1.0; s <= 2000; s += 0.5 {
		x := s / 280
		if e := relErr(DetPow(x, 0.8), math.Pow(x, 0.8)); e > worst {
			worst = e
		}
	}
	if worst >= 1e-12 {
		t.Errorf("DetPow 最大相对误差 %.3g ≥ 1e-12", worst)
	}
	if DetPow(1.7, 0) != 1 || DetPow(0, 0) != 1 || DetPow(0, 0.8) != 0 || DetPow(-2, 0.5) != 0 || DetPow(1, 123) != 1 {
		t.Error("DetPow 特殊值不对（DetPow(x, 0) 必须精确为 1）")
	}
}
