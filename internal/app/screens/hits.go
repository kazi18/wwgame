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
