package app

// 营业日历、今日销售记录与完美饮品判定的 ViewModel 辅助（都只在 buildView 时调用）。

import (
	"wwgame/internal/app/screens"
	"wwgame/internal/core"
	"wwgame/internal/render"
)

const salesPageSize = 7

func salesPages(g *core.GameState) int {
	n := len(g.Today.Timeline)
	if n <= 0 {
		return 1
	}
	return (n + salesPageSize - 1) / salesPageSize
}

func (f *flowState) isPerfectSale(sale *core.Sale) bool {
	return st.cfg.Balance.ReputationEnabled &&
		float64(sale.CoffeeScore) > st.cfg.Balance.CoffeePerfectAnimMin
}

func buildSalesPopup(f *flowState, p *screens.Popup, b *viewBuilder, l screens.Layout,
	add func(string, render.Color, int), kv func(string, map[string]string) string) {
	p.Title = f.line("ui.sales.title")
	tl := f.game.Today.Timeline
	pages := salesPages(&f.game)
	if f.page >= pages {
		f.page = 0
	}
	if len(tl) == 0 {
		add(f.line("ui.sales.empty"), render.Gray, 1)
	} else {
		start := f.page * salesPageSize
		end := start + salesPageSize
		if end > len(tl) {
			end = len(tl)
		}
		for i := start; i < end; i++ {
			sale := &tl[i]
			idx := itoa(i + 1)
			if sale.Lost != "" {
				switch {
				case sale.Lost == core.LostLeft:
					add(kv("ui.sales.leave", map[string]string{"i": idx}), render.Tomato, 1)
				case sale.Drink == "":
					add(kv("ui.sales.lostNoDrink", map[string]string{"i": idx}), render.Gray, 1)
				default:
					add(kv("ui.sales.lost", map[string]string{
						"i": idx, "d": f.saleDrinkName(sale),
					}), render.Gray, 1)
				}
				continue
			}
			name := dogName(&f.game, sale.DogID)
			drink := f.saleDrinkName(sale)
			if sale.Assigned {
				col := render.Cream
				if sale.CoffeeGrade <= 1 {
					col = render.Gold
				} else if sale.CoffeeGrade >= 3 {
					col = render.Tomato
				}
				add(kv("ui.sales.row", map[string]string{
					"i": idx, "dog": name, "drink": drink,
					"score": itoa(int(sale.CoffeeScore)), "price": money(sale.Price),
				}), col, 1)
			} else {
				add(kv("ui.sales.rowDefault", map[string]string{
					"i": idx, "dog": name, "drink": drink, "price": money(sale.Price),
				}), render.Gray, 1)
			}
		}
	}
	p.Hint = kv("ui.popup.page", map[string]string{
		"n": itoa(f.page + 1), "m": itoa(pages),
	})
	buttons := [][2]string{}
	if pages > 1 {
		buttons = append(buttons, [2]string{"popup.page", "ui.popup.pageKey"})
	}
	buttons = append(buttons, [2]string{"popup.back", "ui.popup.back"})
	popupButtons(f, b, l, buttons, nil)
}

// ---------- 日历 ----------

func (f *flowState) paydayWeekday() int32 {
	dpw := st.cfg.Balance.DaysPerWeek
	w := st.cfg.Balance.PaydayWeekday
	if w <= 0 || w > dpw {
		return dpw
	}
	return w
}

func calendarDayPart(day, dpw int32) (week, weekday int32) {
	if day <= 0 || dpw <= 0 {
		return 0, 0
	}
	return (day-1)/dpw + 1, (day-1)%dpw + 1
}

func (f *flowState) dayHasEvent(day int32) bool {
	dpw := st.cfg.Balance.DaysPerWeek
	if dpw <= 0 {
		return false
	}
	week, wd := calendarDayPart(day, dpw)
	if week < 1 || week > st.cfg.Balance.TotalWeeks {
		return false
	}
	if wd == f.paydayWeekday() || wd == dpw {
		return true
	}
	for i := range st.cfg.Balance.Calendar {
		ce := &st.cfg.Balance.Calendar[i]
		if ce.Week == week && ce.Day == wd {
			return true
		}
	}
	if wd == 1 {
		for i := range st.cfg.Drinks {
			d := &st.cfg.Drinks[i]
			if d.UnlockWeek == week && d.UnlockWeek > 1 {
				return true
			}
		}
	}
	return false
}

