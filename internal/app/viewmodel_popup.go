package app

// S7 弹窗 / 开局页 / 结算页的 ViewModel 构造（spec 5.3；ASSUMPTIONS A139、A151、A152）。

import (
	"slices"
	"strings"

	"wwgame/internal/app/screens"
	"wwgame/internal/core"
	"wwgame/internal/render"
)

func buildTitleView(f *flowState, b *viewBuilder, l screens.Layout) {
	v := b.v
	seedText := f.digits
	if seedText == "" {
		seedText = f.n(int(f.seed))
	}
	v.SeedText = f.fmtKey("ui.title.seed", map[string]string{"n": seedText})
	v.HasSave = f.hasSave
	rects := screens.TitleKeyRects(l, l.Popup)
	keys := [12]string{
		"1", "2", "3", "4", "5", "6", "7", "8", "9",
		"ui.title.clear", "0", "ui.title.random",
	}
	ids := [12]string{
		"seed:1", "seed:2", "seed:3", "seed:4", "seed:5", "seed:6",
		"seed:7", "seed:8", "seed:9", "seed.clear", "seed:0", "seed.rand",
	}
	for i := 0; i < len(keys); i++ {
		label := keys[i]
		if strings.HasPrefix(label, "ui.") {
			label = f.line(label)
		}
		b.hit(ids[i], label, rects[i], core.Action{})
	}
	startR, contR := screens.TitleStartRects(l, l.Popup)
	b.hit("start", f.line("ui.title.start"), startR, core.Action{})
	b.hit("continue", f.line("ui.title.continue"), contR, core.Action{})
	b.hits[len(b.hits)-1].Disabled = !f.hasSave
	v.Hits = b.hits
}

func row(text string, col render.Color, scale int) screens.PopupRow {
	return screens.PopupRow{Text: text, Color: col, Scale: scale}
}

func (b *viewBuilder) popupHit(id, label string, r screens.Rect, a core.Action) {
	b.hit(id, label, r, a)
}

func starText(d *core.Dog) string {
	var s strings.Builder
	for i := 0; i < core.DrinkCount; i++ {
		if i > 0 {
			s.WriteByte(' ')
		}
		s.WriteString(num(int(d.Stars[i])))
	}
	return s.String()
}

