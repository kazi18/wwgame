package screens

// S7 动态绘制（spec 5.3、5.4）：与 8 张静态调试图共用同一套控件与 5.2 坐标。
// 所有文字/数值来自 View（app 层由 core.Derive / CanDo / GameState 构造），本文件不做规则计算。

import "wwgame/internal/render"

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
	// S8 颗粒 / 暗角：帧缓冲最后叠加固定查表（5.5、A181）；
	// 静态回归图与测试的 Context.Grain=false，8 张 PNG 不受影响。
	if c.Grain && c.Effects != nil {
		c.F.ApplyEffects(c.Effects)
	}
	if c.ShowRegions {
		DrawRegions(c)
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
	c.icon(gear.X+3, l.TopBar.Y+4, render.Gold)

	// 柜台场景（5.3）：有正式素材就替换占位图，缺素材自动回退
	c.F.PlaceholderBackground(l.Counter.X, l.Counter.Y, l.Counter.W, l.Counter.H)
	c.F.DrawSprite(c.Atlas, "bg_cafe", 0, l.Counter.X, l.Counter.Y)
	py := l.Counter.Y + l.Counter.H - l.PortraitH - 28
	// #4 逐单小客人（S7b 营业画面）
	if v.CustomerShow {
		cy := l.Counter.Y + l.Counter.H - 64
		if !c.F.DrawSprite(c.Atlas, "customer_1", v.CustomerFrame, v.CustomerX, cy) {
			c.F.PlaceholderCustomer(v.CustomerX, cy, render.Mint)
		}
		if v.CustomerLost {
			c.F.Text(c.Font, v.CustomerX+4, cy-10, c.Lines["ui.open.lost"], render.Tomato, 1)
		}
	}
	// #1 / #2：访客立绘按动画帧号绘制
	if v.ShowVisitor && v.VisitorSprite != "" {
		if !c.F.DrawSprite(c.Atlas, v.VisitorSprite, v.VisitorFrame, v.VisitorX, py) {
			if v.VisitorBreed == "npc" {
				c.F.PlaceholderNPC(v.VisitorX, py, l.PortraitW, l.PortraitH, render.Latte)
			} else {
				c.F.PlaceholderDog(v.VisitorX, py, l.PortraitW, l.PortraitH, c.bodyColor(v.VisitorBreed))
			}
		}
	}
	c.F.PlaceholderCounter(l.Counter.X, l.Counter.Y+l.Counter.H-40, l.Counter.W, 40)
	c.F.DrawSprite(c.Atlas, "fg_counter", 0, l.Counter.X, l.Counter.Y+l.Counter.H-40)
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
		c.F.PlaceholderIcon(l.StaffList.X+4, y+2, l.StaffIcon, c.bodyColor(s.Breed))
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
		c.icon(l.TodayList.X+4, y+1, tagColor(item.Tag))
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
		c.fitted(dx, l.Dialog.Y+4+2*l.LineHeight, v.OrderDrink, render.Latte, max)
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
	c.panel(p, render.Cream)
	c.line(p.X+4, p.Y+3, kResumeTitle, render.Outline)
	c.fitted(p.X+4, p.Y+3+c.Layout.LineHeight, r.Breed, render.DarkBrown, c.Layout.DialogMaxChars)
	c.fitted(p.X+4, p.Y+3+2*c.Layout.LineHeight, r.Trait, render.Coffee, c.Layout.DialogMaxChars)
	// v2.5（A242）：用「拿铁 2星」这类可读行代替 6 格数字格（最多 3 行）。
	y := p.Y + 3 + 3*c.Layout.LineHeight
	if len(r.Skills) > 0 {
		// 按小卡高度动态容纳技能行（A246：加高到 130 后最多 4 行）。
		room := (p.Y + p.H - 16 - y) / c.Layout.LineHeight
		for i, s := range r.Skills {
			if i >= room {
				break
			}
			c.fitted(p.X+4, y, s, render.Outline, c.Layout.DialogMaxChars)
			y += c.Layout.LineHeight
		}
	} else {
		c.line(p.X+4, y, kResumeSkills, render.Gray)
		c.starRow(p.X+4, y+c.Layout.LineHeight, r.Stars)
	}
	c.fitted(p.X+4, p.Y+p.H-16, r.Wage, render.Gold, c.Layout.DialogMaxChars)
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
	c.F.FillRect(r.X, r.Y, r.W, r.H, render.PanelDark)
	c.F.StrokeRect(r.X, r.Y, r.W, r.H, render.Milk)
	c.F.HLine(r.X+1, r.Y+16, r.W-2, render.Milk)
	c.fitted(r.X+6, r.Y+3, p.Title, render.Milk, c.Layout.DialogMaxChars)
	y := r.Y + 20
	if p.Table != nil {
		// v2.5（A240）：列对齐表格（选狗弹窗：饮品列头 + 星级 / 剩余杯数）。
		c.drawPopupTable(r, p.Table)
	} else {
		for i, row := range p.Rows {
			if i >= 9 {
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
				c.fittedWidth(r.X+6, y, row.Text, row.Color, r.W-12)
			}
			y += c.Layout.LineHeight * scale
		}
	}
	if p.Hint != "" {
		c.fitted(r.X+6, r.Y+r.H-36, p.Hint, render.Gray, c.Layout.DialogMaxChars)
	}
	drawHits(c, v.PopupHits)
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