func appendCalendarRows(f *flowState, day int32,
	add func(string, render.Color, int), kv func(string, map[string]string) string) {
	const maxRows = 6
	added := 0
	addRow := func(text string, col render.Color) {
		if added < maxRows {
			add(text, col, 1)
			added++
		}
	}
	dpw := st.cfg.Balance.DaysPerWeek
	week, wd := calendarDayPart(day, dpw)
	if week < 1 || week > st.cfg.Balance.TotalWeeks {
		addRow(f.line("ui.calendar.none"), render.Gray)
		return
	}
	if wd == f.paydayWeekday() {
		addRow(f.line("ui.calendar.paydayTitle"), render.Gold)
		addRow(kv("ui.calendar.paydayTotal", map[string]string{
			"n": money(f.derived.PayrollTotal),
		}), render.Cream)
		pending := ""
		for _, pe := range f.derived.Payroll {
			line := kv("ui.calendar.paydog", map[string]string{
				"n": dogName(&f.game, pe.DogID), "w": money(pe.Wage),
			})
			if pending == "" {
				pending = line
				continue
			}
			addRow(kv("ui.calendar.paypair", map[string]string{"a": pending, "b": line}), render.Latte)
			pending = ""
		}
		if pending != "" {
			addRow(pending, render.Latte)
		}
	}
	if wd == dpw {
		addRow(f.line("ui.calendar.settleTitle"), render.Milk)
		addRow(f.line("ui.calendar.settleDesc"), render.Cream)
	}
	for i := range st.cfg.Balance.Calendar {
		ce := &st.cfg.Balance.Calendar[i]
		if ce.Week == week && ce.Day == wd {
			addRow(kv("ui.calendar.holidayTitle", map[string]string{
				"n": f.newsTitle(ce.News),
			}), render.Gold)
			addRow(f.line("ui.calendar.holidayDesc"), render.Cream)
		}
	}
	if wd == 1 {
		for i := range st.cfg.Drinks {
			d := &st.cfg.Drinks[i]
			if d.UnlockWeek == week && d.UnlockWeek > 1 {
				addRow(f.line("ui.calendar.unlockTitle"), render.Milk)
				addRow(kv("ui.calendar.unlockDesc", map[string]string{
					"n": f.line(d.NameKey),
				}), render.Cream)
			}
		}
	}
	if added == 0 {
		addRow(f.line("ui.calendar.none"), render.Gray)
	}
}

func buildCalendarPopup(f *flowState, p *screens.Popup, b *viewBuilder, l screens.Layout,
	add func(string, render.Color, int), kv func(string, map[string]string) string) {
	p.Title = f.line("ui.calendar.title")
	dpw := st.cfg.Balance.DaysPerWeek
	totalWeeks := st.cfg.Balance.TotalWeeks
	if dpw <= 0 {
		dpw = 1
	}
	if totalWeeks <= 0 {
		totalWeeks = 1
	}
	if f.calWeek < 1 {
		f.calWeek = 1
	}
	if f.calWeek > totalWeeks {
		f.calWeek = totalWeeks
	}
	if f.calSelDay < 0 {
		f.calSelDay = 0
	}
	if f.calSelDay >= int(dpw) {
		f.calSelDay = int(dpw) - 1
	}
	cal := &screens.PopupCalendar{
		Week:     kv("ui.calendar.week", map[string]string{"w": itoa(int(f.calWeek))}),
		Today:    -1,
		Selected: f.calSelDay,
	}
	for i := 0; i < 7 && i < int(dpw); i++ {
		cal.Weekdays[i] = f.line("ui.weekday." + itoa(i+1))
	}
	base := (f.calWeek - 1) * dpw
	maxDay := totalWeeks * dpw
	for i := 0; i < int(dpw) && i < 7; i++ {
		day := base + int32(i) + 1
		if day >= 1 && day <= maxDay {
			cal.Dates[i] = itoa(int(day))
			cal.Marks[i] = f.dayHasEvent(day)
		}
	}
	todayWeek, todayWd := calendarDayPart(f.game.Day, dpw)
	if todayWeek == f.calWeek && todayWd >= 1 && todayWd <= dpw {
		cal.Today = int(todayWd - 1)
	}
	p.Calendar = cal
	selDay := base + int32(f.calSelDay) + 1
	p.Hint = kv("ui.calendar.selected", map[string]string{
		"n": itoa(int(selDay)),
		"d": f.line("ui.weekday." + itoa(f.calSelDay+1)),
	})
	appendCalendarRows(f, selDay, add, kv)
	popupButtons(f, b, l, [][2]string{
		{"cal.prev", "ui.calendar.prev"},
		{"cal.next", "ui.calendar.next"},
		{"popup.back", "ui.popup.back"},
	}, nil)
	for i := range b.hits {
		switch b.hits[i].ID {
		case "cal.prev":
			if f.calWeek <= 1 {
				b.hits[i].Disabled = true
			}
		case "cal.next":
			if f.calWeek >= totalWeeks {
				b.hits[i].Disabled = true
			}
		}
	}
	rects := screens.CalendarDayRects(l)
	for i := 0; i < int(dpw) && i < 7; i++ {
		day := base + int32(i) + 1
		if day < 1 || day > maxDay {
			continue
		}
		b.plain("cal.day:"+itoa(i), screens.HitRect(rects[i], l))
	}
}
