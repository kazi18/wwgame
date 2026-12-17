package screens

import "wwgame/internal/render"

// 结算页（5.3）：结局标题、8 周总净利、最佳员工、发生过的事件链、是否揭穿阴险狗。
func drawEnding(c *Context) {
	c.F.Clear(render.Outline)
	c.F.FillRect(0, 0, render.W, 18, render.PanelDark)
	c.F.HLine(0, 18, render.W, render.Gold)
	c.line(4, 3, "game.title", render.Milk)

	r := c.Layout.Popup
	c.panel(r, render.PanelDark)
	title := c.text("ui.ending.title")
	c.F.Text(c.Font, r.X+(r.W-c.Font.Measure(title, 2))/2, r.Y+6, title, render.Milk, 2)

	y := r.Y + 40
	rows := [3]string{"ui.ending.profit", "ui.ending.best", "ui.ending.sly"}
	for i, key := range rows {
		col := render.Cream
		if i == 0 {
			col = render.Gold
		}
		c.fitted(r.X+6, y, c.text(key), col, c.Layout.DialogMaxChars)
		y += c.Layout.LineHeight + 2
	}
	y += 4
	c.line(r.X+6, y, "ui.ending.chain", render.Latte)
	y += c.Layout.LineHeight
	for _, chain := range c.Mock.Chains {
		c.icon(r.X+6, y+1, iconOpportunity, render.Gold)
		c.fitted(r.X+18, y, chain, render.Cream, c.Layout.DialogMaxChars)
		y += c.Layout.LineHeight
	}
	c.button(Rect{r.X + r.W/2 - 50, r.Y + r.H - 24, 100, 18},
		c.text("ui.ending.again"), 2)
}
