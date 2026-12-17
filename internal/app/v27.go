package app

// v2.7 菜单 / 合同议价 / 大电视新闻的 ViewModel 辅助（只在 buildView 时调用）。

import (
	"wwgame/internal/app/screens"
	"wwgame/internal/core"
	"wwgame/internal/render"
)

const menuPageSize = 7

func (f *flowState) coffeeDef(id string) *core.CoffeeDef {
	for i := range st.cfg.Coffees {
		if st.cfg.Coffees[i].ID == id {
			return &st.cfg.Coffees[i]
		}
	}
	return nil
}

func (f *flowState) coffeeName(id string) string {
	if d := f.coffeeDef(id); d != nil {
		return f.line(d.NameKey)
	}
	return id
}

// saleDrinkName / saleDrinkSprite 优先显示菜单咖啡，回退经典 6 款。
func (f *flowState) saleDrinkName(sale *core.Sale) string {
	if sale.CoffeeID != "" {
		return f.coffeeName(sale.CoffeeID)
	}
	return f.drinkName(sale.Drink)
}

func (f *flowState) saleDrinkSprite(sale *core.Sale) string {
	if sale.CoffeeID != "" {
		if d := f.coffeeDef(sale.CoffeeID); d != nil {
			return d.Icon
		}
	}
	return "drink_" + string(sale.Drink)
}

func (f *flowState) seasonName() string {
	if s := core.SeasonForWeek(f.game.Week, &st.cfg); s != nil {
		return f.line(s.NameKey)
	}
	return ""
}

func (f *flowState) seasonHotText() string {
	s := core.SeasonForWeek(f.game.Week, &st.cfg)
	if s == nil || len(s.HotTags) == 0 {
		return ""
	}
	return f.line("season.tag." + s.HotTags[0])
}

func (f *flowState) tvNewsTitle(item core.NewsItem) string {
	key := ""
	switch item.ID {
	case core.NewsJBSpot:
		key = "evt.jailbreak_spot.title"
	case core.NewsCoffeeHot:
		key = "evt.coffee_hot.title"
	case core.GoodReviewNewsID:
		key = "evt.good_review.title"
	case core.BadReviewNewsID:
		key = "evt.bad_review.title"
	case core.NewsJBPolice:
		key = "evt.jailbreak_police.title"
	case core.NewsUnionFlyer:
		key = "evt.union_flyer.title"
	default:
		key = ""
	}
	if key == "" {
		return f.newsTitle(item.ID)
	}
	return screens.Format(f.line(key), item.Vars)
}

func (f *flowState) tvHeadline() string {
	if len(f.game.TVNews) > 0 {
		return f.tvNewsTitle(f.game.TVNews[0])
	}
	return f.line("ui.tv.none")
}

func (f *flowState) menuPageCount() int {
	n := len(core.MenuCandidates(&f.game, &st.cfg))
	if n <= 0 {
		return 1
	}
	return (n + menuPageSize - 1) / menuPageSize
}

func buildTVPopup(f *flowState, p *screens.Popup, b *viewBuilder, l screens.Layout,
	add func(string, render.Color, int), kv func(string, map[string]string) string) {
	p.Title = f.line("ui.tv.title")
	if len(f.game.TVNews) == 0 {
		add(f.line("ui.tv.none"), render.Gray, 1)
	} else {
		for i := range f.game.TVNews {
			if i >= 3 {
				break
			}
			item := &f.game.TVNews[i]
			col := render.Cream
			if item.Tag == core.TagWarning {
				col = render.Tomato
			} else if item.Tag == core.TagOpportunity {
				col = render.Gold
			}
			add(f.tvNewsTitle(*item), col, 1)
		}
	}
	p.Hint = kv("ui.tv.season", map[string]string{"n": f.seasonName()})
	popupButtons(f, b, l, [][2]string{{"popup.back", "ui.popup.back"}}, nil)
}

func (f *flowState) initOffer(dogID uint32) {
	f.offerDogID = dogID
	f.offerExpect = core.ApplicantExpectedWage(&f.game, dogID, &st.cfg)
	f.offerWage = float64(int64(f.offerExpect))
}

