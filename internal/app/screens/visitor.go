package screens

// 访客画面（5.3）：面试者立绘 + 简历小卡 + 小动作灰字 + 3 个固定按钮 + CanDo 原因。
func drawVisitor(c *Context) {
	drawBase(c, BaseOpts{
		Phase:        "ui.phase.morning",
		ShowVisitor:  true,
		ShowResume:   true,
		VisitorBreed: c.text("mock.visitorBreed"),
		DialogName:   c.text(kDialogName),
		DialogLine:   c.Mock.Texts["mock.dialogLine"],
		DialogTell:   c.text(kDialogTell),
		DialogReason: c.text(kDialogReason),
		Options: []Btn{
			{Label: c.text("opt.hire"), Disabled: true},
			{Label: c.text("opt.keep_card")},
			{Label: c.text("opt.reject")},
		},
		Main: c.text(kActionOpen),
	})
}
