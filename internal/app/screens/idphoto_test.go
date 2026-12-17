package screens

// A258：简历小卡 / 开局招聘弹窗的证件照取自立绘 dog_<breed> 第 0 帧的头部裁切。

import (
	"testing"

	"wwgame/internal/render"
)

// idPhotoDog 是一张 96×120、4 帧的假立绘：头在裁切区内，左右 / 下方各有一个裁切区外的标记，
// 第 1 帧同一位置换成别的颜色，用来确认画的是第 0 帧。
func idPhotoDog() atlasEntry {
	return atlasEntry{"dog_shiba", 96, 120, 4, []atlasMark{
		{0, 48, 20, 5},  // 头部（两个裁切区内）→ Palette[4]
		{0, 23, 20, 13}, // 两个裁切区左侧 → Palette[12]
		{0, 24, 20, 14}, // 开局裁切区左缘、简历裁切区外 → Palette[13]
		{0, 48, 40, 8},  // 简历裁切区下方、开局裁切区内 → Palette[7]
		{0, 48, 60, 9},  // 两个裁切区外 → Palette[8]
		{1, 48, 20, 6},  // 第 1 帧 → Palette[5]
	}}
}

func idPhotoHits(l Layout, n int) []Hit {
	var hits []Hit
	for i, r := range PopupButtonRects(l, n) {
		hits = append(hits, Hit{ID: string(rune('a' + i)), R: r, Label: "btn", Draw: true})
	}
	return hits
}

// hasInk 报告矩形内是否有 col 色像素。
func hasInk(c *Context, r Rect, col render.Color) bool {
	for y := r.Y; y < r.Y+r.H; y++ {
		for x := r.X; x < r.X+r.W; x++ {
			if c.F.At(x, y) == col {
				return true
			}
		}
	}
	return false
}

func TestIDPhotoCropsFromConfig(t *testing.T) {
	l := testContext(t, false).Layout
	if want := (Rect{30, 0, 36, 36}); l.ResumePhoto != want {
		t.Errorf("resumePhoto = %+v, want %+v", l.ResumePhoto, want)
	}
	if want := (Rect{24, 0, 48, 48}); l.T0Photo != want {
		t.Errorf("t0Photo = %+v, want %+v", l.T0Photo, want)
	}
	if want := (Rect{32, 0, 32, 40}); l.CardPhoto != want {
		t.Errorf("cardPhoto = %+v, want %+v", l.CardPhoto, want)
	}
	// 三个裁切都以 x=48 为中心，并盖住头部中心（头部约在 x∈[28,68)、y∈[0,44)）。
	for name, c := range map[string]Rect{"resumePhoto": l.ResumePhoto, "t0Photo": l.T0Photo, "cardPhoto": l.CardPhoto} {
		if c.X > 32 || c.X+c.W < 64 {
			t.Errorf("%s 水平范围 [%d,%d) 应盖住头部中心 x∈[32,64)", name, c.X, c.X+c.W)
		}
		if c.Y > 0 || c.Y+c.H < 36 || c.Y+c.H > l.PortraitH/2 {
			t.Errorf("%s 竖直范围 [%d,%d) 应从头顶起、盖住大部分头部", name, c.Y, c.Y+c.H)
		}
	}
	bad := Rect{30, 0, 36, 36}
	if photoCrop([]int{30, 0, 36}) != (Rect{}) || photoCrop([]int{30, 0, 36, 36, 1}) != (Rect{}) ||
		photoCrop([]int{30, 0, 0, 36}) != (Rect{}) || photoCrop([]int{-1, 0, 36, 36}) != (Rect{}) || photoCrop(nil) != (Rect{}) {
		t.Error("长度不是 4 或尺寸非法的裁切应视为未配置")
	}
	if photoCrop([]int{30, 0, 36, 36}) != bad {
		t.Error("合法裁切应原样转成 Rect")
	}
}

