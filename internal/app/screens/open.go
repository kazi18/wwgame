package screens

// 营业画面（5.3、v2.3 主玩法）：逐单订单卡 + 指定员工 / 一键自动 / 下一单 / 打烊。
// 这里只画静态回归帧；正式流程由 DrawFlow 用真实 Today.Timeline 绘制。
func drawOpen(c *Context) {
	drawBase(c, BaseOpts{
		Phase:        "ui.phase.open",
		ShowVisitor:  true,
		VisitorBreed: c.text("mock.visitorBreed"),
		DialogName:   c.text("ui.order.title"),
		DialogLine:   c.text("mock.orderGuest"),
		DialogTell:   c.text("mock.orderDrink"),
		Options: []Btn{
			{Label: c.text("ui.order.pick")},
			{Label: c.text("ui.order.auto")},
			{Label: c.text("ui.order.next")},
		},
		Main: c.text("ui.order.finish"),
	})
}
