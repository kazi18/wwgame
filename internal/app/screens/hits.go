package screens

// S7 命中矩形（5.9）：最小 minHit×minHit，命中判定再向外扩 hitPad（由 app 层处理）。
// 这些函数同时被 drawFlow* 与 app 的 buildView 使用，保证"画在哪、点哪"完全一致。

func TitleKeyRects(l Layout, p Rect) []Rect {
	pad, bw, bh := 6, 56, l.MinHit
	out := make([]Rect, 0, 12)
	for i := 0; i < 12; i++ {
		out = append(out, Rect{p.X + 12 + (i%3)*(bw+pad), p.Y + 64 + (i/3)*(bh+pad), bw, bh})
	}
	return out
}

func TitleStartRects(l Layout, p Rect) (start, cont Rect) {
	y := p.Y + p.H - 24
	return Rect{p.X + 6, y, 100, 18}, Rect{p.X + p.W - 106, y, 100, 18}
}

func DialogOptionRects(l Layout, n int) []Rect {
	if n <= 0 {
		return nil
	}
	pad, bh := 6, l.MinHit
	bw := (l.Dialog.W - pad*(n+1)) / n
	by := l.Dialog.Y + l.Dialog.H - bh - 4
	out := make([]Rect, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, Rect{l.Dialog.X + pad + i*(bw+pad), by, bw, bh})
	}
	return out
}

func ActionSmallRects(l Layout) (cards, book Rect) {
	w, h := (l.Actions.W-12)/2, l.MinHit
	return Rect{l.Actions.X + 4, l.Actions.Y + 3, w, h},
		Rect{l.Actions.X + 8 + w, l.Actions.Y + 3, w, h}
}

func ActionMainRect(l Layout) Rect {
	h := l.MinHit
	return Rect{l.Actions.X + 4, l.Actions.Y + h + 8, l.Actions.W - 8, h + 2}
}

// SpeedRects 是营业 4 个操作按钮（S10-B：2×2 排版，让 4 字文案完整可读）。
// 只改命中矩形，不动 5.2 的 8 个 regions；第二排到 y+266，仍在 actions 内。
func SpeedRects(l Layout) []Rect {
	h := l.MinHit
	w := (l.Actions.W - 12) / 2
	out := make([]Rect, 0, 4)
	for i := 0; i < 4; i++ {
		out = append(out, Rect{
			l.Actions.X + 4 + (i%2)*(w+4),
			l.Actions.Y + h + 6 + (i/2)*(h+4),
			w, h,
		})
	}
	return out
}

// OrderTopRects 是营业中第一排两个操作（指定员工 / 下一单，或完成后的查看账本）。
func OrderTopRects(l Layout) (left, right Rect) {
	rs := SpeedRects(l)
	return rs[0], rs[1]
}

// OrderLedgerRect 是处理完全部客人后「查看账本」用的整行按钮（占用原第一排）。
func OrderLedgerRect(l Layout) Rect {
	rs := SpeedRects(l)
	return Rect{l.Actions.X + 4, rs[0].Y, l.Actions.W - 8, l.MinHit}
}

// OrderBottomRect 是营业中的「打烊」整行按钮（占用第二排，位置不再变化）。
func OrderBottomRect(l Layout) Rect {
	rs := SpeedRects(l)
	return Rect{l.Actions.X + 4, rs[2].Y, l.Actions.W - 8, l.MinHit}
}

// CalendarButtonRect 是「今日事项」标题栏右侧的日历入口。
func CalendarButtonRect(l Layout) Rect {
	return Rect{l.TodayList.X + l.TodayList.W - 4 - 34, l.TodayList.Y + 1, 34, l.MinHit}
}

// RaiseOptionRects 是涨薪方案弹窗里 4 档比例的 2×2 按钮。
func RaiseOptionRects(l Layout) [4]Rect {
	r := l.Popup
	w := (r.W - 20) / 2
	h := l.MinHit + 2
	y := r.Y + 34
	var out [4]Rect
	for i := 0; i < 4; i++ {
		out[i] = Rect{r.X + 6 + (i%2)*(w+4), y + (i/2)*(h+4), w, h}
	}
	return out
}

// CalendarDayRects 是日历弹窗里一周 7 天的点击矩形（弹窗最终位置，不含落下偏移）。
func CalendarDayRects(l Layout) [7]Rect {
	var out [7]Rect
	r := l.Popup
	const gap, yOff, h = 3, 20, 26
	cellW := (r.W - 12 - gap*6) / 7
	for i := 0; i < 7; i++ {
		out[i] = Rect{r.X + 6 + i*(cellW+gap), r.Y + yOff, cellW, h}
	}
	return out
}

func StaffIconRects(l Layout, n int) []Rect {
	rowY := l.StaffList.Y + l.LineHeight + 4
	out := make([]Rect, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, Rect{l.StaffList.X + 4, rowY + i*l.StaffRowH, l.StaffIcon, l.StaffIcon})
	}
	return out
}

func StaffNameRects(l Layout, n int) []Rect {
	rowY := l.StaffList.Y + l.LineHeight + 4
	out := make([]Rect, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, Rect{l.StaffList.X + 22, rowY + i*l.StaffRowH, 28, l.StaffRowH})
	}
	return out
}

