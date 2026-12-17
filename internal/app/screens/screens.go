package screens

// S6 的 8 张静态画面（spec 5.2、5.3、7.5 S6）。
// 只画像素、不做交互、不调用内核；所有文字来自 lines.json，颜色只用 5.5 的 16 色。

import "wwgame/internal/render"

const (
	kEllipsis     = "ui.ellipsis"
	kTopWeek      = "ui.top.week"
	kTopGold      = "ui.top.gold"
	kTopSettings  = "ui.top.settings"
	kStaffTitle   = "ui.staff.title"
	kStaffEmpty   = "ui.staff.empty"
	kTodayTitle   = "ui.today.title"
	kTodayVisits  = "ui.today.visitors"
	kDialogIdle   = "ui.dialog.idle"
	kDialogName   = "ui.dialog.name"
	kDialogTell   = "ui.dialog.tell"
	kDialogReason = "ui.dialog.reason"
	kResumeTitle  = "ui.resume.title"
	kResumeWage   = "ui.resume.wage"
	kResumeSkills = "ui.resume.skills"
	kActionCards  = "ui.action.cards"
	kActionBook   = "ui.action.handbook"
	kActionOpen   = "ui.action.open"
	kActionNext   = "ui.action.next"
	kPopupOK      = "ui.popup.ok"
	kPopupClose   = "ui.popup.close"
	kPopupPage    = "ui.popup.page"

	screenTitle     = "title"
	screenLedger    = "ledger"
	screenNewspaper = "newspaper"
	screenVisitor   = "visitor"
	screenOpen      = "open"
	screenEvening   = "evening"
	screenHandbook  = "handbook"
	screenEnding    = "ending"
)

// Names 返回 2.10 规定的 8 个屏幕名（顺序固定）。
func Names() [8]string {
	return [8]string{
		screenTitle, screenLedger, screenNewspaper, screenVisitor,
		screenOpen, screenEvening, screenHandbook, screenEnding,
	}
}

// Valid 报告屏幕名是否为 8 个之一。
func Valid(name string) bool {
	for _, n := range Names() {
		if n == name {
			return true
		}
	}
	return false
}

// Draw 画一张静态画面；ShowRegions 时最后叠加 5.2 的区域框。
func Draw(name string, c *Context) {
	switch name {
	case screenTitle:
		drawTitle(c)
	case screenLedger:
		drawLedger(c)
	case screenNewspaper:
		drawNewspaper(c)
	case screenVisitor:
		drawVisitor(c)
	case screenOpen:
		drawOpen(c)
	case screenEvening:
		drawEvening(c)
	case screenHandbook:
		drawHandbook(c)
	case screenEnding:
		drawEnding(c)
	}
	if c.ShowRegions {
		DrawRegions(c)
	}
}

// DrawRegions 画 5.2 的 8 个区域：1 像素框 + ASCII 的 x,y,w,h 坐标标签（A141）。
func DrawRegions(c *Context) {
	for _, reg := range c.Layout.Regions {
		r := reg.Rect
		c.F.StrokeRect(r.X, r.Y, r.W, r.H, render.Gold)
		w := c.Font.Measure(reg.Label, 1)
		c.F.FillRect(r.X+1, r.Y+1, w+2, c.Font.CellH, render.Outline)
		c.F.Text(c.Font, r.X+2, r.Y+1, reg.Label, render.Milk, 1)
	}
}

// ---------------------------------------------------------------- 公共控件

func (c *Context) text(key string) string {
	if s, ok := c.Mock.Texts[key]; ok {
		return s
	}
	return c.Lines[key]
}

func (c *Context) line(x, y int, key string, col render.Color) int {
	return c.F.Text(c.Font, x, y, c.text(key), col, 1)
}

