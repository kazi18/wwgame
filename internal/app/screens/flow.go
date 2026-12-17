package screens

// S7 动态绘制（spec 5.3、5.4）：与 8 张静态调试图共用同一套控件与 5.2 坐标。
// 所有文字/数值来自 View（app 层由 core.Derive / CanDo / GameState 构造），本文件不做规则计算。

import (
	"strings"

	"wwgame/internal/render"
)

// DrawFlow 画正式流程的一帧；Popup 打开时下层仍在，但输入由 app 层只放行弹窗按钮。
func DrawFlow(c *Context) {
	v := c.View
	if v == nil {
		return
	}
	switch v.Screen {
	case "title":
		drawFlowTitle(c, v)
	case "ended":
		drawFlowEnding(c, v)
	default:
		drawFlowBase(c, v)
	}
	if v.Popup != nil {
		drawFlowPopup(c, v)
	}
	if v.Tooltip != "" {
		c.drawTooltip(v.Tooltip, v.TooltipX, v.TooltipY)
	}
	// S8 颗粒 / 暗角：帧缓冲最后叠加固定查表（5.5、A181）；
	// 静态回归图与测试的 Context.Grain=false，8 张 PNG 不受影响。
	if c.Grain && c.Effects != nil {
		c.F.ApplyEffects(c.Effects)
	}
	if c.ShowRegions {
		DrawRegions(c)
	}
}

// drawTooltip 在指针右下角画一条悬停提示（纯色、16 色、不分配）。
func (c *Context) drawTooltip(s string, px, py int) {
	w := c.Font.Measure(s, 1) + 8
	h := c.Font.CellH + 4
	x, y := px+6, py+14
	if x+w > render.W {
		x = render.W - w
	}
	if y+h > render.H {
		y = py - h - 4
	}
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	c.F.FillRect(x, y, w, h, render.PanelDark)
	c.F.StrokeRect(x, y, w, h, render.Gold)
	c.fittedWidth(x+4, y+2, s, render.Milk, w-8)
}

// drawTV 画店内大电视（缺素材回退程序化电视框），底部一行显示今日新闻。
func (c *Context) drawTV(headline string) {
	r := c.Layout.TV
	if r.W <= 0 || r.H <= 0 {
		return
	}
	if !c.F.DrawSprite(c.Atlas, "tv_news", 0, r.X, r.Y) {
		c.F.FillRect(r.X, r.Y, r.W, r.H, render.PanelDark)
		c.F.StrokeRect(r.X, r.Y, r.W, r.H, render.Outline)
		c.F.FillRect(r.X+3, r.Y+3, r.W-6, r.H-6, render.NewsBlue)
		c.F.FillRect(r.X+r.W/2-1, r.Y+r.H-3, 2, 3, render.DarkBrown)
	}
	if headline != "" {
		c.F.FillRect(r.X+3, r.Y+r.H-13, r.W-6, 10, render.Outline)
		c.fittedWidth(r.X+4, r.Y+r.H-12, headline, render.Milk, r.W-8)
	}
}

func drawHits(c *Context, hits []Hit) {
	for i := range hits {
		h := &hits[i]
		if !h.Draw {
			continue
		}
		state := 0
		if h.Disabled {
			state = 1
		}
		c.button(h.R, h.Label, state)
		icon := -1
		switch h.ID {
		case "cards":
			icon = iconCards
		case "book":
			icon = iconBook
		case "popup.discard":
			icon = iconTrash
		case "popup.page", "popup.next", "nextorder", "next":
			icon = iconArrow
		default:
			if h.Disabled {
				icon = iconLock
			}
		}
		c.buttonIcon(h.R, h.Label, icon)
	}
}

// typewriter 按 TypeChars 截断（点击立即全文时 <0）；不分配内存。
func (c *Context) typewriter(x, y int, s string, chars int, col render.Color, max int) {
	if chars < 0 {
		c.fitted(x, y, s, col, max)
		return
	}
	end, n := len(s), 0
	for i := range s {
		if n >= chars {
			end = i
			break
		}
		n++
	}
	c.fitted(x, y, s[:end], col, max)
}