func (f *flowState) offerBand() string {
	d := applicantDogForView(f)
	if d == nil {
		return f.line("ui.offer.chanceLow")
	}
	p := core.OfferAcceptChance(&f.game, d, f.offerWage, &st.cfg)
	if p >= st.cfg.Balance.OfferHighBand {
		return f.line("ui.offer.chanceHigh")
	}
	if p >= st.cfg.Balance.OfferMidBand {
		return f.line("ui.offer.chanceMid")
	}
	return f.line("ui.offer.chanceLow")
}

func applicantDogForView(f *flowState) *core.Dog {
	for i := range f.game.Applicants {
		if f.game.Applicants[i].Dog.ID == f.offerDogID {
			return &f.game.Applicants[i].Dog
		}
	}
	return nil
}

func buildOfferPopup(f *flowState, p *screens.Popup, b *viewBuilder, l screens.Layout,
	add func(string, render.Color, int), kv func(string, map[string]string) string) {
	p.Title = f.line("ui.offer.title")
	add(kv("ui.offer.expected", map[string]string{"n": money(f.offerExpect)}), render.Cream, 1)
	add(kv("ui.offer.current", map[string]string{"n": money(f.offerWage)}), render.Gold, 1)
	add(f.offerBand(), render.Mint, 1)
	add(f.line("ui.offer.hint"), render.Gray, 1)
	p.Hint = f.line("ui.report.hint")
	popupButtons(f, b, l, [][2]string{
		{"offer.minus", "ui.offer.minus"},
		{"offer.plus", "ui.offer.plus"},
		{"offer.accept", "ui.offer.accept"},
		{"popup.back", "ui.popup.back"},
	}, []core.Action{
		{}, {},
		{Type: core.ActOfferWage, ApplicantDogID: f.offerDogID, OfferWage: f.offerWage},
		{},
	})
}

func buildMenuPopup(f *flowState, p *screens.Popup, b *viewBuilder, l screens.Layout,
	add func(string, render.Color, int), kv func(string, map[string]string) string) {
	p.Title = f.line("ui.menu.title")
	all := core.MenuCandidates(&f.game, &st.cfg)
	pages := f.menuPageCount()
	if f.page >= pages {
		f.page = 0
	}
	start := f.page * menuPageSize
	end := start + menuPageSize
	if end > len(all) {
		end = len(all)
	}
	if len(all) == 0 {
		add(f.line("ui.menu.none"), render.Gray, 1)
	}
	rects := screens.PopupRowRects(l, end-start)
	for i := start; i < end; i++ {
		e := &all[i]
		state := f.line("ui.menu.off")
		col := render.Cream
		if e.Selected {
			state, col = f.line("ui.menu.on"), render.Gold
		}
		if !e.CanServe || !e.Unlocked {
			col = render.Gray
		}
		add(kv("ui.menu.row", map[string]string{
			"n": f.line(e.NameKey), "price": money(e.Price),
			"tier": itoa(int(e.Tier)), "state": state,
		}), col, 1)
		if j := i - start; j < len(rects) {
			b.plain("menu.row:"+itoa(i), screens.HitRect(rects[j], l))
			if r := core.CanDo(&f.game, core.Action{
				Type: core.ActToggleMenu, CoffeeID: e.ID,
			}, &st.cfg); !r.OK() {
				b.hits[len(b.hits)-1].Disabled = true
				b.hits[len(b.hits)-1].Reason = f.reasonText(r)
			}
		}
	}
	p.Hint = kv("ui.menu.season", map[string]string{
		"n": f.seasonName(), "t": f.seasonHotText(),
	})
	buttons := [][2]string{}
	if pages > 1 {
		buttons = append(buttons, [2]string{"popup.page", "ui.popup.pageKey"})
	}
	buttons = append(buttons, [2]string{"popup.back", "ui.popup.back"})
	popupButtons(f, b, l, buttons, nil)
}