func TestResumeCardIDPhotoAndText(t *testing.T) {
	c := testContext(t, false)
	l := c.Layout
	c.Atlas = markedAtlas(t, idPhotoDog())
	skill := c.Lines["ui.resume.skills"]
	skills := []string{skill, skill, skill, skill}
	c.View = &View{Screen: "morning", ShowResume: true, VisitorSprite: "dog_shiba", VisitorBreed: "shiba",
		Resume: &ViewResume{PhotoSprite: "dog_shiba", Breed: c.Lines["breed.dachs_long"],
			Trait: c.Lines["shown.refined"], Wage: "ab", Skills: skills}}
	DrawFlow(c)
	card := l.ResumeCard
	photo, tx, tw := resumePhotoLayout(l, card)
	if want := (Rect{card.X + 4, card.Y + 16, 36, 36}); photo != want {
		t.Fatalf("简历证件照 = %+v, want %+v", photo, want)
	}
	wantPixel(t, c, photo.X+18, photo.Y+20, render.Palette[4]) // 第 0 帧 (48,20) 的头部
	wantPixel(t, c, photo.X+18, photo.Y+19, render.Cream)      // 透明像素不覆盖卡片底色
	// 裁切区外（x=29、y=40、y=60）与第 1 帧都不能出现。
	for _, p := range [][2]int{{photo.X - 1, photo.Y + 20}, {photo.X - 6, photo.Y + 20}, {photo.X + 18, photo.Y + 40}, {photo.X + 18, photo.Y + 60}} {
		if got := c.F.At(p[0], p[1]); got == render.Palette[12] || got == render.Palette[13] ||
			got == render.Palette[7] || got == render.Palette[8] || got == render.Palette[5] {
			t.Errorf("裁切区外的像素画到了 (%d,%d)：%v", p[0], p[1], got)
		}
	}

	// 品种 / 性格在照片右侧；4 个汉字完整画出，文字区不进入照片、不出卡片。
	if tx != photo.X+photo.W+2 || tx+tw != card.X+card.W-4 {
		t.Errorf("文字区 x=%d 宽 %d，应在照片右侧并止于卡片内沿", tx, tw)
	}
	for i, s := range []string{c.View.Resume.Breed, c.View.Resume.Trait} {
		if w := c.Font.Measure(s, 1); w > tw {
			t.Errorf("%q 宽 %dpx，超过可用宽度 %dpx，会被截断", s, w, tw)
		}
		last := Rect{tx + tw - 12, card.Y + 18 + i*l.LineHeight, 12, c.Font.CellH}
		if w := c.Font.Measure(s, 1); w < tw {
			last.X = tx + w - 12 // 不足 4 字时检查最后一个字
		}
		col := render.DarkBrown
		if i == 1 {
			col = render.Coffee
		}
		if !hasInk(c, last, col) {
			t.Errorf("%q 的第 4 个汉字没有画出来（文字区宽 %d）", s, tw)
		}
		if hasInk(c, Rect{photo.X, last.Y, photo.W, last.H}, col) {
			t.Errorf("%q 的文字压到了照片上", s)
		}
	}
	if hasInk(c, Rect{tx, card.Y, card.X + card.W - tx, 16}, render.DarkBrown) {
		t.Error("品种文字不应进入标题行")
	}

	// 技能行不能被挤掉：4 行都在照片下方完整画出，周薪行仍在卡片底部。
	if photo.Y+photo.H > card.Y+56 {
		t.Errorf("照片底边 %d 进入技能行（顶 %d）", photo.Y+photo.H, card.Y+56)
	}
	for i := range skills {
		row := Rect{card.X + 4, card.Y + 56 + i*l.LineHeight, card.W - 8, c.Font.CellH}
		if !hasInk(c, row, render.Outline) {
			t.Errorf("第 %d 行技能没有画出", i+1)
		}
		if hasInk(c, Rect{photo.X, row.Y, photo.W, row.H}, render.Palette[4]) {
			t.Errorf("照片压到了第 %d 行技能", i+1)
		}
	}
	if !hasInk(c, Rect{card.X + 4, card.Y + card.H - 16, card.W - 8, c.Font.CellH}, render.Gold) {
		t.Error("周薪行没有画出")
	}
	if got := testing.AllocsPerRun(10, func() { DrawFlow(c) }); got != 0 {
		t.Errorf("带证件照简历卡的 DrawFlow 分配 %v 次，want 0（B-8）", got)
	}

	// 静态调试图的简历小卡同样裁自立绘头部。
	Draw(screenVisitor, c)
	wantPixel(t, c, photo.X+18, photo.Y+20, render.Palette[4])
}

