package screens

import "wwgame/internal/render"

// 昨日账本（5.3 第 1 页）：客流 / 流失 / 收支 / 昨日净利 24px / 每只狗 / 请假 / notes。
// 第 2 页（周报 / 个人看板 / 排行榜）由 footer 的翻页按钮表示，S7 接流程时展开。
func drawLedger(c *Context) {
	r := drawPopupBase(c, "ui.ledger.title", PaperLedger)
	x := r.X + 6
	y := r.Y + 20
	lh := c.Layout.LineHeight
	rows := [6]string{
		"ui.ledger.customers", "ui.ledger.lost", "ui.ledger.revenue",
		"ui.ledger.cost", "ui.ledger.event", "ui.ledger.wages",
	}
	for i, key := range rows {
		col := render.Cream
		if key == "ui.ledger.event" {
			col = render.Tomato
		}
		c.fitted(x, y+i*lh, c.text(key), col, c.Layout.DialogMaxChars)
	}
	y += len(rows) * lh

	// 昨日净利：24px（5.3）
	c.F.HLine(x, y, r.W-12, render.Outline)
	c.F.Text(c.Font, x, y+2, c.text("ui.ledger.net"), render.Gold, 2)
	y += 26
	c.fitted(x, y, c.text("ui.ledger.gold"), render.Cream, c.Layout.DialogMaxChars/2)
	c.fitted(x+r.W/2, y, c.text("ui.ledger.leaves"), render.Gray, c.Layout.DialogMaxChars/2)
	y += lh
	for i, d := range c.Mock.LedgerDogs {
		if i >= 1 {
			break
		}
		c.fitted(x, y, d.Text, render.Latte, c.Layout.DialogMaxChars)
	}
	for _, note := range c.Mock.Notes {
		c.fitted(x+r.W/2, y, note, render.Gray, c.Layout.DialogMaxChars/2)
		break
	}
	popupFooter(c, r, kPopupPage, kPopupOK)
}
