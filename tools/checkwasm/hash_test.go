package main

import (
	"strconv"
	"strings"
	"testing"
)

// fakeHasher：跑满 d 天后的"哈希"= d；从 divergeDay 起（含）加偏移，模拟那一天开始不一致。
type fakeHasher struct {
	divergeDay int32 // 0 = 永不
	seed       uint32
	perWeek    int32
}

func (f fakeHasher) days(seed uint32, d int32) (uint64, error) {
	h := uint64(d) + uint64(seed)<<32 + 1
	if f.divergeDay > 0 && seed == f.seed && d >= f.divergeDay {
		h += 1 << 20
	}
	return h, nil
}

func (f fakeHasher) weeks(seed uint32, w int32) (uint64, error) { return f.days(seed, w*f.perWeek) }

func TestCompareHashesReportsFirstDay(t *testing.T) {
	native := fakeHasher{perWeek: 7}
	if err := compareHashes(native, fakeHasher{perWeek: 7}, 20, 8, 7); err != nil {
		t.Fatalf("相同时不应报错：%v", err)
	}
	for _, day := range []int32{1, 13, 56} {
		wasm := fakeHasher{divergeDay: day, seed: 7, perWeek: 7}
		err := compareHashes(native, wasm, 20, 8, 7)
		if err == nil {
			t.Fatalf("第 %d 天开始不同，应报错", day)
		}
		msg := err.Error()
		if !strings.Contains(msg, "seed 7,") || !strings.Contains(msg, "after day "+strconv.Itoa(int(day))+" ") {
			t.Errorf("报错应指出种子 7、第 %d 天：%s", day, msg)
		}
	}
}