func TestResumeCardIDPhotoFallback(t *testing.T) {
	c := testContext(t, false)
	l := c.Layout
	c.View = &View{Screen: "morning", ShowResume: true, VisitorSprite: "dog_shiba", VisitorBreed: "shiba",
		Resume: &ViewResume{PhotoSprite: "dog_shiba", Breed: "ab", Trait: "cd",
			Skills: []string{c.Lines["ui.resume.skills"]}}}
	photo, _, _ := resumePhotoLayout(l, l.ResumeCard)
	// 有图集但没有 dog_shiba：回退蓝底占位证件照，不 panic。
	c.Atlas = markedAtlas(t, atlasEntry{"dog_shiba_id", 32, 40, 1, []atlasMark{{0, 0, 0, 13}}})
	DrawFlow(c)
	wantPixel(t, c, photo.X+1, photo.Y+1, render.NewsBlue)
	if got := c.F.At(photo.X, photo.Y); got != render.Outline {
		t.Errorf("占位证件照应有描边，实际 %v", got)
	}
	// 没有图集 / 照片名对不上条目：同样回退，且不影响技能行。
	c.Atlas = nil
	DrawFlow(c)
	wantPixel(t, c, photo.X+1, photo.Y+1, render.NewsBlue)
	c.Atlas = markedAtlas(t, idPhotoDog())
	c.View.Resume.PhotoSprite = "dog_teddy"
	DrawFlow(c)
	wantPixel(t, c, photo.X+1, photo.Y+1, render.NewsBlue)
	// 品种为空时占位图用默认咖啡色，不 panic。
	c.View.Resume.PhotoSprite = ""
	c.Atlas = nil
	DrawFlow(c)
	// 未配置裁切：不画照片，文字从原来的位置起。
	c.Layout.ResumePhoto = Rect{}
	DrawFlow(c)
	if _, tx, tw := resumePhotoLayout(c.Layout, l.ResumeCard); tx != l.ResumeCard.X+38 || tw != l.ResumeCard.W-42 {
		t.Errorf("未配置裁切时文字区 x=%d 宽 %d", tx, tw)
	}
}

// t0Rows 按 viewmodel 的 popT0 顺序拼出 9 行（进度、候选、周薪、3 行饮品、吸引力、已录用、提示）。
func t0Rows(c *Context) []PopupRow {
	kv := func(key string, m map[string]string) string { return Format(c.Lines[key], m) }
	rows := []PopupRow{
		{Text: kv("ui.t0.progress", map[string]string{"n": "3", "m": "3"}), Color: render.Gold},
		{Text: kv("ui.t0.candidate", map[string]string{
			"n": c.Lines["ui.mock.dog1"], "b": c.Lines["breed.tianyuan"], "t": c.Lines["shown.shrewd"],
		}), Color: render.Milk},
		{Text: kv("ui.t0.stats", map[string]string{"w": "12345"}), Color: render.Cream},
	}
	for _, d := range []string{"drink.espresso", "drink.cappuccino", "drink.coldbrew"} {
		rows = append(rows, PopupRow{Text: kv("ui.t0.drink", map[string]string{"n": c.Lines[d], "s": "3"}), Color: render.Latte})
	}
	rows = append(rows,
		PopupRow{Text: kv("ui.t0.attr", map[string]string{"n": "100"}), Color: render.Gray},
		PopupRow{Text: kv("ui.t0.hired", map[string]string{"n": "2"}), Color: render.Mint},
		PopupRow{Text: c.Lines["ui.t0.hint"], Color: render.Gray},
	)
	return rows
}

