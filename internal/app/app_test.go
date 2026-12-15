package app

import (
	"bytes"
	"encoding/json"
	"testing"
	"unsafe"

	"wwgame/internal/render"
)

func mustInit(t *testing.T, save []byte) {
	t.Helper()
	if err := Init(save); err != nil {
		t.Fatal(err)
	}
}

func TestViewport(t *testing.T) {
	cases := []struct {
		name                   string
		pw, ph, sx, sy, sw, sh int32
		scale, x, y            int32
	}{
		{"window 1440x810", 1440, 810, 0, 0, 1440, 810, 3, 0, 0},
		{"phone 1334x750", 1334, 750, 0, 0, 1334, 750, 2, 187, 105},
		{"safe area", 2400, 1080, 88, 0, 2224, 1080, 4, 240, 0},
		{"odd remainder", 961, 541, 0, 0, 961, 541, 2, 0, 0},
		{"too small", 100, 50, 0, 0, 100, 50, 1, -190, -110},
		{"too small odd", 481, 269, 0, 0, 481, 269, 1, 0, -1},
		{"no safe area", 960, 540, 0, 0, 0, 0, 2, 0, 0},
	}
	for _, c := range cases {
		v := computeViewport(c.pw, c.ph, c.sx, c.sy, c.sw, c.sh)
		if v.scale != c.scale || v.x != c.x || v.y != c.y {
			t.Errorf("%s: scale=%d at (%d,%d), want %d at (%d,%d)", c.name, v.scale, v.x, v.y, c.scale, c.x, c.y)
		}
		_, _, w, h := v.blit()
		if w != render.W*v.scale || h != render.H*v.scale {
			t.Errorf("%s: blit %dx%d", c.name, w, h)
		}
	}
}

func TestToLogical(t *testing.T) {
	v := computeViewport(1334, 750, 0, 0, 1334, 750) // scale 2 at (187,105)
	cases := []struct {
		px, py int32
		x, y   int
		ok     bool
	}{
		{187, 105, 0, 0, true},
		{188, 106, 0, 0, true},
		{189, 107, 1, 1, true},
		{186, 105, 0, 0, false},
		{187, 104, 0, 0, false},
		{187 + 959, 105 + 539, 479, 269, true},
		{187 + 960, 105, 0, 0, false},
		{187, 105 + 540, 0, 0, false},
	}
	for _, c := range cases {
		x, y, ok := v.toLogical(c.px, c.py)
		if ok != c.ok || (ok && (x != c.x || y != c.y)) {
			t.Errorf("toLogical(%d,%d) = (%d,%d,%v), want (%d,%d,%v)", c.px, c.py, x, y, ok, c.x, c.y, c.ok)
		}
	}
}

func TestFramebufferAddressStable(t *testing.T) {
	p0 := unsafe.Pointer(&Framebuffer()[0])
	if len(Framebuffer()) != render.W*render.H*4 {
		t.Fatalf("len = %d", len(Framebuffer()))
	}
	Frame(16)
	mustInit(t, nil)
	SetViewport(1440, 810, 0, 0, 1440, 810)
	Frame(16)
	mustInit(t, nil)
	Frame(16)
	if unsafe.Pointer(&Framebuffer()[0]) != p0 {
		t.Fatal("帧缓冲地址变了")
	}
}

func TestDtClamp(t *testing.T) {
	mustInit(t, nil)
	Frame(-5)
	if st.clockMs != 0 {
		t.Errorf("dt = -5 后 clock = %d, want 0", st.clockMs)
	}
	Frame(1000)
	if st.clockMs != maxDtMs {
		t.Errorf("dt = 1000 后 clock = %d, want %d", st.clockMs, maxDtMs)
	}
	Frame(16)
	if st.clockMs != maxDtMs+16 {
		t.Errorf("clock = %d", st.clockMs)
	}
}

// S7（4.5、A145）：正式对局存档往返、ASCII、版本不符 / 损坏丢弃、Apply 后 dirty。
func TestFlowSaveRoundTrip(t *testing.T) {
	mustInit(t, nil)
	if st.flow.screen != scrTitle || st.flow.hasGame {
		t.Fatal("无存档时应停在开局页")
	}
	SetViewport(1334, 750, 0, 0, 1334, 750)
	if !StartSeed(20261203) {
		t.Fatal("StartSeed 失败")
	}
	if !st.flow.hasGame || st.flow.screen != scrMorning || st.flow.popup != popT0 {
		t.Fatalf("开局后 = %+v", st.flow)
	}
	clickHitByID(t, "t0.skip") // S8-b：完成 T-0 招聘后回到开业须知
	if st.flow.popup != popIntro {
		t.Fatalf("T-0 后应回到开业须知：%s", st.flow.popup)
	}
	clicks := st.clicks
	Pointer(pointerDown, 10, 10) // 画面外
	if st.clicks != clicks {
		t.Error("画面外的点击不应计数")
	}
	Pointer(pointerDown, 500, 320)
	if !SaveDirty() || st.ptrX != (500-187)/2 || st.ptrY != (320-105)/2 {
		t.Errorf("画面内点击：dirty=%v ptr=(%d,%d)", SaveDirty(), st.ptrX, st.ptrY)
	}

	data := append([]byte(nil), SaveData()...)
	for i, c := range data {
		if c >= 0x80 {
			t.Fatalf("存档第 %d 字节不是 ASCII", i)
		}
	}
	var f map[string]json.RawMessage
	if err := json.Unmarshal(data, &f); err != nil {
		t.Fatal(err)
	}
	if string(f["version"]) != "3" || len(f["game"]) < 2 || string(f["game"][0]) != "{" {
		t.Errorf("存档应含正式对局：%s", data[:minBytes(len(data), 120)])
	}
	SaveAck()
	if SaveDirty() {
		t.Fatal("SaveAck 后仍为 dirty")
	}

	mustInit(t, data)
	if !st.flow.hasGame || st.flow.game.Day != 1 || st.flow.screen != scrMorning || st.flow.popup != popIntro {
		t.Errorf("读档恢复：day=%d screen=%s popup=%s", st.flow.game.Day, st.flow.screen, st.flow.popup)
	}
	if !bytes.Equal(SaveData(), data) {
		t.Error("读档再存档，内容应相同（M-3）")
	}

	mustInit(t, bytes.Replace(data, []byte(`"version":3`), []byte(`"version":2`), 1))
	if st.flow.hasGame || st.flow.screen != scrTitle {
		t.Error("版本不符应丢弃存档并回开局页")
	}
	mustInit(t, []byte("{garbage"))
	if st.flow.hasGame || !st.ui.Grain {
		t.Errorf("损坏的存档应丢弃，ui = %+v", st.ui)
	}
	mustInit(t, []byte(`{"version":3,"game":null,"ui":{"grain":true}}`))
	if st.flow.hasGame {
		t.Error("game:null 应视为无存档（A145）")
	}
}