func drawFlowBase(c *Context, v *View) {
	l := c.Layout
	c.F.Clear(render.Outline)

	// 顶栏（5.3）：周 / 阶段 / 金币 / 齿轮；#6 金币滚动时显示中间值
	c.panel(l.TopBar, render.PanelDark)
	c.fitted(l.TopBar.X+4, l.TopBar.Y+3, v.TopWeek, render.Milk, l.DialogMaxChars)
	c.fitted(l.TopBar.X+l.TopBar.W/2, l.TopBar.Y+3, v.TopPhase, render.Latte, l.DialogMaxChars)
	gold := v.TopGold
	if v.GoldText != "" {
		gold = v.GoldText
	}
	goldW := c.Font.Measure(gold, 1)
	c.fitted(l.TopBar.X+l.TopBar.W-8-goldW-l.MinHit-4, l.TopBar.Y+3,
		gold, render.Gold, l.DialogMaxChars)
	gear := GearRect(l)
	c.F.DrawSprite(c.Atlas, "ui_icons", iconCoin, gear.X-10, l.TopBar.Y+4)
	c.icon(gear.X+3, l.TopBar.Y+4, iconGear, render.Gold)

	c.cafeBackground()
	c.drawTV(v.TVHeadline)
	py := l.Counter.Y + l.Counter.H - l.PortraitH - 28
	if v.CustomerShow {
		c.customer(v.CustomerSprite, v.CustomerFallback, v.CustomerFrame, v.CustomerX, v.CustomerTurn)
	}
	if v.ShowVisitor {
		c.visitor(v.VisitorSprite, v.VisitorBreed, v.VisitorMark, v.VisitorFrame, v.VisitorX, py)
	}
	c.cafeForeground(v.AmbientFrame, v.Screen == "open")
	// #5 出品飘字
	if v.FloatShow && v.FloatText != "" {
		c.F.Text(c.Font, v.VisitorX+l.PortraitW, py+v.FloatY, v.FloatText, v.FloatColor, 1)
	}
	// #8 打烊分步叠加（step 0 无、step = closeSteps 时 50% 棋盘）
	if v.Evening {
		steps := l.Anim.CloseSteps
		if steps <= 0 {
			steps = 4
		}
		c.F.DimStep(l.Counter.X, l.Counter.Y, l.Counter.W, l.Counter.H, v.CloseStep, steps)
	}

	// 员工列表
	c.panel(l.StaffList, render.Cream)
	c.fitted(l.StaffList.X+4, l.StaffList.Y+2, v.StaffTitle, render.Outline, l.DialogMaxChars)
	rowY := l.StaffList.Y + l.LineHeight + 4
	for i, s := range v.Staff {
		y := rowY + i*l.StaffRowH
		if y+l.StaffRowH > l.StaffList.Y+l.StaffList.H || i >= l.StaffRowsMax {
			break
		}
		c.avatar(l.StaffList.X+4, y+2, s.Breed)
		c.fitted(l.StaffList.X+22, y+2, s.Name, render.Outline, l.DialogMaxChars/4)
		c.fitted(l.StaffList.X+50, y+2, s.Status, s.StatusColor, l.DialogMaxChars/4)
		barCol := render.Mint
		if s.Mood < 30 {
			barCol = render.Tomato
		}
		c.F.FillRect(l.StaffList.X+22, y+l.StaffRowH-4, l.MoodBarW, l.MoodBarH, render.Gray)
		c.F.FillRect(l.StaffList.X+22, y+l.StaffRowH-4,
			l.MoodBarW*s.Mood/100, l.MoodBarH, barCol)
		// v2.5（A237）：员工列表右侧由 6 格技能星级改为 5 格疲劳值。
		c.fatigueRow(l.StaffList.X+80, y+3, s.Fatigue)
	}

	// 今日事项
	c.panel(l.TodayList, render.Cream)
	c.fitted(l.TodayList.X+4, l.TodayList.Y+2, v.TodayTitle, render.Outline, l.DialogMaxChars)
	ny := l.TodayList.Y + l.LineHeight + 3
	for i, item := range v.News {
		y := ny + i*l.LineHeight
		if y+l.LineHeight > l.TodayList.Y+l.TodayList.H-12 {
			break
		}
		c.newsIcon(l.TodayList.X+4, y+1, item.Tag)
		c.fitted(l.TodayList.X+16, y, item.Text, render.Outline, l.DialogMaxChars)
	}
	c.fitted(l.TodayList.X+4, l.TodayList.Y+l.TodayList.H-13,
		v.VisitorsText, render.DarkMint, l.DialogMaxChars)

	// 对话框：早晨 / 打烊是访客对话，营业阶段换成逐单订单卡（v2.3、3.6.1）
	c.panel(l.Dialog, render.PanelDark)
	dx := l.Dialog.X + 6
	max := l.DialogMaxChars
	if v.Screen == "open" {
		c.fitted(dx, l.Dialog.Y+3, v.OrderTitle, render.Milk, max)
		c.fitted(dx, l.Dialog.Y+4+l.LineHeight, v.OrderGuest, render.Cream, max)
		y := l.Dialog.Y + 4 + 2*l.LineHeight
		end := c.fitted(dx, y, v.OrderDrink, render.Latte, max)
		c.drinkIcon(end+4, y+2, l.Dialog.X+l.Dialog.W-4, v.OrderDrinkSprite)
		last, col := v.OrderFeedback, render.Gray
		if v.OrderPickDisabled {
			last, col = v.OrderPickReason, render.Tomato
		} else if v.OrderAssigned {
			col = render.Gold
		}
		if last != "" {
			c.fitted(dx, l.Dialog.Y+4+3*l.LineHeight, last, col, max)
		}
	} else {
		c.fitted(dx, l.Dialog.Y+3, v.DialogName, render.Milk, max)
		c.typewriter(dx, l.Dialog.Y+4+l.LineHeight, v.DialogText, v.TypeChars,
			render.Cream, max)
		if v.DialogTell != "" {
			c.fitted(dx, l.Dialog.Y+4+2*l.LineHeight, v.DialogTell, render.Gray, max)
		}
		if v.DialogReason != "" {
			c.fitted(dx, l.Dialog.Y+l.Dialog.H-l.MinHit-4-l.LineHeight,
				v.DialogReason, render.Tomato, max)
		}
	}

	// 行动区（按钮全部由 Hits 绘制）。S10-B 起营业按钮是 2×2，
	// 占满 actions 底部，因此当单金额改画在订单卡第 5 行、其余阶段仍在 actions 底部。
	c.panel(l.Actions, render.PanelDark)
	if v.Screen == "open" {
		if !v.OrderLost && !v.OrderDone && v.OrderPrice != "" {
			c.fitted(dx, l.Dialog.Y+4+4*l.LineHeight, v.OrderPrice, render.Gold, max)
		}
	} else if v.MainReason != "" {
		c.fitted(l.Actions.X+4, l.Actions.Y+l.Actions.H-12, v.MainReason, render.Tomato, max)
	}

	// 简历小卡
	if v.ShowResume && v.Resume != nil {
		drawFlowResume(c, v.Resume)
	}
	drawHits(c, v.Hits)
}