// fitted 一行最多 max 个汉字，超长截断加省略号，禁止缩小字号（5.1）。
func (c *Context) fitted(x, y int, s string, col render.Color, max int) int {
	if max <= 0 {
		max = c.Layout.DialogMaxChars
	}
	count, end := 0, len(s)
	for i := range s {
		if count >= max {
			end = i
			break
		}
		count++
	}
	if end < len(s) {
		x = c.F.Text(c.Font, x, y, s[:end], col, 1)
		return c.F.Text(c.Font, x, y, c.Lines[kEllipsis], col, 1)
	}
	return c.F.Text(c.Font, x, y, s, col, 1)
}

func (c *Context) panel(r Rect, fill render.Color) {
	c.F.FillRect(r.X, r.Y, r.W, r.H, fill)
	// S8：有 ui_panel 时叠加九宫格边框，缺素材仍是纯色 + 描边。
	if !c.F.DrawPanel9(c.Atlas, "ui_panel", r.X, r.Y, r.W, r.H) {
		c.F.StrokeRect(r.X, r.Y, r.W, r.H, render.Outline)
	}
}

// button 的 state：0 常态、1 禁用、2 按下（5.7 的三态占位）。
func (c *Context) button(r Rect, label string, state int) {
	fill, fg := render.Cream, render.Outline
	switch state {
	case 1:
		fill, fg = render.Gray, render.PanelDark
	case 2:
		fill = render.Gold
	}
	c.F.FillRect(r.X, r.Y, r.W, r.H, fill)
	// 5.6 的 ui_button 帧序是 常态 / 按下 / 禁用，与这里的 state 顺序不同。
	atlasState := 0
	if state == 1 {
		atlasState = 2
	} else if state == 2 {
		atlasState = 1
	}
	if !c.F.DrawButton3(c.Atlas, "ui_button", r.X, r.Y, r.W, r.H, atlasState) {
		c.F.StrokeRect(r.X, r.Y, r.W, r.H, render.Outline)
	}
	w := c.Font.Measure(label, 1)
	x := r.X + (r.W-w)/2
	if x < r.X+1 {
		x = r.X + 1
	}
	y := r.Y + (r.H-c.Font.CellH)/2
	if y < r.Y {
		y = r.Y
	}
	// v2.4 / S8-b：按像素宽截断，避免长文案溢出后被相邻按钮的面板覆盖（①）。
	c.fittedWidth(x, y, label, fg, r.W-4)
}

// photo 画狗狗证件照；缺素材时回退蓝底占位证件照（5.6、5.7）。
func (c *Context) photo(x, y, w, h int, sprite, breed string) {
	if sprite != "" && c.F.DrawSprite(c.Atlas, sprite, 0, x, y) {
		return
	}
	c.F.PlaceholderPhoto(x, y, w, h, c.bodyColor(breed))
}

// idPhoto 画狗狗证件照（A258）：crop 是立绘 sprite 第 0 帧里的头部区域 [sx, sy, w, h]，
// 1:1 不缩放地画在 (x, y)；缺素材或未配置裁切时回退蓝底占位证件照，不 panic。
func (c *Context) idPhoto(x, y int, crop Rect, sprite, breed string) {
	if crop.W > 0 && crop.H > 0 &&
		c.F.DrawSpritePart(c.Atlas, sprite, 0, crop.X, crop.Y, crop.W, crop.H, x, y) {
		return
	}
	c.F.PlaceholderPhoto(x, y, crop.W, crop.H, c.bodyColor(breed))
}

// resumePhotoLayout 返回简历小卡里证件照矩形，以及照片右侧品种 / 性格文字的 x 与可用宽度（A258）。
// 文字区右缘留 4 像素；裁切未配置（宽为 0）时文字仍从原来的 x+38 起。
func resumePhotoLayout(l Layout, card Rect) (photo Rect, textX, textW int) {
	photo = Rect{card.X + 4, card.Y + 16, l.ResumePhoto.W, l.ResumePhoto.H}
	textX = photo.X + photo.W + 2
	if photo.W <= 0 {
		textX = card.X + 38
	}
	return photo, textX, card.X + card.W - 4 - textX
}

