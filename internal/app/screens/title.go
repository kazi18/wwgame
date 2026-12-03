package screens

import "wwgame/internal/render"

// 开局页（5.3）：标题 24px、种子数字键盘、开始 / 继续游戏。静态，不响应点击。
func drawTitle(c *Context) {
	c.F.Clear(render.Outline)
	c.F.FillRect(0, 0, render.W, 18, render.PanelDark)
	c.F.HLine(0, 18, render.W, render.Gold)
	c.line(4, 3, "game.title", render.Milk)

	r := c.Layout.Popup
	c.panel(r, render.PanelDark)
	title := c.text("game.title")
	tw := c.Font.Measure(title, 2)
	c.F.Text(c.Font, r.X+(r.W-tw)/2, r.Y+6, title, render.Milk, 2)
	c.line(r.X+6, r.Y+34, "ui.title.seed", render.Gold)
	c.fitted(r.X+6, r.Y+48, c.text("ui.title.hint"), render.Gray, c.Layout.DialogMaxChars)

	keys := [12]string{
		"mock.digit1", "mock.digit2", "mock.digit3",
		"mock.digit4", "mock.digit5", "mock.digit6",
		"mock.digit7", "mock.digit8", "mock.digit9",
		"ui.title.clear", "mock.digit0", "ui.title.random",
	}
	pad, bw, bh := 6, 56, c.Layout.MinHit
	for i, key := range keys {
		col := i % 3
		row := i / 3
		x := r.X + 12 + col*(bw+pad)
		y := r.Y + 64 + row*(bh+pad)
		c.button(Rect{x, y, bw, bh}, c.text(key), 0)
	}

	by := r.Y + r.H - 24
	c.button(Rect{r.X + 6, by, 100, 18}, c.text("ui.title.start"), 2)
	c.button(Rect{r.X + r.W - 106, by, 100, 18}, c.text("ui.title.continue"), 1)
}