// buildPopup 返回当前弹窗内容与按钮命中表。
func buildPopup(f *flowState, b *viewBuilder, l screens.Layout) (*screens.Popup, []screens.Hit) {
	p := &screens.Popup{}
	g := &f.game
	add := func(text string, col render.Color, scale int) { p.Rows = append(p.Rows, row(text, col, scale)) }
	kv := func(key string, m map[string]string) string { return f.fmtKey(key, m) }

	switch f.popup {
	case popT0: // v2.4 / S8-b：3 只应聘狗，可看基础属性与周薪并点行选聘
		p.Title = f.line("ui.t0.title")
		add(f.line("ui.t0.hint"), render.Gray, 1)
		rects := screens.PopupRowRects(l, 1+len(g.T0Candidates)*2)
		for i := range g.T0Candidates {
			d := &g.T0Candidates[i]
			add(kv("ui.t0.candidate", map[string]string{
				"n": d.Name, "b": f.line(breedKey(d.Breed)), "t": f.line(shownKey(d.Shown)),
			}), render.Milk, 1)
			add(kv("ui.t0.stats", map[string]string{
				"s": starText(d), "w": money(core.T0Wage(g, d.ID, &st.cfg)),
			}), render.Cream, 1)
			if idx := 1 + i*2; idx < len(rects) {
				r := rects[idx]
				r.H *= 2
				b.hidden("t0:"+itoa(i), r, core.Action{})
			}
		}
		popupButtons(f, b, l, [][2]string{{"t0.skip", "ui.t0.skip"}}, nil)

	case popIntro:
		p.Title = f.line("ui.intro.title")
		add(f.line("ui.intro.body"), render.Cream, 1)
		popupButtons(f, b, l, [][2]string{{"popup.ok", "ui.popup.ok"}}, nil)

	case popLedger:
		p.Title = f.line("ui.ledger.title")
		if f.page == 0 {
			d := &g.Yesterday
			add(kv("ui.ledger.customers", map[string]string{"n": itoa(int(d.Customers))}), render.Cream, 1)
			add(kv("ui.ledger.lost", map[string]string{"a": itoa(int(d.LostNoSkill)), "b": itoa(int(d.LostBusy))}), render.Gray, 1)
			add(kv("ui.ledger.revenue", map[string]string{"n": money(d.Revenue)}), render.Cream, 1)
			add(kv("ui.ledger.cost", map[string]string{"n": money(d.Cost)}), render.Cream, 1)
			add(kv("ui.ledger.event", map[string]string{"n": money(d.EventGold)}), render.Tomato, 1)
			add(kv("ui.ledger.wages", map[string]string{"n": money(d.Wages)}), render.Cream, 1)
			add(kv("ui.ledger.gold", map[string]string{"n": money(g.Gold)}), render.Cream, 1)
			net := d.Revenue - d.Cost + d.EventGold - d.Wages // 4.1 注释的展示公式（A147）
			add(kv("ui.ledger.net", map[string]string{"n": money(net)}), render.Gold, 2)
			for _, pd := range d.PerDog {
				name := dogName(g, pd.DogID)
				add(kv("ui.ledger.perDog", map[string]string{
					"name": name, "a": itoa(int(pd.Cups)), "b": money(pd.Revenue),
				}), render.Latte, 1)
			}
			for _, key := range d.Notes {
				add(f.line(key), render.Gray, 1)
			}
		} else {
			week := lastWeek(g)
			add(kv("ui.week.title", map[string]string{"n": itoa(int(week.Week))}), render.Milk, 1)
			add(kv("ui.week.revenue", map[string]string{"n": money(week.Revenue)}), render.Cream, 1)
			add(kv("ui.week.cost", map[string]string{"n": money(week.Cost)}), render.Cream, 1)
			add(kv("ui.week.wages", map[string]string{"n": money(week.Wages)}), render.Cream, 1)
			add(kv("ui.week.event", map[string]string{"n": money(week.EventGold)}), render.Tomato, 1)
			add(kv("ui.week.net", map[string]string{"n": money(week.Net)}), render.Gold, 1)
			add(kv("ui.week.gold", map[string]string{"n": money(week.GoldEnd)}), render.Cream, 1)
			add(f.line("ui.week.board"), render.Milk, 1)
			for i, dd := range f.derived.Dogs {
				if i >= len(g.Dogs) || i >= 2 {
					break
				}
				col := render.Cream
				if dd.EfficiencyLow {
					col = render.Tomato
				}
				add(kv("ui.week.row", map[string]string{
					"name": g.Dogs[i].Name, "a": itoa(int(g.Dogs[i].Week.Served)), "b": money(dd.WeekRevenue),
				}), col, 1)
			}
			add(f.line("ui.week.rank"), render.Milk, 1)
			rank := append([]core.DogWeek(nil), week.PerDog...)
			slices.SortStableFunc(rank, func(a, b core.DogWeek) int {
				if a.Board > b.Board {
					return -1
				}
				if a.Board < b.Board {
					return 1
				}
				if a.DogID < b.DogID {
					return -1
				}
				return 1
			})
			for i, dw := range rank {
				if i >= 2 {
					break
				}
				add(kv("ui.week.row", map[string]string{
					"name": dogName(g, dw.DogID), "a": itoa(i + 1), "b": money(dw.Board),
				}), render.Latte, 1)
			}
		}
		hasSecond := len(g.History) > 0 && g.Yesterday.Wages > 0
		p.Hint = kv("ui.popup.page", map[string]string{
			"n": itoa(f.page + 1), "m": itoa(2),
		})
		if hasSecond {
			popupButtons(f, b, l, [][2]string{
				{"popup.page", "ui.popup.page"}, {"popup.ok", "ui.popup.ok"},
			}, nil)
		} else {
			popupButtons(f, b, l, [][2]string{{"popup.ok", "ui.popup.ok"}}, nil)
		}

	case popNews:
		p.Title = kv("ui.news.masthead", map[string]string{"n": itoa(int(g.Day))})
		if len(g.Newspaper) == 0 {
			add(f.line("evt.none.title"), render.Cream, 1)
		} else {
			add(f.line("ui.news.head"), render.Gray, 1)
			for i, item := range g.Newspaper {
				if i >= 3 {
					break
				}
				col := render.NewsBlue
				if item.Tag == "opportunity" {
					col = render.Gold
				} else if item.Tag == "warning" {
					col = render.Tomato
				}
				add(f.newsTitle(item.ID), col, 1)
			}
		}
		add(f.line("ui.news.byline"), render.Latte, 1)
		popupButtons(f, b, l, [][2]string{{"popup.ok", "ui.popup.ok"}}, nil)

	case popSettings:
		p.Title = f.line("ui.settings.title")
		state := f.line("ui.settings.grain.off")
		if st.ui.Grain {
			state = f.line("ui.settings.grain.on")
		}
		add(f.line("ui.settings.grain")+" "+state, render.Cream, 1)
		popupButtons(f, b, l, [][2]string{
			{"popup.grain", "ui.settings.grain"},
			{"popup.new", "ui.settings.new"},
			{"popup.back", "ui.popup.back"},
		}, nil)

	case popNewGame:
		p.Title = f.line("ui.settings.new")
		add(f.line("ui.settings.new.confirm"), render.Tomato, 1)
		popupButtons(f, b, l, [][2]string{
			{"popup.confirm", "ui.popup.confirm"}, {"popup.cancel", "ui.popup.cancel"},
		}, nil)

	case popCards:
		p.Title = kv("ui.cards.title", map[string]string{
			"n": itoa(len(g.Cards)), "m": itoa(int(st.cfg.Balance.CardCap)),
		})
		if len(g.Cards) == 0 {
			add(f.line("ui.cards.none"), render.Gray, 1)
		} else {
			if f.page >= len(g.Cards) {
				f.page = 0
			}
			c := &g.Cards[f.page]
			add(c.Dog.Name, render.Milk, 1)
			add(kv("ui.cards.breed", map[string]string{"n": f.line(breedKey(c.Dog.Breed))}), render.Cream, 1)
			add(kv("ui.cards.trait", map[string]string{"n": f.line(shownKey(c.Dog.Shown))}), render.Cream, 1)
			if f.page < len(f.derived.Cards) {
				add(kv("ui.cards.wage", map[string]string{"n": money(f.derived.Cards[f.page].ExpectedWage)}), render.Cream, 1)
			}
			add(kv("ui.cards.intent", map[string]string{"n": itoa(int(c.Intent))}), render.Gold, 1)
			add(kv("ui.cards.kept", map[string]string{"n": itoa(int(c.KeptDay))}), render.Gray, 1)
			add(f.line("ui.cards.skills")+" "+starText(&c.Dog), render.Latte, 1)
			p.Hint = kv("ui.popup.page", map[string]string{
				"n": itoa(f.page + 1), "m": itoa(len(g.Cards)),
			})
		}
		buttons := [][2]string{
			{"popup.invite", "ui.cards.invite"},
			{"popup.discard", "ui.cards.discard"},
			{"popup.next", "ui.popup.page"},
			{"popup.back", "ui.popup.back"},
		}
		acts := []core.Action{}
		if len(g.Cards) > 0 {
			id := g.Cards[f.page].Dog.ID
			acts = []core.Action{
				{Type: core.ActInviteCard, CardDogID: id},
				{Type: core.ActDiscardCard, CardDogID: id}, {}, {},
			}
		}
		popupButtons(f, b, l, buttons, acts)
		for i := range b.hits {
			if len(g.Cards) == 0 && (b.hits[i].ID == "popup.invite" || b.hits[i].ID == "popup.discard") {
				b.hits[i].Disabled = true
			}
		}

	case popBook:
		p.Title = f.line("ui.handbook.title")
		group := 0
		if f.page == 1 {
			group = 1
		}
		title := f.line("ui.handbook.sly")
		if group == 1 {
			title = f.line("ui.handbook.fragile")
		}
		add(title, render.Tomato, 1)
		n := 0
		for _, t := range st.cfg.Tells {
			want := t.Trait == core.TraitSly
			if group == 1 {
				want = t.Trait == core.TraitFragile
			}
			if !want {
				continue
			}
			col := render.Gray
			if slices.Contains(g.SeenTells, t.ID) {
				col = render.Cream
			}
			text := f.line("ui.handbook.hidden")
			if slices.Contains(g.SeenTells, t.ID) {
				text = f.line(t.TextKey)
			}
			add(text, col, 1)
			n++
		}
		_ = n
		popupButtons(f, b, l, [][2]string{
			{"popup.page", "ui.popup.page"}, {"popup.back", "ui.popup.back"},
		}, nil)

	case popDog:
		// v2.4 / S8-b：属性面板分两页（基础属性 / 技能特性），弹窗最多 9 行。
		p.Title = f.line("ui.dog.title")
		if f.dogIndex >= len(g.Dogs) {
			f.dogIndex = 0
		}
		if len(g.Dogs) > 0 {
			d := &g.Dogs[f.dogIndex]
			dd := findDerived(f, d.ID)
			add(d.Name, render.Milk, 1)
			if f.page == 0 {
				add(kv("ui.dog.trait", map[string]string{"n": f.line(shownKey(d.Shown))}), render.Cream, 1)
				add(kv("ui.dog.attr", map[string]string{"n": money(dd.Attr)}), render.Cream, 1)
				add(kv("ui.dog.loyalty", map[string]string{"n": itoa(int(d.Loyalty))}), render.Gold, 1)
				add(kv("ui.dog.contract", map[string]string{"n": money(d.ContractWage)}), render.Cream, 1)
				add(kv("ui.dog.expected", map[string]string{"n": money(dd.ExpectedWage)}), render.Cream, 1)
				if dd.HasEfficiency {
					col := render.Cream
					if dd.EfficiencyLow {
						col = render.Tomato
					}
					add(kv("ui.dog.eff", map[string]string{"n": money(dd.Efficiency)}), col, 1)
				}
				add(kv("ui.dog.complaints", map[string]string{"n": itoa(len(d.ComplaintsLog))}), render.Gray, 1)
			} else {
				add(kv("ui.dog.avgStar", map[string]string{"n": money(dd.AvgStar)}), render.Gold, 1)
				add(kv("ui.dog.dailyCups", map[string]string{"n": itoa(int(dd.DailyCups))}), render.Mint, 1)
				for i, drink := range core.AllDrinks {
					if dd.ServeTime[i] > 0 {
						add(kv("ui.dog.speed", map[string]string{"n": money(dd.ServeTime[i])}), render.Cream, 1)
						break
					}
					_ = drink
				}
				add(kv("ui.dog.cups", map[string]string{"n": itoa(int(d.Week.Served))}), render.Cream, 1)
				add(f.line("ui.resume.skills"), render.Milk, 1)
				add(starText(d), render.Latte, 1)
			}
		}
		id := uint32(0)
		if len(g.Dogs) > 0 {
			id = g.Dogs[f.dogIndex].ID
		}
		popupButtons(f, b, l, [][2]string{
			{"popup.page", "ui.popup.dogpage"},
			{"popup.investigate", "ui.dog.investigate"},
			{"popup.fire", "ui.dog.fire"},
			{"popup.back", "ui.popup.back"},
		}, []core.Action{
			{}, {Type: core.ActInvestigate, DogID: id},
			{Type: core.ActFire, DogID: id, Flag: true}, {},
		})

	case popDiscard:
		p.Title = f.line("ui.cards.discard")
		name := ""
		if f.cardIndex < len(g.Cards) {
			name = g.Cards[f.cardIndex].Dog.Name
		}
		add(kv("ui.cards.confirm", map[string]string{"n": name}), render.Tomato, 1)
		popupButtons(f, b, l, [][2]string{
			{"popup.confirm", "ui.popup.confirm"}, {"popup.cancel", "ui.popup.cancel"},
		}, nil)

	case popPickDog, popPickOrder:
		p.Title = f.line("ui.pickdog.title")
		if f.popup == popPickOrder {
			p.Title = f.line("ui.order.pick.title") // S7b 逐单指派
		}
		if len(f.pickIDs) == 0 {
			add(f.line("ui.pickdog.empty"), render.Gray, 1)
		}
		for i, id := range f.pickIDs {
			add(itoa(i+1)+" "+dogName(g, id), render.Cream, 1)
		}
		rects := screens.PopupRowRects(l, len(f.pickIDs))
		for i, id := range f.pickIDs {
			if i < len(rects) {
				b.plain("popup.pick:"+f.n(i), screens.HitRect(rects[i], l))
			}
			_ = id
		}
		popupButtons(f, b, l, [][2]string{{"popup.cancel", "ui.popup.cancel"}}, nil)
	}
	return p, b.hits
}

