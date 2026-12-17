package screens

import "wwgame/internal/render"

// 汪汪晨报（5.3）：报头、头条、1–2 条带标签图标的小新闻、署名。
func drawNewspaper(c *Context) {
	r := drawPopupBase(c, "ui.news.masthead", PaperNews)
	x := r.X + 6
	y := r.Y + 22
	c.F.HLine(x, y-2, r.W-12, render.Gold)
	c.line(x, y+2, "ui.news.head", render.Gray)
	c.fitted(x, y+18, c.text("ui.news.item"), render.Milk, c.Layout.DialogMaxChars)
	y += 40

	for i, item := range c.Mock.News {
		if i >= 2 {
			break
		}
		c.newsIcon(x, y+1, item.Tag)
		c.fitted(x+14, y, item.Text, render.Cream, c.Layout.DialogMaxChars)
		y += c.Layout.LineHeight + 4
	}
	c.popupParrot(r, y, 0)
	c.F.HLine(x, r.Y+r.H-40, r.W-12, render.Outline)
	c.line(x, r.Y+r.H-36, "ui.news.byline", render.Latte)
	popupFooter(c, r, kPopupClose, kPopupOK)
}
