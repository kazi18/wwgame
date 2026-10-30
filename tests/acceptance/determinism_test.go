package acceptance

import (
	"strconv"
	"testing"

	"wwgame/internal/core"
)

// #09、#14、#19：确定性、存档往返、长跑稳定性（spec 2.7、2.5、4.5）。

// #09 同一 seed、同一操作序列跑 8 周两次 → 两次 ToJSON 完全相同
func TestA09_Deterministic(t *testing.T) {
	cfg := loadCfg(t)
	for _, seed := range []uint32{testSeed, 7} {
		run := func() []byte {
			s := newGame(t, cfg, seed)
			s = advance(cfg, s, maxDays)
			requireEnded(t, s)
			return mustJSON(t, s)
		}
		sameJSON(t, "seed "+strconv.Itoa(int(seed)), run(), run())
	}
}

// #14 任意时刻 FromJSON(ToJSON(&s)) 后继续跑 7 天 → 与不经过序列化的结果 ToJSON 完全相同
func TestA14_SaveRoundTrip(t *testing.T) {
	cfg := loadCfg(t)

	roundTrip := func(t *testing.T, s core.GameState) core.GameState {
		t.Helper()
		b := mustJSON(t, s)
		r, err := core.FromJSON(b)
		if err != nil {
			t.Fatalf("FromJSON: %v", err)
		}
		sameJSON(t, "ToJSON(FromJSON(ToJSON(s)))", mustJSON(t, r), b)
		return r
	}

	// 早晨存档点：分别在 0 / 3 / 6 / 7 / 20 次 AdvanceDay 之后（第 1、4、7、8、21 天早晨）。
	for _, k := range []int{0, 3, 6, 7, 20} {
		t.Run("morning_after_"+strconv.Itoa(k), func(t *testing.T) {
			s := advance(cfg, newGame(t, cfg, testSeed), k)
			if s.Phase != core.PhaseMorning || s.Day != int32(k+1) {
				t.Fatalf("%d 次 AdvanceDay 后应为第 %d 天 morning，实际 phase=%q day=%d", k, k+1, s.Phase, s.Day)
			}
			r := roundTrip(t, s)
			a := advance(cfg, s, 7)
			b := advance(cfg, r, 7)
			if a.Day != s.Day+7 {
				t.Fatalf("继续跑 7 天后应为第 %d 天，实际 %d", s.Day+7, a.Day)
			}
			sameJSON(t, "继续跑 7 天", mustJSON(t, b), mustJSON(t, a))
		})
	}

	// 打烊存档点：第 3 天 evening（含当天时间线），继续：答复晚间访客 → nextDay → 6 次 AdvanceDay。
	t.Run("evening_day3", func(t *testing.T) {
		s := advance(cfg, newGame(t, cfg, testSeed), 2)
		s = playToEvening(t, cfg, s)
		r := roundTrip(t, s)
		cont := func(x core.GameState) core.GameState {
			return advance(cfg, finishEvening(t, cfg, x), 6)
		}
		a := cont(s)
		b := cont(r)
		if a.Day != s.Day+7 {
			t.Fatalf("继续跑 7 天后应为第 %d 天，实际 %d", s.Day+7, a.Day)
		}
		sameJSON(t, "继续跑 7 天", mustJSON(t, b), mustJSON(t, a))
	})
}

// #19 种子 1–20 各跑 8 周（AdvanceDay）→ 全程不 panic；存档 JSON 全是 ASCII，长度 < 512KB
func TestA19_LongRunStable(t *testing.T) {
	cfg := loadCfg(t)
	const maxSave = 512 * 1024
	for seed := uint32(1); seed <= 20; seed++ {
		t.Run("seed_"+strconv.Itoa(int(seed)), func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("panic: %v", r)
				}
			}()
			s := newGame(t, cfg, seed)
			for i := 0; i < maxDays && s.Phase != core.PhaseEnded; i++ {
				s = core.AdvanceDay(&s, cfg)
				b := mustJSON(t, s)
				for j, c := range b {
					if c >= 0x80 {
						t.Fatalf("第 %d 天存档第 %d 字节不是 ASCII", s.Day, j)
					}
				}
				if len(b) >= maxSave {
					t.Fatalf("第 %d 天存档 %d 字节，超过 512KB", s.Day, len(b))
				}
			}
			requireEnded(t, s)
			if _, err := core.FromJSON(mustJSON(t, s)); err != nil {
				t.Fatalf("FromJSON: %v", err)
			}
		})
	}
}
