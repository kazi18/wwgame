//go:build wasip1

// Command wwgame-wasm 是微信小游戏的 wasm 外壳（spec 2.6、2.9）：GOOS=wasip1 + -buildmode=c-shared（WASI reactor）。
//
// 只用 //go:wasmexport 把 internal/app 的 Host 接口导出给 minigame/game.js；不含任何游戏逻辑与绘制。
// unsafe 只允许出现在本包（B-7）。参数只用 int32 / uint32 / uint64。
//
// 宿主调用顺序：_initialize → ww_init → 每帧 ww_frame；不调用 _start。
package main

import (
	"unsafe"

	"wwgame/internal/app"
)

// allocs 保存 ww_alloc 分配的缓冲，防止被 GC 回收；ww_free 时删除。
var allocs = map[uint32][]byte{}

// saveBuf 保存最近一次 ww_save_ptr 取到的存档，直到下一次 ww_save_ptr。
var saveBuf []byte

func addr(b []byte) uint32 {
	if len(b) == 0 {
		return 0
	}
	return uint32(uintptr(unsafe.Pointer(&b[0])))
}

//go:wasmexport ww_alloc
func wwAlloc(n int32) uint32 {
	if n <= 0 {
		return 0
	}
	b := make([]byte, n)
	p := addr(b)
	allocs[p] = b
	return p
}

//go:wasmexport ww_free
func wwFree(ptr uint32) {
	delete(allocs, ptr)
}

// ww_init：saveLen = 0 表示没有存档；savePtr 必须是 ww_alloc 返回的地址。返回 0 = 成功。
//
//go:wasmexport ww_init
func wwInit(savePtr uint32, saveLen int32) int32 {
	var save []byte
	if saveLen > 0 {
		b, ok := allocs[savePtr]
		if !ok || int(saveLen) > len(b) {
			return 2
		}
		save = b[:saveLen]
	}
	if err := app.Init(save); err != nil {
		return 1
	}
	return 0
}

//go:wasmexport ww_set_viewport
func wwSetViewport(w, h, sx, sy, sw, sh int32) {
	app.SetViewport(w, h, sx, sy, sw, sh)
}

//go:wasmexport ww_frame
func wwFrame(dtMs int32) {
	app.Frame(dtMs)
}

//go:wasmexport ww_framebuffer
func wwFramebuffer() uint32 {
	return addr(app.Framebuffer())
}

//go:wasmexport ww_blit_x
func wwBlitX() int32 { x, _, _, _ := app.BlitRect(); return x }

//go:wasmexport ww_blit_y
func wwBlitY() int32 { _, y, _, _ := app.BlitRect(); return y }

//go:wasmexport ww_blit_w
func wwBlitW() int32 { _, _, w, _ := app.BlitRect(); return w }

//go:wasmexport ww_blit_h
func wwBlitH() int32 { _, _, _, h := app.BlitRect(); return h }

//go:wasmexport ww_pointer
func wwPointer(kind, x, y int32) {
	app.Pointer(kind, x, y)
}

//go:wasmexport ww_save_dirty
func wwSaveDirty() int32 {
	if app.SaveDirty() {
		return 1
	}
	return 0
}

// ww_save_ptr 取当前存档并返回地址；随后用 ww_save_len 取长度（ASSUMPTIONS A52）。
//
//go:wasmexport ww_save_ptr
func wwSavePtr() uint32 {
	saveBuf = app.SaveData()
	return addr(saveBuf)
}

//go:wasmexport ww_save_len
func wwSaveLen() int32 {
	return int32(len(saveBuf))
}

//go:wasmexport ww_save_ack
func wwSaveAck() {
	app.SaveAck()
}

//go:wasmexport ww_debug_sim_hash
func wwDebugSimHash(seed uint32, weeks int32) uint64 {
	return app.DebugSimHash(seed, weeks)
}

// ww_debug_sim_hash_days：同上，按天数推进；只给 checkwasm hash 定位差异用，game.js 不调用（A110）。
//
//go:wasmexport ww_debug_sim_hash_days
func wwDebugSimHashDays(seed uint32, days int32) uint64 {
	return app.DebugSimHashDays(seed, days)
}

func main() {}
