package main

import (
	"context"
	"fmt"

	"github.com/tetratelabs/wazero/api"

	"wwgame/config"
	"wwgame/internal/app"
	"wwgame/internal/core"
)

// B-3（spec 6.3）：种子 1–20 各跑 8 周，原生 core.StateHash（经 app.DebugSimHash）与 wasm 的
// ww_debug_sim_hash 逐个相等。不一致时在该种子上逐天比较（ww_debug_sim_hash_days），
// 报告第一个不同的种子和天数。原生与 wasm 在同一进程里各自 Init(nil)，不读存档。
const (
	hashSeeds = 20
	hashWeeks = 8
)

// simHasher 是"跑 seed 若干天后的状态哈希"，原生与 wasm 各一个实现。
type simHasher interface {
	weeks(seed uint32, weeks int32) (uint64, error)
	days(seed uint32, days int32) (uint64, error)
}

type nativeHasher struct{}

func (nativeHasher) weeks(seed uint32, w int32) (uint64, error) {
	return app.DebugSimHash(seed, w), nil
}
func (nativeHasher) days(seed uint32, d int32) (uint64, error) {
	return app.DebugSimHashDays(seed, d), nil
}

type wasmHasher struct{ g *wasmGame }

func (h wasmHasher) weeks(seed uint32, w int32) (uint64, error) {
	return h.g.call("ww_debug_sim_hash", uint64(seed), i32(w))
}
func (h wasmHasher) days(seed uint32, d int32) (uint64, error) {
	return h.g.call("ww_debug_sim_hash_days", uint64(seed), i32(d))
}

func checkHash(root string) error {
	bin, info, err := loadInfo(root)
	if err != nil {
		return err
	}
	g, err := loadWasm(context.Background(), bin, info)
	if err != nil {
		return err
	}
	defer g.close()
	if _, err := g.call("_initialize"); err != nil {
		return fmt.Errorf("_initialize failed (Go runtime init): %w", err)
	}
	if rc, err := g.call("ww_init", 0, i32(0)); err != nil || api.DecodeI32(rc) != 0 {
		return fmt.Errorf("ww_init(0, 0) = %d, %v", api.DecodeI32(rc), err)
	}
	if err := app.Init(nil); err != nil {
		return fmt.Errorf("native app.Init: %w", err)
	}
	if err := compareHashes(nativeHasher{}, wasmHasher{g}, hashSeeds, hashWeeks, daysPerWeek()); err != nil {
		return err
	}
	fmt.Printf("[checkwasm] B-3 OK: seeds 1-%d x %d weeks, wasm StateHash identical to native\n", hashSeeds, hashWeeks)
	return nil
}

// compareHashes 逐个种子比较；第一个不一致的种子再逐天二分查找第一个不同的天。
func compareHashes(native, wasm simHasher, seeds uint32, weeks, perWeek int32) error {
	for seed := uint32(1); seed <= seeds; seed++ {
		nh, err := native.weeks(seed, weeks)
		if err != nil {
			return err
		}
		wh, err := wasm.weeks(seed, weeks)
		if err != nil {
			return err
		}
		if nh == 0 {
			return fmt.Errorf("seed %d: native hash is 0 (app not initialized?)", seed)
		}
		if nh == wh {
			continue
		}
		day, err := firstDiffDay(native, wasm, seed, weeks*perWeek)
		if err != nil {
			return err
		}
		return fmt.Errorf("B-3 mismatch: seed %d, %d weeks: native %016x, wasm %016x; states first differ after day %d (day 0 = CreateGame)",
			seed, weeks, nh, wh, day)
	}
	return nil
}

// daysPerWeek 从正式配置读（不写死 7）；读不到时返回 0，compareHashes 只做整周比较。
func daysPerWeek() int32 {
	files, err := config.Files()
	if err != nil {
		return 0
	}
	c, err := core.LoadConfig(files)
	if err != nil {
		return 0
	}
	return c.Balance.DaysPerWeek
}

// firstDiffDay：返回最小的 d（0 ≤ d ≤ maxDays），使跑 d 天后的哈希不同。
// 状态一旦不同就一直不同（哈希覆盖整个状态），所以可以二分。
func firstDiffDay(native, wasm simHasher, seed uint32, maxDays int32) (int32, error) {
	differs := func(d int32) (bool, error) {
		a, err := native.days(seed, d)
		if err != nil {
			return false, err
		}
		b, err := wasm.days(seed, d)
		return a != b, err
	}
	lo, hi := int32(0), maxDays
	for lo < hi {
		mid := (lo + hi) / 2
		bad, err := differs(mid)
		if err != nil {
			return 0, err
		}
		if bad {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	return lo, nil
}