// buttonIcon uses only the free space beside a centered label.
func (c *Context) buttonIcon(r Rect, label string, icon int) {
	if icon >= 0 && (r.W-c.Font.Measure(label, 1))/2 >= 14 {
		c.F.DrawSprite(c.Atlas, "ui_icons", icon, r.X+4, r.Y+(r.H-8)/2)
	}
}

// fittedWidth 按像素宽截断并补省略号；只遍历 rune、不分配内存（B-8）。
func (c *Context) fittedWidth(x, y int, s string, col render.Color, width int) int {
	if c.Font.Measure(s, 1) <= width {
		return c.F.Text(c.Font, x, y, s, col, 1)
	}
	ell := c.Lines[kEllipsis]
	avail := width - c.Font.Measure(ell, 1)
	if avail < 0 {
		avail = 0
	}
	used, end := 0, len(s)
	for i, r := range s {
		w := c.Font.Advance(r)
		if used+w > avail {
			end = i
			break
		}
		used += w
	}
	if end < len(s) {
		x = c.F.Text(c.Font, x, y, s[:end], col, 1)
		return c.F.Text(c.Font, x, y, ell, col, 1)
	}
	return c.F.Text(c.Font, x, y, s, col, 1)
}

// 图标序号对应 5.6 中 ui_icons 的横排序列。
const (
	iconCoin        = 0
	iconNews        = 3
	iconOpportunity = 4
	iconWarning     = 5
	iconGear        = 6
	iconCards       = 7
	iconBook        = 8
	iconTrash       = 9
	iconLock        = 10
	iconArrow       = 11
)

func (c *Context) icon(x, y, index int, col render.Color) {
	if !c.F.DrawSprite(c.Atlas, "ui_icons", index, x, y) {
		c.F.PlaceholderIcon(x, y, 8, col)
	}
}

func (c *Context) newsIcon(x, y int, tag string) {
	switch tag {
	case "info":
		c.icon(x, y, iconNews, render.NewsBlue)
	case "opportunity":
		c.icon(x, y, iconOpportunity, render.Gold)
	case "warning":
		c.icon(x, y, iconWarning, render.Tomato)
	default:
		c.icon(x, y, -1, render.Gray)
	}
}

func (c *Context) avatar(x, y int, breed string) {
	if !c.F.DrawSprite(c.Atlas, "dog_"+breed+"_icon", 0, x, y) {
		c.F.PlaceholderIcon(x, y, c.Layout.StaffIcon, c.bodyColor(breed))
	}
}

func (c *Context) drinkIcon(x, y, right int, sprite string) {
	if sprite != "" && x+8 <= right {
		c.F.DrawSprite(c.Atlas, sprite, 0, x, y)
	}
}

func (c *Context) cafeBackground() {
	r := c.Layout.Counter
	if !c.F.DrawSprite(c.Atlas, "bg_cafe", 0, r.X, r.Y) {
		c.F.PlaceholderBackground(r.X, r.Y, r.W, r.H)
	}
}

func (c *Context) cafeForeground(frame int, open bool) {
	r := c.Layout.Counter
	const counterHeight, pawsWidth, pawsOffset = 40, 64, -2
	y := r.Y + r.H - counterHeight
	if !c.F.DrawSprite(c.Atlas, "fg_counter", 0, r.X, y) {
		c.F.PlaceholderCounterFront(r.X, y, r.W, counterHeight)
	}
	pawsY := y + pawsOffset
	if open {
		pawsY = r.Y + c.Layout.OpenPawsY
	}
	if !c.F.DrawSprite(c.Atlas, "cat_paws", frame, r.X+(r.W-pawsWidth)/2, pawsY) {
		c.F.PlaceholderPaws(r.X, pawsY-pawsOffset, r.W, counterHeight)
	}
}