func drawFlowResume(c *Context, r *ViewResume) {
	p := c.Layout.ResumeCard
	lh := c.Layout.LineHeight
	c.panel(p, render.Cream)
	c.line(p.X+4, p.Y+3, kResumeTitle, render.Outline)
	// A258：证件照取立绘第 0 帧的头部裁切，品种 / 性格排在照片右侧并按像素宽截断。
	photo, tx, tw := resumePhotoLayout(c.Layout, p)
	c.idPhoto(photo.X, photo.Y, c.Layout.ResumePhoto, r.PhotoSprite, photoBreed(r.PhotoSprite))
	c.fittedWidth(tx, p.Y+18, r.Breed, render.DarkBrown, tw)
	c.fittedWidth(tx, p.Y+18+lh, r.Trait, render.Coffee, tw)
	// 证件照下方继续显示可读的技能行（最多 4 行，随卡片高度自适应）。
	y := p.Y + 56
	if len(r.Skills) > 0 {
		room := (p.Y + p.H - 16 - y) / lh
		for i, s := range r.Skills {
			if i >= room {
				break
			}
			c.fitted(p.X+4, y, s, render.Outline, c.Layout.DialogMaxChars)
			y += lh
		}
	} else {
		c.line(p.X+4, y, kResumeSkills, render.Gray)
		c.starRow(p.X+4, y+lh, r.Stars)
	}
	c.fitted(p.X+4, p.Y+p.H-16, r.Wage, render.Gold, c.Layout.DialogMaxChars)
}

