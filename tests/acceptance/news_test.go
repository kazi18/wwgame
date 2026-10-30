package acceptance

import (
	"testing"

	"wwgame/internal/core"
)

// #06、#07、#12：新闻乘数回落、名片意向度、数值截断（spec 3.11、3.8、3.1）。
// 直接调用导出的单步函数（ASSUMPTIONS A32），不依赖周结算里的随机"退烧"。

// #06 m = 1.5、持续期已结束，经过 1 次 / 2 次周结算 → 1.35 / 1.245
func TestA06_BreedNewsDecay(t *testing.T) {
	cfg := loadCfg(t)
	n := core.BreedNews{M: 1.5, HoldDaysLeft: 0}
	n = core.DecayBreedNews(n, cfg)
	approx(t, n.M, 1.35)
	n = core.DecayBreedNews(n, cfg)
	approx(t, n.M, 1.245)
}

// #07 名片 intent 100、该品种 m ≥ 1.3，经过 2 次周结算 → intent = 50
func TestA07_CardIntentHot(t *testing.T) {
	cfg := loadCfg(t)
	for _, m := range []float64{1.3, 1.5} {
		intent := int32(100)
		intent = core.WeeklyIntent(intent, m, cfg)
		intent = core.WeeklyIntent(intent, m, cfg)
		if intent != 50 {
			t.Errorf("m = %.1f：2 次周结算后 intent = %d, want 50", m, intent)
		}
	}
}

// #12 心情 −50、忠诚 +80 等越界修改 → 截断在 [0, 100]
func TestA12_StatClamp(t *testing.T) {
	cfg := loadCfg(t)
	cases := []struct {
		what      string
		got, want int32
	}{
		{"心情 30 − 50", core.ClampStat(30-50, cfg), 0},
		{"忠诚 60 + 80", core.ClampStat(60+80, cfg), 100},
		{"区间内 50", core.ClampStat(50, cfg), 50},
		{"下界 0", core.ClampStat(0, cfg), 0},
		{"上界 100", core.ClampStat(100, cfg), 100},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("%s → %d, want %d", c.what, c.got, c.want)
		}
	}
}
