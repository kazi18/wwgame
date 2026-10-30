package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
)

// WASI 桩函数，语义与 minigame/game.js 完全一致（spec 2.9；fd_prestat_get 见 ASSUMPTIONS A51）。
// checkwasm imports 要求 wasi_imports.txt 中每一项在这里和 game.js 里都有实现。
const (
	errnoOK     = 0
	errnoBADF   = 8
	errnoNOSYS  = 52
	ns          = 1_000_000
	iovecSize   = 8
	u32Size     = 4
	moduleWASI  = "wasi_snapshot_preview1"
	moduleNameW = "wwgame"
)

type stubFn func(m api.Module, args []uint64) uint32

var stubs = map[string]stubFn{
	"args_get":            ret(errnoOK),
	"args_sizes_get":      zeros2,
	"environ_get":         ret(errnoOK),
	"environ_sizes_get":   zeros2,
	"clock_time_get":      clockTimeGet,
	"fd_write":            fdWrite,
	"fd_read":             ret(errnoNOSYS),
	"fd_close":            ret(errnoOK),
	"fd_fdstat_get":       ret(errnoOK),
	"fd_fdstat_set_flags": ret(errnoOK),
	"fd_prestat_get":      ret(errnoBADF),
	"fd_prestat_dir_name": ret(errnoNOSYS),
	"poll_oneoff":         ret(errnoOK),
	"sched_yield":         ret(errnoOK),
	"random_get":          randomGet,
	"proc_exit":           procExit,
}

func ret(code uint32) stubFn {
	return func(api.Module, []uint64) uint32 { return code }
}

func zeros2(m api.Module, a []uint64) uint32 {
	m.Memory().WriteUint32Le(uint32(a[0]), 0)
	m.Memory().WriteUint32Le(uint32(a[1]), 0)
	return errnoOK
}

func clockTimeGet(m api.Module, a []uint64) uint32 {
	m.Memory().WriteUint64Le(uint32(a[2]), uint64(time.Now().UnixMilli())*ns)
	return errnoOK
}

func fdWrite(m api.Module, a []uint64) uint32 {
	iovs, n, out := uint32(a[1]), uint32(a[2]), uint32(a[3])
	mem := m.Memory()
	total := uint32(0)
	var msg []byte
	for i := uint32(0); i < n; i++ {
		p, _ := mem.ReadUint32Le(iovs + i*iovecSize)
		l, _ := mem.ReadUint32Le(iovs + i*iovecSize + u32Size)
		if b, ok := mem.Read(p, l); ok {
			msg = append(msg, b...)
		}
		total += l
	}
	fmt.Fprintf(os.Stderr, "[wasm] %s", msg)
	mem.WriteUint32Le(out, total)
	return errnoOK
}

func randomGet(m api.Module, a []uint64) uint32 {
	b, ok := m.Memory().Read(uint32(a[0]), uint32(a[1]))
	if ok {
		_, _ = rand.Read(b)
	}
	return errnoOK
}

func procExit(_ api.Module, a []uint64) uint32 {
	panic(fmt.Sprintf("proc_exit %d", uint32(a[0])))
}

var valTypes = map[byte]api.ValueType{
	0x7f: api.ValueTypeI32,
	0x7e: api.ValueTypeI64,
	0x7d: api.ValueTypeF32,
	0x7c: api.ValueTypeF64,
}

func toValTypes(b []byte) ([]api.ValueType, error) {
	out := make([]api.ValueType, len(b))
	for i, c := range b {
		v, ok := valTypes[c]
		if !ok {
			return nil, fmt.Errorf("unsupported value type 0x%x", c)
		}
		out[i] = v
	}
	return out, nil
}

// wasmGame 把 wasm 导出包装成和 internal/app 同形的调用。
type wasmGame struct {
	ctx context.Context
	rt  wazero.Runtime
	mod api.Module
}

func loadWasm(ctx context.Context, bin []byte, info *wasmInfo) (*wasmGame, error) {
	rt := wazero.NewRuntime(ctx)
	hb := rt.NewHostModuleBuilder(moduleWASI)
	seen := map[string]bool{}
	for _, im := range info.imports {
		if im.kind != kindFunc || seen[im.name] {
			continue
		}
		seen[im.name] = true
		fn, ok := stubs[im.name]
		if !ok {
			rt.Close(ctx)
			return nil, fmt.Errorf("no smoke stub for import %s", im.name)
		}
		params, err := toValTypes(im.typ.params)
		if err != nil {
			rt.Close(ctx)
			return nil, err
		}
		results, err := toValTypes(im.typ.results)
		if err != nil {
			rt.Close(ctx)
			return nil, err
		}
		f := fn
		hb.NewFunctionBuilder().WithGoModuleFunction(api.GoModuleFunc(func(ctx context.Context, m api.Module, stack []uint64) {
			r := f(m, stack)
			if len(results) > 0 {
				stack[0] = uint64(r)
			}
		}), params, results).Export(im.name)
	}
	if _, err := hb.Instantiate(ctx); err != nil {
		rt.Close(ctx)
		return nil, err
	}
	cfg := wazero.NewModuleConfig().WithName(moduleNameW).WithStartFunctions() // reactor：不调用 _start
	mod, err := rt.InstantiateWithConfig(ctx, bin, cfg)
	if err != nil {
		rt.Close(ctx)
		return nil, err
	}
	return &wasmGame{ctx: ctx, rt: rt, mod: mod}, nil
}

func (g *wasmGame) close() { g.rt.Close(g.ctx) }

func (g *wasmGame) call(name string, args ...uint64) (uint64, error) {
	f := g.mod.ExportedFunction(name)
	if f == nil {
		return 0, fmt.Errorf("missing export %s", name)
	}
	r, err := f.Call(g.ctx, args...)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", name, err)
	}
	if len(r) > 0 {
		return r[0], nil
	}
	return 0, nil
}

func i32(v int32) uint64 { return api.EncodeI32(v) }

func (g *wasmGame) read(ptr, n uint32) ([]byte, error) {
	b, ok := g.mod.Memory().Read(ptr, n)
	if !ok {
		return nil, fmt.Errorf("memory read out of range: %d+%d", ptr, n)
	}
	return append([]byte(nil), b...), nil
}

func (g *wasmGame) write(ptr uint32, b []byte) error {
	if !g.mod.Memory().Write(ptr, b) {
		return errors.New("memory write out of range")
	}
	return nil
}

func (g *wasmGame) blit() ([4]int32, error) {
	var r [4]int32
	for i, n := range []string{"ww_blit_x", "ww_blit_y", "ww_blit_w", "ww_blit_h"} {
		v, err := g.call(n)
		if err != nil {
			return r, err
		}
		r[i] = api.DecodeI32(v)
	}
	return r, nil
}