func (c *Context) visitor(sprite, breed, mark string, frame, x, y int) {
	if c.F.DrawSprite(c.Atlas, sprite, frame, x, y) {
		return
	}
	l := c.Layout
	if breed != "npc" {
		c.F.PlaceholderDog(x, y, l.PortraitW, l.PortraitH, c.bodyColor(breed))
		return
	}
	if sprite != "dog_npc" && c.F.DrawSprite(c.Atlas, "dog_npc", frame, x, y) {
		return
	}
	c.F.PlaceholderNPC(x, y, l.PortraitW, l.PortraitH, render.Latte)
	if mark != "" {
		c.F.Text(c.Font, x+(l.PortraitW-c.Font.Measure(mark, 1))/2, y, mark, render.Outline, 1)
	}
}

const customerPortraitW = 96

var customerPortraits = [...]string{
	"patron_01", "patron_02", "patron_03", "patron_04", "patron_05",
	"patron_06", "patron_07", "patron_08", "patron_09", "patron_10",
	"patron_11", "patron_12", "patron_13", "patron_14", "patron_15",
	"patron_16", "patron_17", "patron_18", "patron_19", "patron_20",
}

// CustomerSprites selects a portrait and legacy fallback without advancing game RNG.
func CustomerSprites(seed uint32, day int32, order int) (portrait, fallback string) {
	const step uint64 = 0x9e3779b97f4a7c15
	const n = uint64(len(customerPortraits))
	key := (uint64(seed)<<32 | uint64(uint32(day))) + step*uint64(order)
	for {
		// SplitMix64 finalizer; skip the excess values before reducing to the pool size.
		h := key
		h = (h ^ h>>30) * 0xbf58476d1ce4e5b9
		h = (h ^ h>>27) * 0x94d049bb133111eb
		h ^= h >> 31
		if h >= (^uint64(0)%n+1)%n {
			legacy := [...]string{"customer_1", "customer_2", "customer_3", "customer_4"}
			return customerPortraits[h%n], legacy[h/n%uint64(len(legacy))]
		}
		key += step
	}
}

func (c *Context) customerSprite(sprite string, frame, x, y int, turn bool) bool {
	if turn {
		return c.F.DrawSpriteFlipped(c.Atlas, sprite, frame, x, y)
	}
	return c.F.DrawSprite(c.Atlas, sprite, frame, x, y)
}

// counterAnchorHalf：visitorCounterX（128）是 64 宽立绘时代的左边缘，柜台中央 = x + 32。
// 近景顾客仍以此为中心（A248）；立绘加宽到 96 后不再用 PortraitW 推算（A250）。
const counterAnchorHalf = 32

func (c *Context) customer(sprite, fallback string, frame, x int, turn bool) {
	l := c.Layout
	cx, y := x+counterAnchorHalf, l.Counter.Y+l.CustomerPortraitY
	if !c.customerSprite(sprite, frame, cx-customerPortraitW/2, y, turn) {
		y = l.Counter.Y + l.Counter.H - 64
		cx = x + 8
		if !c.customerSprite(fallback, frame, x, y, turn) {
			c.F.PlaceholderCustomer(x, y, render.Mint)
		}
	}
	if turn {
		mark := c.Lines["ui.open.lost"]
		c.F.Text(c.Font, cx-c.Font.Measure(mark, 1)/2, y-10, mark, render.Tomato, 1)
	}
}

func starColor(star int) render.Color {
	switch star {
	case 1:
		return render.Cream
	case 2:
		return render.Caramel
	case 3:
		return render.Gold
	case 4:
		return render.Mint
	case 5:
		return render.Milk
	}
	return render.Gray
}