func t0Photo(l Layout) *PopupPhoto {
	return &PopupPhoto{Sprite: "dog_shiba", Breed: "shiba",
		W: l.T0Photo.W, H: l.T0Photo.H, SX: l.T0Photo.X, SY: l.T0Photo.Y, Crop: true}
}

func TestT0PopupPhotoPixels(t *testing.T) {
	c := testContext(t, false)
	l := c.Layout
	c.Atlas = markedAtlas(t, idPhotoDog())
	c.View = &View{Screen: "morning", PopupHits: idPhotoHits(l, 4), Popup: &Popup{
		Title: c.Lines["ui.t0.title"], Rows: t0Rows(c), Photo: t0Photo(l),
	}}
	DrawFlow(c)
	r := l.Popup
	ph := PopupPhotoRect(r, c.View.Popup.Photo)
	if want := (Rect{r.X + r.W - 6 - 48, r.Y + 20, 48, 48}); ph != want {
		t.Fatalf("开局证件照 = %+v, want %+v", ph, want)
	}
	wantPixel(t, c, ph.X+24, ph.Y+20, render.Palette[4]) // 第 0 帧 (48,20) 的头部
	wantPixel(t, c, ph.X, ph.Y+20, render.Palette[13])   // 第 0 帧 (24,20)，在 48 宽裁切的左缘
	wantPixel(t, c, ph.X+24, ph.Y+40, render.Palette[7]) // 第 0 帧 (48,40)：简历裁切之外、开局裁切之内
	// 裁切区外与第 1 帧不出现。
	if got := c.F.At(ph.X-1, ph.Y+20); got == render.Palette[12] {
		t.Error("x=23 的标记在裁切区外，不应画出")
	}
	if got := c.F.At(ph.X+24, ph.Y+60); got == render.Palette[8] {
		t.Error("y=60 的标记在裁切区外，不应画出")
	}
	if got := c.F.At(ph.X+24, ph.Y+19); got == render.Palette[5] {
		t.Error("证件照必须取第 0 帧")
	}
	// 弹窗落下时照片跟着面板走，命中区不动。
	c.View.PopupOffset = -7
	DrawFlow(c)
	wantPixel(t, c, ph.X+24, ph.Y+20-7, render.Palette[4])
	wantPixel(t, c, ph.X+24, ph.Y+20, render.PanelDark)
}