// photoBreed 从立绘图集名 dog_<breed> 取品种 id（缺素材占位证件照的用色）。
func photoBreed(sprite string) string {
	return strings.TrimPrefix(sprite, "dog_")
}

func drawFlowTitle(c *Context, v *View) {
	c.F.Clear(render.Outline)
	c.F.FillRect(0, 0, render.W, 18, render.PanelDark)
	c.F.HLine(0, 18, render.W, render.Gold)
	c.line(4, 3, "game.title", render.Milk)
	r := c.Layout.Popup
	c.panel(r, render.PanelDark)
	title := c.text("game.title")
	c.F.Text(c.Font, r.X+(r.W-c.Font.Measure(title, 2))/2, r.Y+6, title, render.Milk, 2)
	c.fitted(r.X+6, r.Y+34, v.SeedText, render.Gold, c.Layout.DialogMaxChars)
	c.line(r.X+6, r.Y+48, "ui.title.hint", render.Gray)
	drawHits(c, v.Hits)
}

func drawFlowEnding(c *Context, v *View) {
	c.F.Clear(render.Outline)
	c.F.FillRect(0, 0, render.W, 18, render.PanelDark)
	c.F.HLine(0, 18, render.W, render.Gold)
	c.line(4, 3, "game.title", render.Milk)
	r := c.Layout.Popup
	c.panel(r, render.PanelDark)
	c.F.Text(c.Font, r.X+(r.W-c.Font.Measure(v.EndingTitle, 2))/2,
		r.Y+6, v.EndingTitle, render.Milk, 2)
	y := r.Y + 40
	for i, row := range v.EndingRows {
		col := render.Cream
		if i == 0 {
			col = render.Gold
		}
		c.fitted(r.X+6, y, row, col, c.Layout.DialogMaxChars)
		y += c.Layout.LineHeight
	}
	drawHits(c, v.Hits)
}