func (c *Context) starRow(x, y int, stars []int) {
	cell := c.Layout.DrinkCell
	for i := 0; i < c.Layout.DrinkCount && i < len(stars); i++ {
		c.F.FillRect(x+i*(cell+1), y, cell, cell, starColor(stars[i]))
		c.F.StrokeRect(x+i*(cell+1), y, cell, cell, render.Outline)
	}
}

// fatigueRow 是员工列表右侧的疲劳值格子（5 格，每格 20 点；A237）。
// 满格用 Tomato 提示该休息；只用 16 色，不做分配（B-8）。
func (c *Context) fatigueRow(x, y, fatigue int) {
	cell := c.Layout.DrinkCell
	const cells = 5
	for i := 0; i < cells; i++ {
		col := render.Gray
		if fatigue > i*20 {
			col = render.Mint
			if fatigue >= 80 {
				col = render.Tomato
			}
		}
		c.F.FillRect(x+i*(cell+1), y, cell, cell, col)
		c.F.StrokeRect(x+i*(cell+1), y, cell, cell, render.Outline)
	}
}

func (c *Context) bodyColor(breed string) render.Color {
	if col, ok := c.Mock.BreedColors[breed]; ok {
		return col
	}
	return render.Coffee
}

// Btn 是对话框里的一个选项按钮。
type Btn struct {
	Label    string
	Disabled bool
}

// BaseOpts 描述 5.2 主画面八区域的静态内容。
type BaseOpts struct {
	Phase                              string
	VisitorBreed, CustomerSprite       string
	CustomerFallback, DrinkSprite      string
	ShowVisitor, ShowResume, Evening   bool
	DialogName, DialogLine, DialogTell string
	DialogReason                       string
	Options                            []Btn
	Main                               string
	MainDisabled                       bool
}