func TestT0PopupTextDoesNotOverlapPhoto(t *testing.T) {
	c := testContext(t, false)
	l := c.Layout
	r := l.Popup
	p := &Popup{Title: c.Lines["ui.t0.title"], Rows: t0Rows(c), Photo: t0Photo(l)}
	ph := PopupPhotoRect(r, p.Photo)
	// 与照片同高的行：文案必须完整放得下（不改文案、不截断），且让出照片 + 4 像素。
	for i, row := range p.Rows {
		y := r.Y + 20 + i*l.LineHeight
		width := PopupTextWidth(l, r, p, y)
		inBand := y < ph.Y+ph.H && y+l.LineHeight > ph.Y
		want := r.W - 12
		if inBand {
			want -= p.Photo.W + 4
		}
		if width != want {
			t.Errorf("第 %d 行可用宽 %d, want %d", i, width, want)
		}
		if inBand {
			if w := c.Font.Measure(row.Text, 1); w > width {
				t.Errorf("第 %d 行 %q 宽 %dpx，放不进照片左侧的 %dpx", i, row.Text, w, width)
			}
			if r.X+6+c.Font.Measure(row.Text, 1) > ph.X {
				t.Errorf("第 %d 行文字右缘超过照片左缘 %d", i, ph.X)
			}
		}
	}
	// 照片不进入底部提示行（r.Y+r.H-36 起）与按钮行。
	if ph.Y+ph.H > r.Y+r.H-36 {
		t.Errorf("照片底边 %d 进入提示行（顶 %d）", ph.Y+ph.H, r.Y+r.H-36)
	}
	for i, h := range PopupButtonRects(l, 4) {
		if hr := HitRect(h, l); ph.Y+ph.H > hr.Y && ph.Y < hr.Y+hr.H &&
			ph.X < hr.X+hr.W && hr.X < ph.X+ph.W {
			t.Errorf("照片与按钮 %d 的命中区 %+v 重叠", i, hr)
		}
	}
	if ph.X+ph.W > r.X+r.W-6 || ph.X < r.X+r.W/2 {
		t.Errorf("照片 %+v 应位于弹窗右内侧", ph)
	}

	// 像素级：文字行不得在照片矩形及其左侧 4 像素间隔里留下任何墨迹。
	c.Atlas = markedAtlas(t, idPhotoDog())
	c.View = &View{Screen: "morning", PopupHits: idPhotoHits(l, 4), Popup: p}
	DrawFlow(c)
	guard := Rect{ph.X - 4, ph.Y, r.X + r.W - 6 - (ph.X - 4), ph.H}
	withText := make([]render.Color, guard.W*guard.H)
	for y := 0; y < guard.H; y++ {
		for x := 0; x < guard.W; x++ {
			withText[y*guard.W+x] = c.F.At(guard.X+x, guard.Y+y)
		}
	}
	c.View.Popup = &Popup{Title: p.Title, Rows: []PopupRow{{Text: "", Color: render.Cream}}, Photo: p.Photo}
	DrawFlow(c)
	for y := 0; y < guard.H; y++ {
		for x := 0; x < guard.W; x++ {
			if got := c.F.At(guard.X+x, guard.Y+y); got != withText[y*guard.W+x] {
				t.Fatalf("文字画进了照片区域：(%d,%d) = %v，无文字时为 %v",
					guard.X+x, guard.Y+y, got, withText[y*guard.W+x])
			}
		}
	}
	// 超长行按宽度截断加省略号，而不是溢出到照片或它的间隔上。
	hint := c.Lines["ui.t0.hint"]
	if c.Font.Measure(hint+hint, 1) <= r.W-12-p.Photo.W-4 {
		t.Fatalf("测试用的长行 %q 不够长", hint+hint)
	}
	long := &Popup{Title: p.Title, Photo: p.Photo, Rows: []PopupRow{{Text: hint + hint, Color: render.Milk}}}
	c.View.Popup = long
	DrawFlow(c)
	for x := ph.X - 4; x < r.X+r.W-6; x++ {
		for y := ph.Y; y < ph.Y+l.LineHeight; y++ {
			if c.F.At(x, y) == render.Milk {
				t.Fatalf("超长行溢出到照片左侧间隔 (%d,%d)", x, y)
			}
		}
	}
	if !hasInk(c, Rect{r.X + 6, ph.Y, ph.X - 4 - r.X - 6, l.LineHeight}, render.Milk) {
		t.Error("超长行仍应在照片左侧显示截断后的文字")
	}
	if got := testing.AllocsPerRun(10, func() { DrawFlow(c) }); got != 0 {
		t.Errorf("带证件照弹窗的 DrawFlow 分配 %v 次，want 0（B-8）", got)
	}
}