// popupButtons 在弹窗底部按按钮数均分矩形；acts 非空时用 CanDo 判定置灰。
func popupButtons(f *flowState, b *viewBuilder, l screens.Layout,
	labels [][2]string, acts []core.Action) {
	rects := screens.PopupButtonRects(l, len(labels))
	for i, x := range labels {
		a := core.Action{}
		if i < len(acts) {
			a = acts[i]
		}
		b.popupHit(x[0], f.line(x[1]), rects[i], a)
	}
}

// buildEndingView 结算页（5.3；A151）：总净利 / 最佳员工 / 事件链 / 是否揭穿阴险狗。
func buildEndingView(f *flowState, v *screens.View, b *viewBuilder, l screens.Layout) {
	g := &f.game
	v.Screen = scrEnded
	title := "ui.ending.title"
	if g.Ending == core.EndingBankrupt {
		title = "ui.ending.bankrupt"
	}
	v.EndingTitle = f.line(title)
	total := 0.0
	for _, w := range g.History {
		total += w.Net
	}
	kv := func(key string, m map[string]string) string { return f.fmtKey(key, m) }
	v.EndingRows = append(v.EndingRows, kv("ui.ending.weeks", map[string]string{
		"t": num(int(st.cfg.Balance.TotalWeeks)), "n": money(total),
	}))

	bestName, bestID, bestVal := "", uint32(0), -1.0
	for i := range g.Dogs {
		sum := 0.0
		for _, w := range g.History {
			for _, pd := range w.PerDog {
				if pd.DogID == g.Dogs[i].ID {
					sum += pd.Board
				}
			}
		}
		if sum > bestVal || (sum == bestVal && g.Dogs[i].ID < bestID) {
			bestName, bestID, bestVal = g.Dogs[i].Name, g.Dogs[i].ID, sum
		}
	}
	v.EndingRows = append(v.EndingRows, kv("ui.ending.best", map[string]string{"n": bestName}))
	yn := f.line("ui.ending.no")
	if g.Flags[core.FlagSlyRevealed] != 0 {
		yn = f.line("ui.ending.yes")
	}
	v.EndingRows = append(v.EndingRows, kv("ui.ending.sly", map[string]string{"n": yn}))
	v.EndingRows = append(v.EndingRows, f.line("ui.ending.chains"))

	chains := [5][2]string{
		{core.FlagJBHired, "ui.chain.jailbreak"},
		{core.FlagGoodShop, "ui.chain.union"},
		{core.FlagStrike, "ui.chain.union"},
		{core.FlagDoorShibaSeen, "ui.chain.door"},
		{core.FlagRomanceActive, "ui.chain.romance"},
	}
	seen := 0
	for _, c := range chains {
		if g.Flags[c[0]] != 0 && !slices.Contains(v.EndingRows, f.line(c[1])) {
			v.EndingRows = append(v.EndingRows, f.line(c[1]))
			seen++
		}
	}
	if seen == 0 {
		v.EndingRows = append(v.EndingRows, f.line("ui.ending.empty"))
	}
	startR, _ := screens.TitleStartRects(l, l.Popup)
	b.hits = nil
	b.hit("again", f.line("ui.ending.again"), startR, core.Action{})
	v.Hits = b.hits
}

func lastWeek(g *core.GameState) core.WeekReport {
	if len(g.History) == 0 {
		return core.WeekReport{Week: g.Week - 1}
	}
	return g.History[len(g.History)-1]
}

func dogName(g *core.GameState, id uint32) string {
	for i := range g.Dogs {
		if g.Dogs[i].ID == id {
			return g.Dogs[i].Name
		}
	}
	return ""
}

func findDerived(f *flowState, id uint32) core.DogDerived {
	for _, d := range f.derived.Dogs {
		if d.DogID == id {
			return d
		}
	}
	return core.DogDerived{}
}

func itoa(v int) string { return screens.Format("{n}", map[string]string{"n": num(v)}) }

func num(v int) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var buf [24]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