// drawBase 画 5.2 的完整主画面（8 个区域），坐标全部取自 Layout。
func drawBase(c *Context, o BaseOpts) {
	l := c.Layout
	c.F.Clear(render.Outline)

	// 顶栏
	c.panel(l.TopBar, render.PanelDark)
	c.line(l.TopBar.X+4, l.TopBar.Y+3, kTopWeek, render.Milk)
	c.line(l.TopBar.X+l.TopBar.W/2, l.TopBar.Y+3, o.Phase, render.Latte)
	gold := c.text(kTopGold)
	c.F.Text(c.Font, l.TopBar.X+l.TopBar.W-8-c.Font.Measure(gold, 1)-12,
		l.TopBar.Y+3, gold, render.Gold, 1)
	c.icon(l.TopBar.X+l.TopBar.W-10, l.TopBar.Y+4, iconCoin, render.Gold)

	c.cafeBackground()
	if o.CustomerSprite != "" {
		c.customer(o.CustomerSprite, o.CustomerFallback, 0, l.VisitorCounterX, false)
	}
	if o.ShowVisitor {
		c.visitor(c.text("mock.visitorSprite"), o.VisitorBreed, "", 0,
			l.VisitorCounterX, l.Counter.Y+l.Counter.H-l.PortraitH-28)
	}
	c.cafeForeground(0, o.CustomerSprite != "")
	if o.Evening {
		c.F.Dim(l.Counter.X, l.Counter.Y, l.Counter.W, l.Counter.H)
	}

	// 员工列表
	c.panel(l.StaffList, render.Cream)
	c.line(l.StaffList.X+4, l.StaffList.Y+2, kStaffTitle, render.Outline)
	rowY := l.StaffList.Y + l.LineHeight + 4
	for i := 0; i < l.StaffRowsMax; i++ {
		y := rowY + i*l.StaffRowH
		if y+l.StaffRowH > l.StaffList.Y+l.StaffList.H {
			break
		}
		if i >= len(c.Mock.Staff) {
			dashedRow(c, l.StaffList.X+4, y, l.StaffList.W-8, l.StaffRowH-2)
			c.fitted(l.StaffList.X+22, y+2, c.text(kStaffEmpty), render.Gray, l.DialogMaxChars)
			continue
		}
		s := c.Mock.Staff[i]
		// 一行 20px：16×16 头像 | 名字 | 状态 | 6 个 8×8 饮品格；心情条在名字下方。
		c.avatar(l.StaffList.X+4, y+2, s.Breed)
		c.fitted(l.StaffList.X+22, y+2, s.Name, render.Outline, l.DialogMaxChars/4)
		c.fitted(l.StaffList.X+50, y+2, s.Status, statusColor(s.Status, c), l.DialogMaxChars/4)
		barCol := render.Mint
		if s.Mood < 30 {
			barCol = render.Tomato
		}
		c.F.FillRect(l.StaffList.X+22, y+l.StaffRowH-4, l.MoodBarW, l.MoodBarH, render.Gray)
		c.F.FillRect(l.StaffList.X+22, y+l.StaffRowH-4,
			l.MoodBarW*s.Mood/100, l.MoodBarH, barCol)
		c.starRow(l.StaffList.X+80, y+3, s.Stars)
	}

	// 今日事项
	c.panel(l.TodayList, render.Cream)
	c.line(l.TodayList.X+4, l.TodayList.Y+2, kTodayTitle, render.Outline)
	ny := l.TodayList.Y + l.LineHeight + 3
	for i, item := range c.Mock.News {
		y := ny + i*l.LineHeight
		if y+l.LineHeight > l.TodayList.Y+l.TodayList.H-12 {
			break
		}
		c.newsIcon(l.TodayList.X+4, y+1, item.Tag)
		c.fitted(l.TodayList.X+16, y, item.Text, render.Outline, l.DialogMaxChars)
	}
	c.line(l.TodayList.X+4, l.TodayList.Y+l.TodayList.H-13, kTodayVisits, render.DarkMint)

	// 对话框
	c.panel(l.Dialog, render.PanelDark)
	dx := l.Dialog.X + 6
	name := o.DialogName
	if name == "" {
		name = c.text(o.Phase)
	}
	c.fitted(dx, l.Dialog.Y+3, name, render.Milk, l.DialogMaxChars)
	line := o.DialogLine
	if line == "" {
		line = c.text(kDialogIdle)
	}
	c.fitted(dx, l.Dialog.Y+4+l.LineHeight, line, render.Cream, l.DialogMaxChars)
	if o.DialogTell != "" {
		y := l.Dialog.Y + 4 + 2*l.LineHeight
		end := c.fitted(dx, y, o.DialogTell, render.Gray, l.DialogMaxChars)
		c.drinkIcon(end+4, y+2, l.Dialog.X+l.Dialog.W-4, o.DrinkSprite)
	}
	optN := len(o.Options)
	if optN > l.DialogMaxOptions {
		optN = l.DialogMaxOptions
	}
	if optN > 0 {
		pad := 6
		bw := (l.Dialog.W - pad*(optN+1)) / optN
		bh := l.MinHit
		by := l.Dialog.Y + l.Dialog.H - bh - 4
		for i := 0; i < optN; i++ {
			state := 0
			if o.Options[i].Disabled {
				state = 1
			}
			c.button(Rect{l.Dialog.X + pad + i*(bw+pad), by, bw, bh}, o.Options[i].Label, state)
		}
	}
	if o.DialogReason != "" {
		c.fitted(dx, l.Dialog.Y+l.Dialog.H-l.MinHit-4-l.LineHeight,
			o.DialogReason, render.Tomato, l.DialogMaxChars)
	}

	// 行动区
	c.panel(l.Actions, render.PanelDark)
	smallW, smallH := (l.Actions.W-12)/2, l.MinHit
	c.button(Rect{l.Actions.X + 4, l.Actions.Y + 3, smallW, smallH}, c.text(kActionCards), 0)
	c.button(Rect{l.Actions.X + 8 + smallW, l.Actions.Y + 3, smallW, smallH}, c.text(kActionBook), 0)
	state := 0
	if o.MainDisabled {
		state = 1
	}
	c.button(Rect{l.Actions.X + 4, l.Actions.Y + smallH + 8, l.Actions.W - 8, smallH + 2}, o.Main, state)

	// 简历小卡（只在访客画面出现）
	if o.ShowResume {
		drawResumeCard(c)
	}
}