func TestT0PopupPhotoFallback(t *testing.T) {
	c := testContext(t, false)
	l := c.Layout
	p := &Popup{Title: "t0", Rows: t0Rows(c), Photo: t0Photo(l)}
	ph := PopupPhotoRect(l.Popup, p.Photo)
	c.View = &View{Screen: "morning", PopupHits: idPhotoHits(l, 4), Popup: p}
	// 有图集但缺立绘：蓝底占位证件照。
	c.Atlas = markedAtlas(t, atlasEntry{"dog_shiba_icon", 16, 16, 1, []atlasMark{{0, 0, 0, 13}}})
	DrawFlow(c)
	wantPixel(t, c, ph.X+1, ph.Y+1, render.NewsBlue)
	// 完全没有图集：同样回退，不 panic，文字行仍让出照片位置。
	c.Atlas = nil
	DrawFlow(c)
	wantPixel(t, c, ph.X+1, ph.Y+1, render.NewsBlue)
	if got := testing.AllocsPerRun(10, func() { DrawFlow(c) }); got != 0 {
		t.Errorf("回退占位证件照的 DrawFlow 分配 %v 次，want 0（B-8）", got)
	}
}

// Crop=false 的整张证件照仍受支持：行宽规则与原来一致。
func TestPopupPhotoNilAndWholeUnchanged(t *testing.T) {
	c := testContext(t, false)
	l := c.Layout
	r := l.Popup
	rows := t0Rows(c)
	plain := &Popup{Title: "t", Rows: rows}
	for i := range rows {
		if got := PopupTextWidth(l, r, plain, r.Y+20+i*l.LineHeight); got != r.W-12 {
			t.Errorf("没有照片时第 %d 行宽 = %d, want %d", i, got, r.W-12)
		}
	}
	whole := &Popup{Title: "t", Rows: rows, Photo: &PopupPhoto{Sprite: "dog_shiba_id", Breed: "shiba", W: 32, H: 40}}
	ph := PopupPhotoRect(r, whole.Photo)
	if want := (Rect{r.X + r.W - 6 - 32, r.Y + 20, 32, 40}); ph != want {
		t.Errorf("名片夹证件照 = %+v, want %+v", ph, want)
	}
	for i := range rows {
		y := r.Y + 20 + i*l.LineHeight
		want := r.W - 12
		if i < 3 { // 40 高的照片盖住第 0–2 行（第 2 行 y=r.Y+48 < r.Y+60）
			want -= 32 + 4
		}
		if got := PopupTextWidth(l, r, whole, y); got != want {
			t.Errorf("名片夹证件照旁第 %d 行宽 = %d, want %d", i, got, want)
		}
	}
	c.Atlas = markedAtlas(t, atlasEntry{"dog_shiba_id", 32, 40, 1, []atlasMark{{0, 0, 0, 13}, {0, 31, 39, 5}}})
	c.View = &View{Screen: "morning", Popup: whole}
	DrawFlow(c)
	wantPixel(t, c, ph.X, ph.Y, render.Palette[12])
	wantPixel(t, c, ph.X+31, ph.Y+39, render.Palette[4])
}

// cardPhoto 返回名片夹弹窗的证件照描述（与 viewmodel 的 popCards 一致）。
func cardPhoto(l Layout) *PopupPhoto {
	return &PopupPhoto{Sprite: "dog_shiba", Breed: "shiba",
		W: l.CardPhoto.W, H: l.CardPhoto.H, SX: l.CardPhoto.X, SY: l.CardPhoto.Y, Crop: true}
}