func drawFlowPopup(c *Context, v *View) {
	p := v.Popup
	c.F.Dim(0, 0, render.W, render.H)
	r := c.Layout.Popup
	// #7 弹窗落下：只偏移面板与文字，命中区保持最终位置（A187）
	r.Y += v.PopupOffset
	c.popupSurface(r, p.Paper)
	c.fitted(r.X+6, r.Y+3, p.Title, render.Milk, c.Layout.DialogMaxChars)
	y := r.Y + 20
	if p.Calendar != nil {
		if p.Calendar.Week != "" {
			ww := c.Font.Measure(p.Calendar.Week, 1)
			c.fittedWidth(r.X+r.W-6-ww, r.Y+3, p.Calendar.Week, render.Latte, r.W-12)
		}
		c.drawPopupCalendar(r, p.Calendar)
		y = r.Y + 50
	}
	maxRows := 9
	if p.Calendar != nil {
		maxRows = 6
	}
	if p.Perfect != nil {
		c.drawPopupPerfect(r, p.Perfect)
	} else if p.Table != nil {
		// v2.5（A240）：列对齐表格（选狗弹窗：饮品列头 + 星级 / 剩余杯数）。
		c.drawPopupTable(r, p.Table)
	} else {
		for i, row := range p.Rows {
			if i >= maxRows {
				break
			}
			scale := row.Scale
			if scale < 1 {
				scale = 1
			}
			if scale > 1 {
				c.F.Text(c.Font, r.X+6, y, row.Text, row.Color, scale)
			} else {
				// v2.4 / S8-b：弹窗行长文本按像素宽截断，不再溢出弹窗（①）。
				end := c.fittedWidth(r.X+6, y, row.Text, row.Color, PopupTextWidth(c.Layout, r, p, y))
				if row.Tag != "" && end+12 <= r.X+r.W-6 {
					c.newsIcon(end+4, y+2, row.Tag)
				}
			}
			y += c.Layout.LineHeight * scale
		}
	}
	if p.Paper == PaperNews {
		c.popupParrot(r, y, v.AmbientFrame)
	}
	if p.Hint != "" {
		c.fitted(r.X+6, r.Y+r.H-36, p.Hint, render.Gray, c.Layout.DialogMaxChars)
	}
	// A250：名片卡只占文字行与按钮之间的空白带，不挤压任何行。
	if p.Card != nil {
		if card, face, text, ok := PopupCardRects(c.Layout, r, len(p.Rows)); ok {
			c.drawPopupCard(card, face, text, p.Card)
		}
	}
	// A258：照片只画在右侧空白，文字行已在 PopupTextWidth 里让出它的宽度。
	if p.Photo != nil {
		ph := PopupPhotoRect(r, p.Photo)
		if p.Photo.Crop {
			c.idPhoto(ph.X, ph.Y, Rect{p.Photo.SX, p.Photo.SY, p.Photo.W, p.Photo.H},
				p.Photo.Sprite, p.Photo.Breed)
		} else {
			c.photo(ph.X, ph.Y, p.Photo.W, p.Photo.H, p.Photo.Sprite, p.Photo.Breed)
		}
	}
	drawHits(c, v.PopupHits)
}

// drawPopupCalendar 画一周 7 天格子：选中日金色、今天薄荷描边、有事的日子右上角红点。
func (c *Context) drawPopupCalendar(r Rect, cal *PopupCalendar) {
	const gap, h = 3, 26
	cellW := (r.W - 12 - gap*6) / 7
	y := r.Y + 20
	for i := 0; i < 7; i++ {
		x := r.X + 6 + i*(cellW+gap)
		fill, fg := render.Cream, render.DarkBrown
		if i == cal.Selected {
			fill, fg = render.Gold, render.Outline
		}
		c.F.FillRect(x, y, cellW, h, fill)
		c.F.StrokeRect(x, y, cellW, h, render.Outline)
		if i == cal.Today {
			c.F.StrokeRect(x+1, y+1, cellW-2, h-2, render.Mint)
		}
		if cal.Dates[i] == "" {
			continue
		}
		ww := c.Font.Measure(cal.Weekdays[i], 1)
		c.F.Text(c.Font, x+(cellW-ww)/2, y+2, cal.Weekdays[i], fg, 1)
		dw := c.Font.Measure(cal.Dates[i], 1)
		c.F.Text(c.Font, x+(cellW-dw)/2, y+14, cal.Dates[i], fg, 1)
		if cal.Marks[i] {
			c.F.FillRect(x+cellW-7, y+2, 4, 4, render.Tomato)
			c.F.StrokeRect(x+cellW-7, y+2, 4, 4, render.Outline)
		}
	}
}

