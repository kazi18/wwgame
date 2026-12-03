package screens

// 营业画面（5.3）：小客人、出品飘字、×1 ×2 ×4 跳过。动画播放留到 S7/S8，这里只画静态帧。
func drawOpen(c *Context) {
	drawBase(c, BaseOpts{
		Phase:        "ui.phase.open",
		ShowVisitor:  true,
		VisitorBreed: c.text("mock.visitorBreed"),
		OpenPlayback: true,
		Float:        true,
		Speeds:       true,
		Main:         c.text(kActionPlay),
	})
}