// A258：名片夹弹窗的证件照改为立绘第 0 帧头部裁切（ui.cardPhoto 32×40），
// 位置与行宽规则和原来的 32×40 整张证件照完全相同。
func TestCardPopupPhotoPixels(t *testing.T) {
	c := testContext(t, false)
	l := c.Layout
	r := l.Popup
	p := &Popup{Title: c.Lines["ui.cards.title"], Rows: t0Rows(c), Photo: cardPhoto(l)}
	ph := PopupPhotoRect(r, p.Photo)
	if want := (Rect{r.X + r.W - 6 - 32, r.Y + 20, 32, 40}); ph != want {
		t.Fatalf("名片夹证件照 = %+v, want %+v", ph, want)
	}
	for i := range p.Rows {
		y := r.Y + 20 + i*l.LineHeight
		want := r.W - 12
		if i < 3 { // 40 高：与原来一样只盖住第 0–2 行
			want -= 32 + 4
		}
		if got := PopupTextWidth(l, r, p, y); got != want {
			t.Errorf("第 %d 行可用宽 = %d, want %d", i, got, want)
		}
	}
	if ph.Y+ph.H > r.Y+r.H-36 {
		t.Errorf("照片底边 %d 进入提示行", ph.Y+ph.H)
	}
	for i, b := range PopupButtonRects(l, 4) {
		if hr := HitRect(b, l); ph.Y+ph.H > hr.Y {
			t.Errorf("照片进入按钮 %d 的命中区", i)
		}
	}

	c.Atlas = markedAtlas(t, idPhotoDog())
	c.View = &View{Screen: "morning", PopupHits: idPhotoHits(l, 4), Popup: p}
	DrawFlow(c)
	wantPixel(t, c, ph.X, ph.Y, render.PanelDark)        // 第 0 帧 (32,0)：透明，露出弹窗底色
	wantPixel(t, c, ph.X+16, ph.Y+20, render.Palette[4]) // 第 0 帧 (48,20) 的头部
	wantPixel(t, c, ph.X+15, ph.Y+39, render.PanelDark)  // 第 0 帧 (47,39)：裁切区右下角内的透明像素
	for _, m := range []struct {
		x, y int
		col  render.Color
	}{
		{-8, 20, render.Palette[13]}, // x=24 在 cardPhoto 左缘 (32) 之外
		{-1, 20, render.Palette[12]}, // x=23 在三个裁切之外
		{16, 40, render.Palette[7]},  // y=40 在 cardPhoto 下缘之外
		{16, 60, render.Palette[8]},  // y=60 在三个裁切之外
		{16, 20, render.Palette[5]},  // 第 1 帧
	} {
		if got := c.F.At(ph.X+m.x, ph.Y+m.y); got == m.col {
			t.Errorf("裁切区外 / 第 1 帧的像素画到了照片内偏移 (%d,%d)", m.x, m.y)
		}
	}
	if got := testing.AllocsPerRun(10, func() { DrawFlow(c) }); got != 0 {
		t.Errorf("带名片夹证件照的 DrawFlow 分配 %v 次，want 0（B-8）", got)
	}
}

func TestCardPopupPhotoFallback(t *testing.T) {
	c := testContext(t, false)
	l := c.Layout
	p := &Popup{Title: "cards", Rows: t0Rows(c), Photo: cardPhoto(l)}
	ph := PopupPhotoRect(l.Popup, p.Photo)
	c.View = &View{Screen: "morning", PopupHits: idPhotoHits(l, 4), Popup: p}
	// 只有旧的 dog_shiba_id：名片夹不再使用它，回退蓝底占位证件照。
	c.Atlas = markedAtlas(t, atlasEntry{"dog_shiba_id", 32, 40, 1, []atlasMark{{0, 0, 0, 13}}})
	DrawFlow(c)
	wantPixel(t, c, ph.X+1, ph.Y+1, render.NewsBlue)
	if got := c.F.At(ph.X, ph.Y); got == render.Palette[12] {
		t.Error("名片夹不应再画 dog_shiba_id 整图")
	}
	c.Atlas = nil
	DrawFlow(c)
	wantPixel(t, c, ph.X+1, ph.Y+1, render.NewsBlue)
	// 未配置裁切：照片宽 0，文字行恢复整行宽度，不 panic。
	p.Photo = &PopupPhoto{Sprite: "dog_shiba", Breed: "shiba", Crop: true}
	DrawFlow(c)
	if got := PopupTextWidth(l, l.Popup, p, l.Popup.Y+20); got != l.Popup.W-12 {
		t.Errorf("未配置裁切时第 0 行宽 = %d, want %d", got, l.Popup.W-12)
	}
	if got := testing.AllocsPerRun(10, func() { DrawFlow(c) }); got != 0 {
		t.Errorf("回退占位证件照的名片夹 DrawFlow 分配 %v 次，want 0（B-8）", got)
	}
}
