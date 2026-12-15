package screens

import (
	"bytes"
	"encoding/json"
	"testing"

	"wwgame/config"
	"wwgame/internal/render"
	"wwgame/internal/res"
)

func testContext(t *testing.T, regions bool) *Context {
	t.Helper()
	files, err := config.Files()
	if err != nil {
		t.Fatal(err)
	}
	var lines map[string]string
	if err := json.Unmarshal(files["lines.json"], &lines); err != nil {
		t.Fatal(err)
	}
	var drinks []struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(files["drinks.json"], &drinks); err != nil {
		t.Fatal(err)
	}
	var breeds []struct {
		ID    string `json:"id"`
		Color string `json:"color"`
	}
	if err := json.Unmarshal(files["breeds.json"], &breeds); err != nil {
		t.Fatal(err)
	}
	colors := map[string]render.Color{}
	for _, b := range breeds {
		if col, ok := render.ColorByHex(b.Color); ok {
			colors[b.ID] = col
		}
	}
	l, m, err := ParseUI(files["ui.json"], lines, colors, len(drinks))
	if err != nil {
		t.Fatal(err)
	}
	font, err := render.LoadFont(res.FontBin)
	if err != nil {
		t.Fatal(err)
	}
	return &Context{
		F: render.NewFrame(), Font: font, Lines: lines,
		Layout: l, Mock: m, ShowRegions: regions,
	}
}

// 逐项钉住 spec 5.2 的 8 个区域坐标（S6 交付的坐标对照表的自动化版本）。
func TestRegionsMatchSpec52(t *testing.T) {
	c := testContext(t, false)
	want := [8]struct {
		name string
		r    Rect
	}{
		{"topBar", Rect{0, 0, 480, 18}},
		{"counter", Rect{0, 18, 320, 172}},
		{"staffList", Rect{320, 18, 160, 136}},
		{"todayList", Rect{320, 154, 160, 60}},
		{"dialog", Rect{0, 190, 320, 80}},
		{"actions", Rect{320, 214, 160, 56}},
		{"resumeCard", Rect{220, 30, 96, 130}},
		{"popup", Rect{120, 45, 240, 180}},
	}
	if len(c.Layout.Regions) != len(want) {
		t.Fatalf("区域数 = %d, want %d", len(c.Layout.Regions), len(want))
	}
	for i, w := range want {
		got := c.Layout.Regions[i]
		if got.Name != w.name || got.Rect != w.r {
			t.Errorf("区域 %d = %s %+v, want %s %+v", i, got.Name, got.Rect, w.name, w.r)
		}
		if got.Label != rectLabel(w.r) {
			t.Errorf("%s 的坐标标签 = %q, want %q", w.name, got.Label, rectLabel(w.r))
		}
	}
	if c.Layout.TopBar != want[0].r || c.Layout.Counter != want[1].r ||
		c.Layout.StaffList != want[2].r || c.Layout.TodayList != want[3].r ||
		c.Layout.Dialog != want[4].r || c.Layout.Actions != want[5].r ||
		c.Layout.ResumeCard != want[6].r || c.Layout.Popup != want[7].r {
		t.Error("Layout 的命名字段与 regions 不一致")
	}
}

func TestValidScreens(t *testing.T) {
	for _, n := range Names() {
		if !Valid(n) {
			t.Errorf("%q 应是合法屏幕名", n)
		}
	}
	if Valid("") || Valid("zzz") {
		t.Error("空串与未知名字不应合法")
	}
}

func TestAllScreensDrawInPalette(t *testing.T) {
	for _, name := range Names() {
		c := testContext(t, false)
		Draw(name, c)
		colored := 0
		for i := 0; i < len(c.F.Pix); i += 4 {
			got := render.Color{
				R: c.F.Pix[i], G: c.F.Pix[i+1], B: c.F.Pix[i+2], A: c.F.Pix[i+3],
			}
			ok := false
			for _, p := range render.Palette {
				if p == got {
					ok = true
					break
				}
			}
			if !ok {
				t.Fatalf("%s：像素 %d 不在 16 色调色板里：%+v", name, i/4, got)
			}
			if got != render.Outline {
				colored++
			}
		}
		if colored < 1000 {
			t.Errorf("%s 只画了 %d 个非底色像素", name, colored)
		}
	}
}

func TestShowRegionsChangesFrame(t *testing.T) {
	plain := testContext(t, false)
	Draw(screenVisitor, plain)
	withBoxes := testContext(t, true)
	Draw(screenVisitor, withBoxes)
	if bytes.Equal(plain.F.Pix, withBoxes.F.Pix) {
		t.Error("打开区域框后帧缓冲应变化")
	}
	for _, reg := range withBoxes.Layout.Regions {
		if withBoxes.F.At(reg.Rect.X, reg.Rect.Y) != render.Gold {
			t.Errorf("%s 的左上角没有画区域框", reg.Name)
		}
	}
}

func TestMockTextsInFont(t *testing.T) {
	c := testContext(t, false)
	for key, s := range c.Mock.Texts {
		for _, r := range s {
			if !c.Font.Has(r) {
				t.Errorf("%s 的字符 %q 不在字体里（B-5）", key, r)
			}
		}
	}
	for _, staff := range c.Mock.Staff {
		for _, r := range staff.Name + staff.Status {
			if !c.Font.Has(r) {
				t.Errorf("员工名/状态 %q 不在字体里", r)
			}
		}
	}
}