// drawPopupPerfect 画完美饮品的小动画：左侧咖啡师立绘 + 饮品图标与星光，右侧分数与小费。
func (c *Context) drawPopupPerfect(r Rect, p *PopupPerfect) {
	lh := c.Layout.LineHeight
	phase := p.Phase % 4
	dogX, dogY := r.X+8, r.Y+18
	frame := 2 + phase%2
	if !c.F.DrawSprite(c.Atlas, p.Sprite, frame, dogX, dogY) {
		c.F.PlaceholderDog(dogX, dogY, 96, 120, c.bodyColor(p.Breed))
	}
	if p.DrinkSprite != "" {
		c.F.DrawSprite(c.Atlas, p.DrinkSprite, 0, dogX+82, dogY+8+(phase%2)*2)
	}
	// 四角星光按帧闪烁（2×2 色块 + 十字高光），全部在 16 色内。
	type spark struct{ x, y int }
	sparks := [4]spark{{-5, 8}, {88, 22}, {-3, 78}, {90, 88}}
	for k, s := range sparks {
		if (phase+k)%2 != 0 {
			continue
		}
		col := render.Gold
		if k%2 == 1 {
			col = render.Milk
		}
		sx, sy := dogX+s.x, dogY+s.y
		c.F.FillRect(sx, sy, 2, 6, col)
		c.F.FillRect(sx-2, sy+2, 6, 2, col)
	}
	x := r.X + 108
	w := r.W - 114
	y := r.Y + 34
	lines := [5]struct {
		s   string
		col render.Color
	}{
		{p.Name, render.Milk},
		{p.Caption, render.Gold},
		{p.Score, render.Cream},
		{p.Tip, render.Gold},
		{p.Price, render.Cream},
	}
	for _, ln := range lines {
		if ln.s == "" {
			continue
		}
		c.fittedWidth(x, y, ln.s, ln.col, w)
		y += lh
	}
}

// drawPopupCard 画一张 ui_panel 风格的奶油色名片：左侧头像、右侧名字与身份；
// 头像是立绘第 0 帧顶部的 1:1 裁切，缺素材回退 PlaceholderNPC，全程不分配。
func (c *Context) drawPopupCard(card, face, text Rect, pc *PopupCard) {
	c.panel(card, render.PanelDark)
	c.F.FillRect(card.X+popupCardEdge, card.Y+popupCardEdge,
		card.W-2*popupCardEdge, card.H-2*popupCardEdge, render.Cream)
	if !c.F.DrawSpritePart(c.Atlas, pc.Sprite, 0, 0, 0, face.W, face.H, face.X, face.Y) {
		c.F.PlaceholderNPC(face.X, face.Y, face.W, face.H, render.Latte)
	}
	scale := 2
	if c.Font.Measure(pc.Name, scale) > text.W {
		scale = 1
	}
	nameH := scale * c.Font.CellH
	gap := c.Font.CellH / 2
	y := text.Y + (text.H-nameH-gap-c.Font.CellH)/2
	if y < text.Y {
		y = text.Y
	}
	if scale > 1 {
		c.F.Text(c.Font, text.X, y, pc.Name, render.Outline, scale)
	} else {
		c.fittedWidth(text.X, y, pc.Name, render.Outline, text.W)
	}
	c.fittedWidth(text.X, y+nameH+gap, pc.Role, render.Coffee, text.W)
}

// drawPopupTable 绘制弹窗表格：首行是列头（灰），其后最多 7 行数据（置灰行用 Gray）。
// 单元格在列宽内居中；表格内容由 app 预先定宽，不做截断、不分配内存（B-8）。
func (c *Context) drawPopupTable(r Rect, t *PopupTable) {
	x0 := r.X + 6
	y := r.Y + 20
	if len(t.Head) > 0 {
		x := x0
		for j := 0; j < len(t.Head) && j < len(t.Widths); j++ {
			c.drawCell(x, y, t.Widths[j], t.Head[j], render.Gray)
			x += t.Widths[j]
		}
		y += c.Layout.LineHeight
	}
	for i := 0; i < len(t.Rows) && i < 7; i++ {
		col := render.Cream
		if i < len(t.Disabled) && t.Disabled[i] {
			col = render.Gray
		}
		x := x0
		for j := 0; j < len(t.Rows[i]) && j < len(t.Widths); j++ {
			c.drawCell(x, y, t.Widths[j], t.Rows[i][j], col)
			x += t.Widths[j]
		}
		y += c.Layout.LineHeight
	}
}

// drawCell 在列宽内居中绘制一个单元格。
func (c *Context) drawCell(x, y, width int, text string, col render.Color) {
	if text == "" {
		return
	}
	off := (width - c.Font.Measure(text, 1)) / 2
	if off < 0 {
		off = 0
	}
	c.F.Text(c.Font, x+off, y, text, col, 1)
}
