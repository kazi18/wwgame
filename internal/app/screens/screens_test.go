package screens

import (
	"bytes"
	"encoding/binary"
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

type atlasMark struct{ frame, x, y, idx int }

type atlasEntry struct {
	name         string
	w, h, frames int
	marks        []atlasMark
}

func markedAtlas(t *testing.T, entries ...atlasEntry) *render.Atlas {
	t.Helper()
	data := []byte("WWA1\x01\x00")
	data = binary.LittleEndian.AppendUint16(data, uint16(len(entries)))
	for _, e := range entries {
		data = append(data, byte(len(e.name)))
		data = append(data, e.name...)
		for _, n := range [3]int{e.w, e.h, e.frames} {
			data = binary.LittleEndian.AppendUint16(data, uint16(n))
		}
		stride := (e.w*e.h + 1) / 2
		pix := make([]byte, stride*e.frames)
		for _, m := range e.marks {
			i := m.y*e.w + m.x
			pix[m.frame*stride+i/2] |= byte(m.idx << (4 * (i % 2)))
		}
		data = binary.LittleEndian.AppendUint32(data, uint32(len(pix)))
		data = append(data, pix...)
	}
	a, err := render.LoadAtlas(data)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func wantPixel(t *testing.T, c *Context, x, y int, want render.Color) {
	t.Helper()
	if got := c.F.At(x, y); got != want {
		t.Errorf("pixel (%d,%d) = %v, want %v", x, y, got, want)
	}
}

func TestCafeAssetLayeringAndIndependentFallbacks(t *testing.T) {
	c := testContext(t, false)
	bg := atlasEntry{"bg_cafe", 320, 172, 1, []atlasMark{{0, 8, 10, 13}, {0, 40, 134, 5}}}
	front := atlasEntry{"fg_counter", 320, 40, 1, []atlasMark{{0, 282, 12, 14}}}
	paws := atlasEntry{"cat_paws", 64, 24, 2, []atlasMark{{0, 8, 8, 8}, {1, 8, 8, 10}}}
	c.Atlas = markedAtlas(t, bg, front, paws)
	Draw(screenVisitor, c)
	wantPixel(t, c, 8, 28, render.Gold)
	wantPixel(t, c, 7, 28, render.Outline)   // transparent background does not reveal the old wall
	wantPixel(t, c, 40, 152, render.Caramel) // transparent counter preserves the background
	wantPixel(t, c, 282, 162, render.NewsBlue)
	wantPixel(t, c, 136, 156, render.Pink)
	wantPixel(t, c, 108, 146, render.Outline) // no unused placeholder paw

	c.View = &View{Screen: "morning", AmbientFrame: 1}
	DrawFlow(c)
	wantPixel(t, c, 136, 156, render.Mint)
	wantPixel(t, c, 108, 146, render.Outline)

	c.Atlas = markedAtlas(t, bg, paws)
	DrawFlow(c)
	wantPixel(t, c, 40, 152, render.Coffee) // used only when front is missing
	wantPixel(t, c, 136, 156, render.Mint)
	wantPixel(t, c, 108, 146, render.Outline)

	c.Atlas = markedAtlas(t, bg, front)
	DrawFlow(c)
	wantPixel(t, c, 40, 152, render.Caramel)
	wantPixel(t, c, 108, 146, render.Pink) // missing paws still fall back
}

func TestFlowSpritesAndPaper(t *testing.T) {
	c := testContext(t, false)
	c.Atlas = markedAtlas(t,
		// A250：立绘单帧 96×120（整图 384×120），访客左上角仍是 visitorCounterX。
		atlasEntry{"npc_mole_bean", 96, 120, 4, []atlasMark{{2, 0, 0, 10}}},
		atlasEntry{"dog_npc", 96, 120, 4, []atlasMark{{2, 0, 0, 13}}},
		atlasEntry{"dog_corgi_icon", 16, 16, 1, []atlasMark{{0, 0, 0, 8}}},
		atlasEntry{"customer_4", 16, 24, 2, []atlasMark{{1, 0, 0, 11}}},
		atlasEntry{"drink_latte", 8, 8, 1, []atlasMark{{0, 0, 0, 7}}},
		atlasEntry{"ui_icons", 8, 8, 12, []atlasMark{{6, 0, 0, 14}, {3, 0, 0, 8}}},
		atlasEntry{PaperNews, 240, 180, 1, []atlasMark{{0, 0, 0, 13}}},
		atlasEntry{PaperLedger, 240, 180, 1, []atlasMark{{0, 0, 0, 12}}},
		atlasEntry{"parrot_zhazha", 32, 32, 2, []atlasMark{{0, 0, 0, 9}, {1, 0, 0, 8}}},
	)
	py := visitorPortraitY(c.Layout)
	v := &View{Screen: "open", OrderDrink: "Latte", OrderDrinkSprite: "drink_latte",
		ShowVisitor: true, VisitorSprite: "npc_mole_bean", VisitorBreed: "npc", VisitorFrame: 2, VisitorX: 128,
		CustomerShow: true, CustomerSprite: "patron_04", CustomerFallback: "customer_4", CustomerFrame: 1, CustomerX: 24,
		Staff: []ViewStaff{{Breed: "corgi"}}, News: []ViewNews{{Tag: "info"}}, AmbientFrame: 1}
	c.View = v
	DrawFlow(c)
	wantPixel(t, c, 128, py, render.Mint)
	wantPixel(t, c, 324, 38, render.Pink)
	wantPixel(t, c, 24, 126, render.DarkMint)
	wantPixel(t, c, 10+c.Font.Measure(v.OrderDrink, 1), 224, render.Cream)
	wantPixel(t, c, GearRect(c.Layout).X+3, 4, render.NewsBlue)
	wantPixel(t, c, 324, 172, render.Pink)

	v.VisitorSprite = "npc_missing"
	DrawFlow(c)
	wantPixel(t, c, 128, py, render.Gold)

	v.Popup = &Popup{Paper: PaperNews, Rows: []PopupRow{{Text: "News", Color: render.Milk}}}
	v.PopupOffset = -7
	DrawFlow(c)
	wantPixel(t, c, 120, 38, render.Gold)
	wantPixel(t, c, 322, 144, render.Pink)
	if got := testing.AllocsPerRun(10, func() { DrawFlow(c) }); got != 0 {
		t.Errorf("DrawFlow with sprites and a newspaper allocated %v times, want 0", got)
	}

	v.Popup.Paper = PaperLedger
	DrawFlow(c)
	wantPixel(t, c, 120, 38, render.Tomato)
	wantPixel(t, c, 322, 144, render.PanelDark)
	Draw(screenLedger, c)
	wantPixel(t, c, 120, 45, render.Tomato)
	Draw(screenNewspaper, c)
	wantPixel(t, c, 120, 45, render.Gold)
	wantPixel(t, c, 322, 151, render.Milk)
}

func TestPatronPoolStableAndVaried(t *testing.T) {
	counts := make(map[string]int)
	const samples = 20000
	for i := 0; i < samples; i++ {
		portrait, fallback := CustomerSprites(20261215, 4, i)
		if again, backup := CustomerSprites(20261215, 4, i); again != portrait || backup != fallback {
			t.Fatalf("order %d was not stable: %q/%q then %q/%q", i, portrait, fallback, again, backup)
		}
		counts[portrait]++
	}
	if len(counts) != 20 {
		t.Fatalf("sample covered %d portraits, want 20", len(counts))
	}
	for _, name := range customerPortraits {
		if n := counts[name]; n < 850 || n > 1150 {
			t.Errorf("portrait %q selected %d times, expected near %d", name, n, samples/20)
		}
	}
	seedChanged, dayChanged := false, false
	for i := 0; i < 20; i++ {
		base, _ := CustomerSprites(20261215, 4, i)
		withSeed, _ := CustomerSprites(20261216, 4, i)
		withDay, _ := CustomerSprites(20261215, 5, i)
		seedChanged = seedChanged || base != withSeed
		dayChanged = dayChanged || base != withDay
	}
	if !seedChanged || !dayChanged {
		t.Errorf("appearances must depend on both seed (%v) and day (%v)", seedChanged, dayChanged)
	}
}

func TestPatronLayersTurnAndFallback(t *testing.T) {
	c := testContext(t, false)
	c.Atlas = markedAtlas(t,
		atlasEntry{"patron_01", 96, 120, 2, []atlasMark{
			{0, 0, 0, 10}, {1, 0, 0, 13}, {1, 0, 94, 13}, {1, 16, 93, 9},
		}},
		atlasEntry{"fg_counter", 320, 40, 1, []atlasMark{{0, 112, 11, 5}}},
		atlasEntry{"cat_paws", 64, 24, 2, []atlasMark{{0, 0, 0, 8}}},
	)
	c.View = &View{Screen: "open", CustomerShow: true, CustomerSprite: "patron_01", CustomerFallback: "customer_1", CustomerFrame: 1, CustomerX: 128}
	DrawFlow(c)
	wantPixel(t, c, 112, 67, render.Gold)     // standing portrait starts at x=160-96/2
	wantPixel(t, c, 112, 161, render.Caramel) // wooden foreground hides the shirt
	wantPixel(t, c, 128, 160, render.Pink)    // paws are drawn in front of both
	c.View.CustomerTurn = true
	DrawFlow(c)
	wantPixel(t, c, 207, 67, render.Gold) // same frame mirrored around the portrait center
	wantPixel(t, c, 112, 67, render.Cream)
	foundQuestion := false
	for y := 57; y < 67; y++ {
		for x := 154; x < 166; x++ {
			foundQuestion = foundQuestion || c.F.At(x, y) == render.Tomato
		}
	}
	if !foundQuestion {
		t.Error("turning customer should show a question mark above the portrait")
	}
	if got := testing.AllocsPerRun(10, func() { DrawFlow(c) }); got != 0 {
		t.Errorf("DrawFlow with a near portrait allocated %v times, want 0", got)
	}
	Draw(screenOpen, c)
	wantPixel(t, c, 112, 67, render.Mint) // static demo uses frame zero of patron_01
	wantPixel(t, c, 128, 160, render.Pink)

	c.Atlas = nil
	c.View.CustomerTurn = false
	DrawFlow(c)
	wantPixel(t, c, 133, 127, render.Mint) // neither sprite exists, draw legacy placeholder
}

// visitorPortraitY 与 drawFlowBase 的访客立绘左上角公式一致（柜台底 - 立绘高 - 28）。
func visitorPortraitY(l Layout) int {
	return l.Counter.Y + l.Counter.H - l.PortraitH - 28
}

// A250：96×120 立绘在柜台前仍被前景盖住底部约 12 像素，头顶不出柜台区域。
func TestVisitorPortraitBehindCounter(t *testing.T) {
	c := testContext(t, false)
	l := c.Layout
	if l.PortraitW != 96 || l.PortraitH != 120 {
		t.Fatalf("立绘规格应为 96×120，实际 %d×%d", l.PortraitW, l.PortraitH)
	}
	c.Atlas = markedAtlas(t,
		atlasEntry{"npc_laowang", 96, 120, 4, []atlasMark{
			{0, 48, 0, 13},   // 头顶
			{0, 48, 107, 14}, // 前景线之上的最后一行
			{0, 48, 108, 8},  // 前景线之下的第一行
			{0, 48, 119, 11}, // 脚底
		}},
	)
	top := visitorPortraitY(l)
	frontTop := l.Counter.Y + l.Counter.H - 40
	if top < l.Counter.Y {
		t.Errorf("立绘头顶 y=%d 高出柜台区域（顶 %d）", top, l.Counter.Y)
	}
	if bottom := top + l.PortraitH; bottom-frontTop != 12 {
		t.Errorf("立绘底边 y=%d，柜台前景顶 y=%d，应被盖住 12 像素", bottom, frontTop)
	}
	c.View = &View{Screen: "morning", ShowVisitor: true, VisitorSprite: "npc_laowang",
		VisitorBreed: "npc", VisitorX: l.VisitorCounterX}
	DrawFlow(c)
	x := l.VisitorCounterX + 48
	wantPixel(t, c, x, top, render.Gold)
	wantPixel(t, c, x, top+107, render.NewsBlue)
	wantPixel(t, c, x, top+108, render.Outline) // 柜台前景的上沿盖住立绘底部
	wantPixel(t, c, x, top+119, render.Coffee)
	// 近景顾客（96 宽）仍以柜台中央 x=160 为中心，不随 PortraitW 漂移。
	if cx := l.VisitorCounterX + counterAnchorHalf; cx != l.Counter.X+l.Counter.W/2 {
		t.Errorf("近景顾客中心 x=%d，应为柜台中央 %d", cx, l.Counter.X+l.Counter.W/2)
	}
	if got := testing.AllocsPerRun(10, func() { DrawFlow(c) }); got != 0 {
		t.Errorf("DrawFlow with a 96x120 visitor allocated %v times, want 0", got)
	}
}

// A250：老王商店的名片卡——头像取立绘第 0 帧顶部裁切，缺素材回退 NPC 占位图，
// 不遮挡文字行，也不与任何按钮的命中区重叠。
func TestShopCardFaceFallbackAndNoOverlap(t *testing.T) {
	c := testContext(t, false)
	l := c.Layout
	panel := atlasEntry{"ui_panel", 24, 24, 1, nil}
	owner := atlasEntry{"npc_laowang", 96, 120, 4, []atlasMark{
		{0, 10, 10, 13},  // 头部（在裁切区内）
		{0, 50, 100, 13}, // 身体（在裁切区外，不该画出来）
	}}
	var rows []PopupRow
	for i := 0; i < 4; i++ {
		rows = append(rows, PopupRow{Text: "row", Color: render.Cream})
	}
	var hits []Hit
	for i, r := range PopupButtonRects(l, 3) {
		hits = append(hits, Hit{ID: string(rune('a' + i)), R: r, Label: "btn", Draw: true})
	}
	c.View = &View{Screen: "morning", PopupHits: hits, Popup: &Popup{
		Title: "shop", Rows: rows,
		Card: &PopupCard{Sprite: "npc_laowang", Name: "ab", Role: "cd"},
	}}

	card, face, text, ok := PopupCardRects(l, l.Popup, 4)
	if !ok {
		t.Fatal("4 行商店弹窗应放得下名片卡")
	}
	if want := (Rect{126, 125, 228, 76}); card != want {
		t.Errorf("名片卡 = %+v, want %+v", card, want)
	}
	if want := (Rect{134, 133, 96, 60}); face != want {
		t.Errorf("头像裁切 = %+v, want %+v", face, want)
	}
	if text.X != face.X+face.W+popupCardEdge || text.X+text.W != card.X+card.W-popupCardEdge {
		t.Errorf("文字区 = %+v，应位于头像右侧、卡片内沿", text)
	}
	for i, r := range PopupRowRects(l, 4) {
		if card.Y < r.Y+r.H {
			t.Errorf("名片卡顶 %d 压到第 %d 行（底 %d）", card.Y, i, r.Y+r.H)
		}
	}
	for i, h := range hits {
		if hr := HitRect(h.R, l); card.Y+card.H > hr.Y {
			t.Errorf("名片卡底 %d 进入按钮 %d 的命中区（顶 %d）", card.Y+card.H, i, hr.Y)
		}
	}

	c.Atlas = markedAtlas(t, owner, panel)
	DrawFlow(c)
	wantPixel(t, c, face.X+10, face.Y+10, render.Gold)  // 第 0 帧 (10,10) 的头像
	wantPixel(t, c, face.X+50, face.Y+59, render.Cream) // 第 0 帧 y=100 的身体不在裁切区内
	lastRow := PopupRowRects(l, 4)[3]
	foundRowText := false
	for yy := lastRow.Y; yy < lastRow.Y+lastRow.H && !foundRowText; yy++ {
		for xx := lastRow.X; xx < lastRow.X+lastRow.W; xx++ {
			if c.F.At(xx, yy) == render.Cream {
				foundRowText = true
				break
			}
		}
	}
	if !foundRowText {
		t.Error("名片卡不应挤掉最后一行文字")
	}
	if got := testing.AllocsPerRun(10, func() { DrawFlow(c) }); got != 0 {
		t.Errorf("DrawFlow with a popup card allocated %v times, want 0", got)
	}

	// 缺 npc_laowang：回退 PlaceholderNPC，不 panic。
	c.Atlas = markedAtlas(t, panel)
	DrawFlow(c)
	wantPixel(t, c, face.X+20, face.Y+9, render.Latte)
	c.Atlas = nil
	DrawFlow(c) // 无图集：纯色面板 + 占位 NPC，同样不 panic
	wantPixel(t, c, face.X+20, face.Y+9, render.Latte)
}

// A250：行数太多、空白带放不下名片时不画，而不是挤压文字行。
func TestPopupCardNeedsFreeBand(t *testing.T) {
	l := testContext(t, false).Layout
	if _, _, _, ok := PopupCardRects(l, l.Popup, 9); ok {
		t.Error("9 行弹窗没有空白带，不应放名片卡")
	}
	if _, _, _, ok := PopupCardRects(l, l.Popup, 8); ok {
		t.Error("8 行弹窗的空白带不足 76 高，不应放名片卡")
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

// v2.7：大电视素材直接画在柜台背景之上，缺条目时回退程序化电视框。
func TestDrawFlowTVNewsSprite(t *testing.T) {
	c := testContext(t, false)
	c.Atlas = markedAtlas(t, atlasEntry{"tv_news", 64, 32, 1, []atlasMark{{0, 10, 10, 14}}})
	c.View = &View{Screen: "morning", TVHeadline: ""}
	DrawFlow(c)
	wantPixel(t, c, c.Layout.TV.X+10, c.Layout.TV.Y+10, render.NewsBlue)
	c.Atlas = markedAtlas(t)
	DrawFlow(c)
	wantPixel(t, c, c.Layout.TV.X, c.Layout.TV.Y, render.Outline)
}
