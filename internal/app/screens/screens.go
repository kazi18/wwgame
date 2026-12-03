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
	kActionSkip   = "ui.action.skip"
	kActionX1     = "ui.action.x1"
	kActionX2     = "ui.action.x2"
	kActionX4     = "ui.action.x4"
	kActionPlay   = "ui.action.playing"
	kPopupOK      = "ui.popup.ok"
	kPopupClose   = "ui.popup.close"
	kPopupPage    = "ui.popup.page"
	kOpenFloat    = "ui.open.float"
	kOpenLost     = "ui.open.lost"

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
	c.F.StrokeRect(r.X, r.Y, r.W, r.H, render.Outline)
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
	c.panel(r, fill)
	w := c.Font.Measure(label, 1)
	x := r.X + (r.W-w)/2
	if x < r.X+1 {
		x = r.X + 1
	}
	y := r.Y + (r.H-c.Font.CellH)/2
	if y < r.Y {
		y = r.Y
	}
	c.F.Text(c.Font, x, y, label, fg, 1)
}

func (c *Context) icon(x, y int, col render.Color) {
	c.F.PlaceholderIcon(x, y, 8, col)
}

func tagColor(tag string) render.Color {
	switch tag {
	case "info":
		return render.NewsBlue
	case "opportunity":
		return render.Gold
	case "warning":
		return render.Tomato
	}
	return render.Gray
}

func starColor(star int) render.Color {
	switch star {
	case 1:
		return render.Cream
	case 2:
		return render.Caramel
	case 3:
		return render.Gold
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
	Phase                                     string
	VisitorBreed                              string
	ShowVisitor, ShowResume, Evening          bool
	DialogName, DialogLine, DialogTell        string
	DialogReason                              string
	Options                                   []Btn
	Main                                      string
	MainDisabled, Speeds, Float, OpenPlayback bool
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
	c.icon(l.TopBar.X+l.TopBar.W-10, l.TopBar.Y+4, render.Gold)

	// 柜台场景
	c.F.PlaceholderBackground(l.Counter.X, l.Counter.Y, l.Counter.W, l.Counter.H)
	if o.ShowVisitor {
		px := l.VisitorCounterX
		py := l.Counter.Y + l.Counter.H - l.PortraitH - 28
		c.F.PlaceholderDog(px, py, l.PortraitW, l.PortraitH, c.bodyColor(o.VisitorBreed))
	}
	if o.Float {
		c.F.Text(c.Font, l.VisitorCounterX+l.PortraitW, l.Counter.Y+60, c.text(kOpenFloat), render.Gold, 1)
	}
	c.F.PlaceholderCounter(l.Counter.X, l.Counter.Y+l.Counter.H-40, l.Counter.W, 40)
	if o.OpenPlayback {
		guestColors := [3]render.Color{render.Mint, render.Latte, render.Pink}
		for i := 0; i < len(guestColors); i++ {
			c.F.PlaceholderCustomer(l.VisitorDoorX+i*28, l.Counter.Y+l.Counter.H-64,
				guestColors[i])
		}
		c.F.Text(c.Font, l.VisitorDoorX+34, l.Counter.Y+l.Counter.H-72,
			c.Lines[kOpenLost], render.Tomato, 1)
	}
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
		c.F.PlaceholderIcon(l.StaffList.X+4, y+2, l.StaffIcon, c.bodyColor(s.Breed))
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
		c.icon(l.TodayList.X+4, y+1, tagColor(item.Tag))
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
		c.fitted(dx, l.Dialog.Y+4+2*l.LineHeight, o.DialogTell, render.Gray, l.DialogMaxChars)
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
	if o.Speeds {
		speedW := (l.Actions.W - 20) / 4
		for i, key := range [4]string{kActionX1, kActionX2, kActionX4, kActionSkip} {
			state := 0
			if i > 0 {
				state = 1
			}
			c.button(Rect{l.Actions.X + 4 + i*(speedW+4), l.Actions.Y + smallH + 6, speedW, smallH},
				c.text(key), state)
		}
		c.fitted(l.Actions.X+4, l.Actions.Y+l.Actions.H-12, c.text(kActionPlay), render.Gray, l.DialogMaxChars)
	} else {
		state := 0
		if o.MainDisabled {
			state = 1
		}
		c.button(Rect{l.Actions.X + 4, l.Actions.Y + smallH + 8, l.Actions.W - 8, smallH + 2}, o.Main, state)
	}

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
	c.panel(r, render.Cream)
	c.line(r.X+4, r.Y+3, kResumeTitle, render.Outline)
	c.line(r.X+4, r.Y+3+c.Layout.LineHeight, "mock.resumeBreed", render.DarkBrown)
	c.line(r.X+4, r.Y+3+2*c.Layout.LineHeight, "mock.resumeTrait", render.Coffee)
	c.line(r.X+4, r.Y+3+3*c.Layout.LineHeight, kResumeSkills, render.Gray)
	c.starRow(r.X+4, r.Y+3+4*c.Layout.LineHeight, c.Mock.ResumeStars)
	c.line(r.X+4, r.Y+r.H-16, kResumeWage, render.Gold)
}

// drawPopupBase 画压暗的主画面 + 居中弹窗，返回弹窗矩形。
func drawPopupBase(c *Context, titleKey string) Rect {
	drawBase(c, BaseOpts{
		Phase: "ui.phase.morning", Main: c.text(kActionOpen),
		DialogLine: c.text(kDialogIdle),
	})
	c.F.Dim(0, 0, render.W, render.H)
	r := c.Layout.Popup
	c.F.FillRect(r.X, r.Y, r.W, r.H, render.PanelDark)
	c.F.StrokeRect(r.X, r.Y, r.W, r.H, render.Milk)
	c.F.HLine(r.X+1, r.Y+16, r.W-2, render.Milk)
	c.line(r.X+6, r.Y+3, titleKey, render.Milk)
	return r
}

func popupFooter(c *Context, r Rect, leftKey, rightKey string) {
	y := r.Y + r.H - 20
	c.F.HLine(r.X+1, y-2, r.W-2, render.Outline)
	c.button(Rect{r.X + 6, y, 72, 16}, c.text(leftKey), 0)
	c.button(Rect{r.X + r.W - 78, y, 72, 16}, c.text(rightKey), 0)
}