func minBytes(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func TestASCIIJSON(t *testing.T) {
	got := string(asciiJSON([]byte("{\"a\":\"喵😀\"}")))
	want := `{"a":"\u55b5\ud83d\ude00"}`
	if got != want {
		t.Errorf("asciiJSON = %s, want %s", got, want)
	}
	var v map[string]string
	if err := json.Unmarshal([]byte(got), &v); err != nil || v["a"] != "喵😀" {
		t.Errorf("转义后无法还原：%v %q", err, v["a"])
	}
}

func TestTestScreenDraws(t *testing.T) {
	mustInit(t, nil)
	if !DebugScreen("test", false) {
		t.Fatal("S1 测试画面的调试通道应可用")
	}
	SetViewport(960, 540, 0, 0, 960, 540)
	Frame(16)
	if fb.At(0, 0) != render.Gold || fb.At(render.W-1, render.H-1) != render.Gold {
		t.Error("边框应画在帧缓冲的最外圈")
	}
	for i, c := range render.Palette {
		if got := fb.At(stripX+i*barW+barW/2, stripY+barH/2); got != c {
			t.Errorf("色条 %d = %v, want %v", i, got, c)
		}
	}
	milk := 0
	for y := titleY; y < titleY+st.font.CellH*titleScale; y++ {
		for x := 0; x < render.W; x++ {
			if fb.At(x, y) == render.Milk {
				milk++
			}
		}
	}
	if milk == 0 {
		t.Error("标题没有画出来")
	}
	before := append([]byte(nil), Framebuffer()...)
	Pointer(pointerMove, 200, 200)
	Frame(16)
	if bytes.Equal(before, Framebuffer()) {
		t.Error("指针移动后画面应变化（十字）")
	}
}

func TestSteadyFrameNoAlloc(t *testing.T) {
	mustInit(t, nil)
	SetViewport(1440, 810, 0, 0, 1440, 810)
	Pointer(pointerMove, 300, 300)
	Frame(16)
	if n := testing.AllocsPerRun(50, func() { Frame(16) }); n != 0 {
		t.Errorf("稳定帧堆分配 %v 次, want 0", n)
	}
}

// S6：默认 Init(nil) 仍是 S1 测试画面；调试选屏与区域框只在调用后生效（ASSUMPTIONS A136、A137）。
func TestDebugScreenAndRegions(t *testing.T) {
	mustInit(t, nil)
	SetViewport(960, 540, 0, 0, 960, 540)
	Frame(0)
	before := append([]byte(nil), Framebuffer()...)

	if !DebugScreen("visitor", false) {
		t.Fatal("visitor 应是合法屏幕")
	}
	Frame(0)
	if bytes.Equal(before, Framebuffer()) {
		t.Error("静态画面应不同于 S1 测试画面")
	}
	plain := append([]byte(nil), Framebuffer()...)
	if !DebugScreen("", true) {
		t.Fatal("区域框开关应成功")
	}
	Frame(0)
	if bytes.Equal(plain, Framebuffer()) {
		t.Error("打开区域框后画面应变化")
	}
	if DebugScreen("zzz", false) {
		t.Error("未知屏幕名应返回 false")
	}
	mustInit(t, nil) // 复位，避免影响后续测试
}

// S6 的 8 张静态画面同样要求稳定帧 0 堆分配（B-8 的前置约束）。
func TestDebugScreensNoAlloc(t *testing.T) {
	names := [8]string{
		"title", "ledger", "newspaper", "visitor", "open", "evening", "handbook", "ending",
	}
	for _, name := range names {
		mustInit(t, nil)
		SetViewport(1440, 810, 0, 0, 1440, 810)
		if !DebugScreen(name, false) {
			t.Fatalf("%s 选屏失败", name)
		}
		Frame(16)
		if n := testing.AllocsPerRun(20, func() { Frame(16) }); n != 0 {
			t.Errorf("%s：稳定帧堆分配 %v 次, want 0", name, n)
		}
	}
	mustInit(t, nil)
}