func statusColor(status string, c *Context) render.Color {
	switch status {
	case c.text("ui.staff.on"):
		return render.DarkMint
	case c.text("ui.staff.leave"):
		return render.Tomato
	}
	return render.Gray
}

func dashedRow(c *Context, x, y, w, h int) {
	for i := 0; i < w; i += 6 {
		c.F.HLine(x+i, y, 4, render.Gray)
		c.F.HLine(x+i, y+h-1, 4, render.Gray)
	}
	c.F.VLine(x, y, h, render.Gray)
	c.F.VLine(x+w-1, y, h, render.Gray)
}

func drawResumeCard(c *Context) {
	r := c.Layout.ResumeCard
	lh := c.Layout.LineHeight
	c.panel(r, render.Cream)
	c.line(r.X+4, r.Y+3, kResumeTitle, render.Outline)
	breed := c.text("mock.visitorBreed")
	photo, tx, tw := resumePhotoLayout(c.Layout, r)
	c.idPhoto(photo.X, photo.Y, c.Layout.ResumePhoto, c.text("mock.visitorSprite"), breed)
	c.fittedWidth(tx, r.Y+18, c.text("mock.resumeBreed"), render.DarkBrown, tw)
	c.fittedWidth(tx, r.Y+18+lh, c.text("mock.resumeTrait"), render.Coffee, tw)
	c.line(r.X+4, r.Y+56, kResumeSkills, render.Gray)
	c.starRow(r.X+4, r.Y+56+lh, c.Mock.ResumeStars)
	c.line(r.X+4, r.Y+r.H-16, kResumeWage, render.Gold)
}

// drawPopupBase 画压暗的主画面 + 居中弹窗，返回弹窗矩形。
func drawPopupBase(c *Context, titleKey, paper string) Rect {
	drawBase(c, BaseOpts{
		Phase: "ui.phase.morning", Main: c.text(kActionOpen),
		DialogLine: c.text(kDialogIdle),
	})
	c.F.Dim(0, 0, render.W, render.H)
	r := c.Layout.Popup
	c.popupSurface(r, paper)
	c.line(r.X+6, r.Y+3, titleKey, render.Milk)
	return r
}

func (c *Context) popupSurface(r Rect, paper string) {
	c.F.FillRect(r.X, r.Y, r.W, r.H, render.PanelDark)
	if paper == "" || !c.F.DrawSprite(c.Atlas, paper, 0, r.X, r.Y) {
		if !c.F.DrawPanel9(c.Atlas, "ui_panel", r.X, r.Y, r.W, r.H) {
			c.F.StrokeRect(r.X, r.Y, r.W, r.H, render.Milk)
		}
		c.F.HLine(r.X+1, r.Y+16, r.W-2, render.Milk)
	}
}

func (c *Context) popupParrot(r Rect, bodyEnd, frame int) {
	const size = 32
	// 报道、署名和按钮的位置不动；主播只占用正文后的右侧余白。
	if y := r.Y + r.H - 42 - size; y >= bodyEnd {
		c.F.DrawSprite(c.Atlas, "parrot_zhazha", frame, r.X+r.W-size-6, y)
	}
}

func popupFooter(c *Context, r Rect, leftKey, rightKey string) {
	y := r.Y + r.H - 20
	c.F.HLine(r.X+1, y-2, r.W-2, render.Outline)
	c.button(Rect{r.X + 6, y, 72, 16}, c.text(leftKey), 0)
	c.button(Rect{r.X + r.W - 78, y, 72, 16}, c.text(rightKey), 0)
}
