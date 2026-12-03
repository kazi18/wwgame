package screens

// 打烊画面（5.3）：柜台变暗、晚间访客、进入下一天。
func drawEvening(c *Context) {
	drawBase(c, BaseOpts{
		Phase:        "ui.phase.evening",
		Evening:      true,
		ShowVisitor:  true,
		VisitorBreed: c.text("mock.visitorBreed"),
		DialogName:   c.text(kDialogName),
		DialogLine:   c.Mock.Texts["mock.dialogLine"],
		Options: []Btn{
			{Label: c.text("opt.jb_harbor")},
			{Label: c.text("opt.jb_report")},
			{Label: c.text("opt.jb_surrender")},
		},
		Main: c.text(kActionNext),
	})
}