func NewsRowRects(l Layout, n int) []Rect {
	ny := l.TodayList.Y + l.LineHeight + 3
	out := make([]Rect, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, Rect{l.TodayList.X + 4, ny + i*l.LineHeight, l.TodayList.W - 8, l.LineHeight})
	}
	return out
}

func PopupFooterRects(l Layout) (left, right Rect) {
	r := l.Popup
	y := r.Y + r.H - 20
	return Rect{r.X + 6, y, 72, 16}, Rect{r.X + r.W - 78, y, 72, 16}
}

// PopupButtonRects 把弹窗底部均分成 n 个按钮（S7 动态弹窗用）。
func PopupButtonRects(l Layout, n int) []Rect {
	if n <= 0 {
		return nil
	}
	r := l.Popup
	y, h := r.Y+r.H-20, 16
	w := (r.W - 12 - 4*(n-1)) / n
	out := make([]Rect, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, Rect{r.X + 6 + i*(w+4), y, w, h})
	}
	return out
}

// PopupRowRects 是弹窗内容区的行命中区（选狗列表等）。
func PopupRowRects(l Layout, n int) []Rect {
	r := l.Popup
	out := make([]Rect, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, Rect{r.X + 6, r.Y + 20 + i*l.LineHeight, r.W - 12, l.LineHeight})
	}
	return out
}

// PopupTableRowRects 是弹窗表格数据行的命中区（表头占第 0 行，数据从第 1 行起；A240）。
func PopupTableRowRects(l Layout, n int) []Rect {
	r := l.Popup
	out := make([]Rect, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, Rect{r.X + 6, r.Y + 20 + (i+1)*l.LineHeight, r.W - 12, l.LineHeight})
	}
	return out
}

// PopupPhotoRect 返回弹窗照片的位置（A258）：贴弹窗右内侧、顶边与第 1 行文字对齐，
// 不进入底部提示行（r.Y+r.H-36 起）和按钮行（r.Y+r.H-20 起）。
func PopupPhotoRect(r Rect, p *PopupPhoto) Rect {
	return Rect{r.X + r.W - 6 - p.W, r.Y + 20, p.W, p.H}
}

// PopupTextWidth 返回弹窗里顶边为 y 的一行文字可用的像素宽（A258）：
// 与照片矩形在竖直方向有交集的行让出照片宽度 + 4 像素间隔，其余行照旧用满内宽。
func PopupTextWidth(l Layout, r Rect, p *Popup, y int) int {
	width := r.W - 12
	if p.Photo == nil {
		return width
	}
	ph := PopupPhotoRect(r, p.Photo)
	if y < ph.Y+ph.H && y+l.LineHeight > ph.Y {
		width -= p.Photo.W + 4
	}
	return width
}

// 名片卡（A250）：popupCardEdge 与 ui_panel 九宫格的边宽（24/3）一致；
// 头像是立绘第 0 帧顶部、宽 popupCardFaceW 的 1:1 裁切（不缩放）。
const (
	popupCardEdge  = 8
	popupCardFaceW = 96
)

// PopupCardRects 返回名片卡、头像裁切与文字区在弹窗 r（已含落下偏移）里的位置。
// 名片只占用最后一行文字与按钮行之间的空白带，不挪动任何行或按钮；
// 空白带太矮时 ok=false（调用方不画）。
func PopupCardRects(l Layout, r Rect, rows int) (card, face, text Rect, ok bool) {
	if rows > 9 {
		rows = 9
	}
	top := r.Y + 20 + rows*l.LineHeight + 4
	h := r.Y + r.H - 24 - top
	if h < 2*popupCardEdge+24 || r.W < popupCardFaceW+4*popupCardEdge+24 {
		return
	}
	card = Rect{r.X + 6, top, r.W - 12, h}
	face = Rect{card.X + popupCardEdge, card.Y + popupCardEdge, popupCardFaceW, h - 2*popupCardEdge}
	textX := face.X + face.W + popupCardEdge
	text = Rect{textX, face.Y, card.X + card.W - popupCardEdge - textX, face.H}
	return card, face, text, true
}

// TVRect / MenuButtonRect 是 v2.7 顶栏菜单与店内大电视的命中区（坐标来自 ui.json）。
func TVRect(l Layout) Rect         { return l.TV }
func MenuButtonRect(l Layout) Rect { return l.MenuButton }

func GearRect(l Layout) Rect {
	s := l.MinHit
	return Rect{l.TopBar.X + l.TopBar.W - s - 2, l.TopBar.Y + 2, s, s}
}

// HitRect 把命中区向外扩 hitPad（5.9），并夹到不小于 minHit。
func HitRect(r Rect, l Layout) Rect {
	pad := l.HitPad
	out := Rect{r.X - pad, r.Y - pad, r.W + 2*pad, r.H + 2*pad}
	if out.W < l.MinHit {
		out.W = l.MinHit
	}
	if out.H < l.MinHit {
		out.H = l.MinHit
	}
	return out
}
