package screens

import "wwgame/internal/render"

// 识狗手册（5.3）：阴险 / 玻璃心各 3 条，见过的显示文本，没见过的显示 ？？？。
func drawHandbook(c *Context) {
	r := drawPopupBase(c, "ui.handbook.title", "")
	x := r.X + 6
	y := r.Y + 22
	groups := [2]string{"ui.handbook.sly", "ui.handbook.fragile"}
	for g, key := range groups {
		c.line(x, y, key, render.Tomato)
		y += c.Layout.LineHeight
		for i := 0; i < 3; i++ {
			idx := g*3 + i
			if idx < len(c.Mock.Tells) {
				col := render.Gray
				if c.Mock.Tells[idx].Seen {
					col = render.Cream
				}
				c.fitted(x+6, y, c.Mock.Tells[idx].Text, col, c.Layout.DialogMaxChars)
			}
			y += c.Layout.LineHeight
		}
		y += 4
	}
	popupFooter(c, r, kPopupPage, kPopupClose)
}
