package render

// 占位图（spec 5.7）：素材缺失时自动使用，保证 S6、S7 不等美术。
// 颜色只用 5.5 的 16 色；尺寸全部由调用方传入（来自 ui.json），本文件里的比例只是绘制常数。

// PlaceholderDog 画狗立绘：品种色身体 + 两只耳朵 + 2 个眼点 + 薄荷色围裙。
func (f *Frame) PlaceholderDog(x, y, w, h int, body Color) {
	earW, earH := w/5, h/5
	cx := x + w/2
	f.FillRect(cx-w/4-earW/2, y, earW, earH, body)
	f.FillRect(cx+w/4-earW/2, y, earW, earH, body)
	f.StrokeRect(cx-w/4-earW/2, y, earW, earH, Outline)
	f.StrokeRect(cx+w/4-earW/2, y, earW, earH, Outline)

	headY, headH := y+h/6, h/3
	f.FillRect(cx-w/4, headY, w/2, headH, body)
	f.StrokeRect(cx-w/4, headY, w/2, headH, Outline)
	f.FillRect(cx-w/8, headY+headH/3, 2, 2, Outline)
	f.FillRect(cx+w/8-2, headY+headH/3, 2, 2, Outline)

	bodyY := y + h/2
	f.FillRect(cx-w/3, bodyY, 2*w/3, h/2, body)
	f.FillRect(cx-w/5, bodyY+h/6, 2*w/5, h/3, Mint)
	f.StrokeRect(cx-w/3, bodyY, 2*w/3, h/2, Outline)
}

// PlaceholderNPC 画 NPC 立绘（同尺寸、颜色区分）。头顶的 1 个字由 app 层用 lines.json 绘制。
func (f *Frame) PlaceholderNPC(x, y, w, h int, body Color) {
	f.FillRect(x+w/6, y+h/8, 2*w/3, h/4, body)
	f.StrokeRect(x+w/6, y+h/8, 2*w/3, h/4, Outline)
	f.FillRect(x+w/4, y+h/3, w/2, 2*h/3, body)
	f.StrokeRect(x+w/4, y+h/3, w/2, 2*h/3, Outline)
	f.FillRect(x+w/3, y+h/2, w/3, h/8, PanelDark)
	f.FillRect(x+w/3, y+h/2, w/3, 1, Milk)
}

// PlaceholderBackground 画柜台场景背景：奶油墙 + 焦糖墙裙 + 深咖啡门框 + 咖啡色柜台。
func (f *Frame) PlaceholderBackground(x, y, w, h int) {
	f.FillRect(x, y, w, h, Cream)
	f.FillRect(x, y+h*2/3, w, h/3, Caramel)
	f.HLine(x, y+h*2/3, w, Outline)
	doorW, doorH := w/5, h*2/3
	f.FillRect(x+8, y+8, doorW, doorH, DarkBrown)
	f.StrokeRect(x+8, y+8, doorW, doorH, Outline)
	f.FillRect(x+8+doorW/3, y+8+doorH/3, 4, 4, Gold)
	f.FillRect(x+w-w/3, y+8, w/3-8, h/4, DarkBrown)
	f.StrokeRect(x+w-w/3, y+8, w/3-8, h/4, Outline)
	for i := 0; i < 3; i++ {
		f.HLine(x+w-w/3+4, y+16+i*8, w/3-16, Latte)
	}
}

// PlaceholderCounter 画柜台前景与猫爪（收银机用色块代替）。
func (f *Frame) PlaceholderCounter(x, y, w, h int) {
	f.PlaceholderCounterFront(x, y, w, h)
	f.PlaceholderPaws(x, y, w, h)
}

// PlaceholderCounterFront 独立画柜台与收银机，以便与正式猫爪素材组合。
func (f *Frame) PlaceholderCounterFront(x, y, w, h int) {
	f.FillRect(x, y, w, h, Coffee)
	f.HLine(x, y, w, Outline)
	f.HLine(x, y+4, w, Latte)
	f.FillRect(x+w-40, y-10, 28, 16, DarkBrown)
	f.StrokeRect(x+w-40, y-10, 28, 16, Outline)
	f.FillRect(x+w-34, y-6, 16, 6, Milk)
}

// PlaceholderPaws 只画猫爪；与完整的占位前景使用相同的坐标。
func (f *Frame) PlaceholderPaws(x, y, w, h int) {
	pawW := w / 12
	for i := 0; i < 2; i++ {
		px := x + w/3 + i*w/3
		f.FillRect(px, y-6, pawW, h/3, Cream)
		f.StrokeRect(px, y-6, pawW, h/3, Outline)
		f.FillRect(px+2, y-6, pawW/4, 3, Pink)
		f.FillRect(px+pawW/2, y-6, pawW/4, 3, Pink)
	}
}

// PlaceholderIcon 画 8×8 图标色块 + 1 像素描边（5.7；emoji 不进字体）。
func (f *Frame) PlaceholderIcon(x, y, size int, c Color) {
	f.FillRect(x+1, y+1, size-2, size-2, c)
	f.StrokeRect(x, y, size, size, Outline)
}

// PlaceholderPhoto 画证件照占位图：蓝底 + 品种色头部与围裙，缺素材时回退。
func (f *Frame) PlaceholderPhoto(x, y, w, h int, body Color) {
	f.FillRect(x, y, w, h, NewsBlue)
	f.StrokeRect(x, y, w, h, Outline)
	headW, headH := w/2, h*2/5
	hx, hy := x+(w-headW)/2, y+h/6
	f.FillRect(hx-2, hy-headH/5, headW/4, headH/4, body)
	f.FillRect(hx+headW-headW/4+2, hy-headH/5, headW/4, headH/4, body)
	f.FillRect(hx, hy, headW, headH, body)
	f.StrokeRect(hx, hy, headW, headH, Outline)
	f.FillRect(hx+headW/4, hy+headH/2-1, 2, 2, Outline)
	f.FillRect(hx+headW*3/4-2, hy+headH/2-1, 2, 2, Outline)
	f.FillRect(x+w/4, y+h*3/4, w/2, h/4, Cream)
	f.StrokeRect(x+w/4, y+h*3/4, w/2, h/4, Outline)
}

// PlaceholderCustomer 画营业时的小客人（16×24）。
func (f *Frame) PlaceholderCustomer(x, y int, c Color) {
	f.FillRect(x+4, y, 8, 8, c)
	f.StrokeRect(x+4, y, 8, 8, Outline)
	f.FillRect(x+2, y+8, 12, 16, c)
	f.StrokeRect(x+2, y+8, 12, 16, Outline)
	f.FillRect(x+4, y+8, 2, 2, Outline)
	f.FillRect(x+10, y+8, 2, 2, Outline)
}

// Dim 用棋盘格把矩形压暗（50% 的像素替换为夜色 Night），只用调色板颜色，
// 不做渐变 / alpha 混合；用于弹窗背景压暗 50%（5.2）与打烊叠加（5.7 #8）。
func (f *Frame) Dim(x, y, w, h int) {
	x0, y0, x1, y1 := clip(x, y, w, h)
	for yy := y0; yy < y1; yy++ {
		for xx := x0; xx < x1; xx++ {
			if (xx+yy)%2 == 0 {
				f.Set(xx, yy, Night)
			}
		}
	}
}
