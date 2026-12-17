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
	case popT0: // v2.5 / S10-B：一位一位来面试，看完整属性词条再选（A211）
		p.Title = f.line("ui.t0.title")
		if f.t0Index >= len(g.T0Candidates) {
			f.t0Index = 0
		}
		if f.t0Index < len(g.T0Candidates) {
			d := &g.T0Candidates[f.t0Index]
			breed := string(d.Breed)
			// A258：弹窗右侧放这位应聘者的证件照（立绘第 0 帧头部裁切，坐标取 ui.t0Photo）。
			p.Photo = &screens.PopupPhoto{
				Sprite: "dog_" + breed, Breed: breed,
				W: l.T0Photo.W, H: l.T0Photo.H, SX: l.T0Photo.X, SY: l.T0Photo.Y, Crop: true,
			}
			add(kv("ui.t0.progress", map[string]string{
				"n": itoa(f.t0Index + 1), "m": itoa(len(g.T0Candidates)),
			}), render.Gold, 1)
			add(kv("ui.t0.candidate", map[string]string{
				"n": d.Name, "b": f.line(breedKey(d.Breed)), "t": f.line(shownKey(d.Shown)),
			}), render.Milk, 1)
			// 用可读的饮品列表代替 6 位星级数字串（A233）；这里只显示周薪。
			add(kv("ui.t0.stats", map[string]string{
				"w": money(core.T0Wage(g, d.ID, &st.cfg)),
			}), render.Cream, 1)
			for i := range d.Drinks {
				if i >= 3 { // 弹窗最多 9 行（A200）
					break
				}
				add(kv("ui.t0.drink", map[string]string{
					"n": f.drinkName(d.Drinks[i]),
					"s": itoa(int(d.Stars[core.DrinkIndex(d.Drinks[i])])),
				}), render.Latte, 1)
			}
			add(kv("ui.t0.attr", map[string]string{
				"n": money(core.T0Attr(g, d.ID, &st.cfg)),
			}), render.Gray, 1)
			add(kv("ui.t0.hired", map[string]string{
				"n": itoa(len(g.Dogs) - 1),
			}), render.Mint, 1)
			add(f.line("ui.t0.hint"), render.Gray, 1)
		}
		t0Act := core.Action{}
		if f.t0Index < len(g.T0Candidates) {
			t0Act = core.Action{Type: core.ActT0Hire, DogID: g.T0Candidates[f.t0Index].ID}
		}
		popupButtons(f, b, l, [][2]string{
			{"t0.hire", "ui.t0.hire"}, {"t0.prev", "ui.t0.prev"},
			{"t0.next", "ui.t0.next"}, {"t0.skip", "ui.t0.skip"},
		}, []core.Action{t0Act, {}, {}, {}})

	case popIntro:
		p.Title = f.line("ui.intro.title")
		add(f.line("ui.intro.body"), render.Cream, 1)
		popupButtons(f, b, l, [][2]string{{"popup.ok", "ui.popup.ok"}}, nil)

	case popLedger:
		p.Paper = screens.PaperLedger
		// v2.5（A243）：账本改 3 页，每页 ≤ 8 行（含 scale=2 的净利），避免与底部提示 / 按钮重叠。
		p.Title = f.line("ui.ledger.title")
		pages := ledgerPages(g)
		if f.page >= pages {
			f.page = 0
		}
		switch f.page {
		case 0:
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
		case 1:
			for i, pd := range g.Yesterday.PerDog {
				if i >= 6 {
					break
				}
				add(kv("ui.ledger.perDog", map[string]string{
					"name": dogName(g, pd.DogID), "a": itoa(int(pd.Cups)), "b": money(pd.Revenue),
				}), render.Latte, 1)
			}
			for i, key := range g.Yesterday.Notes {
				if i >= 2 {
					break
				}
				add(f.line(key), render.Gray, 1)
			}
			if len(g.Yesterday.PerDog) == 0 && len(g.Yesterday.Notes) == 0 {
				add(f.line("ui.ledger.nodogs"), render.Gray, 1)
			}
		default:
			week := lastWeek(g)
			add(kv("ui.week.title", map[string]string{"n": itoa(int(week.Week))}), render.Milk, 1)
			add(kv("ui.week.revenue", map[string]string{"n": money(week.Revenue)}), render.Cream, 1)
			add(kv("ui.week.cost", map[string]string{"n": money(week.Cost)}), render.Cream, 1)
			add(kv("ui.week.wages", map[string]string{"n": money(week.Wages)}), render.Cream, 1)
			add(kv("ui.week.event", map[string]string{"n": money(week.EventGold)}), render.Tomato, 1)
			add(kv("ui.week.net", map[string]string{"n": money(week.Net)}), render.Gold, 1)
			add(kv("ui.week.gold", map[string]string{"n": money(week.GoldEnd)}), render.Cream, 1)
			if top := topWeekDog(week); top != nil {
				add(kv("ui.week.top", map[string]string{
					"name": dogName(g, top.DogID), "b": money(top.Board),
				}), render.Latte, 1)
			}
		}
		p.Hint = kv("ui.popup.page", map[string]string{
			"n": itoa(f.page + 1), "m": itoa(pages),
		})
		if pages > 1 {
			popupButtons(f, b, l, [][2]string{
				{"popup.page", "ui.popup.pageKey"}, {"popup.ok", "ui.popup.ok"},
			}, nil)
		} else {
			popupButtons(f, b, l, [][2]string{{"popup.ok", "ui.popup.ok"}}, nil)
		}

	case popNews:
		p.Paper = screens.PaperNews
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
				p.Rows[len(p.Rows)-1].Tag = item.Tag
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
			{"settings.shop", "ui.settings.shop"},
			{"popup.new", "ui.settings.new"},
			{"popup.back", "ui.popup.back"},
		}, nil)

	case popRest: // v2.5（A237）：打烊后安排明天休息，点员工切换
		p.Title = f.line("ui.rest.title")
		p.Hint = f.line("ui.rest.hint")
		rects := screens.PopupRowRects(l, len(g.Dogs))
		for i := range g.Dogs {
			d := &g.Dogs[i]
			state := f.line("ui.rest.on")
			if !d.OnShift {
				state = f.line("ui.rest.off")
			}
			add(kv("ui.rest.row", map[string]string{
				"n": d.Name, "f": itoa(int(d.Fatigue)), "s": state,
			}), render.Cream, 1)
			if i < len(rects) {
				b.plain("rest:"+f.n(i), screens.HitRect(rects[i], l))
			}
		}
		popupButtons(f, b, l, [][2]string{{"popup.ok", "ui.popup.ok"}}, nil)

	case popReview: // v2.5 / S10-B：很好喝 / 一般 / 难喝 + 小费（A214）
		p.Title = f.line("ui.review.title")
		if f.reviewOrder >= 0 && f.reviewOrder < len(g.Today.Timeline) {
			sale := &g.Today.Timeline[f.reviewOrder]
			if f.isPerfectSale(sale) {
				p.Title = f.line("ui.perfect.title")
				d := f.dogByID(sale.DogID)
				breed := ""
				if d != nil {
					breed = string(d.Breed)
				}
				p.Perfect = &screens.PopupPerfect{
					Sprite: "dog_" + breed, Breed: breed,
					DrinkSprite: f.saleDrinkSprite(sale),
					Name:        dogName(g, sale.DogID),
					Caption:     f.line("ui.perfect.caption"),
					Score: kv("ui.perfect.score", map[string]string{
						"d": f.saleDrinkName(sale), "n": itoa(int(sale.CoffeeScore)),
					}),
					Tip:   kv("ui.review.tip", map[string]string{"n": money(sale.Tip)}),
					Price: kv("ui.review.price", map[string]string{"n": money(sale.Price)}),
				}
			} else {
				// S10-B / A227：0 完美 / 1 好喝 / 2 普通 / 3 差劲 / 4 糟糕
				add(f.line(sale.FeedbackKey), render.Milk, 1)
				add(kv("ui.review.score", map[string]string{"n": itoa(int(sale.CoffeeScore))}), render.Cream, 1)
				add(kv("ui.review.tip", map[string]string{"n": money(sale.Tip)}), render.Gold, 1)
				add(kv("ui.review.price", map[string]string{"n": money(sale.Price)}), render.Cream, 1)
				if sale.CoffeeGrade <= 1 {
					add(f.line("ui.review.goodHint"), render.Mint, 1)
				} else if sale.CoffeeGrade >= 3 {
					add(f.line("ui.review.badHint"), render.Tomato, 1)
				}
			}
		}
		popupButtons(f, b, l, [][2]string{{"popup.ok", "ui.popup.ok"}}, nil)

	case popSales:
		buildSalesPopup(f, p, b, l, add, kv)

	case popCalendar:
		buildCalendarPopup(f, p, b, l, add, kv)

	case popMenu:
		buildMenuPopup(f, p, b, l, add, kv)

	case popOffer:
		buildOfferPopup(f, p, b, l, add, kv)

	case popTV:
		buildTVPopup(f, p, b, l, add, kv)

	case popRaise:
		buildRaisePopup(f, p, b, l, add, kv)

	case popShop: // v2.5 / S10-B：老王特殊商店（A217）
		p.Title = f.line("ui.shop.title")
		bal := &st.cfg.Balance
		add(kv("ui.shop.reputation", map[string]string{"n": itoa(int(g.Reputation))}), render.Gold, 1)
		add(kv("ui.shop.promo", map[string]string{"n": money(bal.ShopPromoPrice)}), render.Cream, 1)
		price := core.ShopStaffPrice(g, &st.cfg)
		add(kv("ui.shop.staff", map[string]string{
			"a": itoa(int(g.StaffCapLive)), "b": itoa(int(g.StaffCapLive) + 1),
			"n": money(price),
		}), render.Cream, 1)
		add(f.line("ui.shop.hint"), render.Gray, 1)
		// A250：老王名片卡（吉娃娃立绘 + 名字），只占弹窗下方的空白带，不改行与按钮。
		p.Card = &screens.PopupCard{
			Sprite: shopOwnerSprite,
			Name:   f.line("ui.shop.owner"),
			Role:   f.line("ui.shop.ownerRole"),
		}
		popupButtons(f, b, l, [][2]string{
			{"shop.buy:0", "ui.shop.promo"},
			{"shop.buy:1", "ui.shop.staff"},
			{"popup.back", "ui.popup.back"},
		}, []core.Action{
			{Type: core.ActShopBuy, ShopItem: 0},
			{Type: core.ActShopBuy, ShopItem: 1}, {},
		})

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
			// A258：与简历小卡 / 开局招聘弹窗同一种证件照——立绘第 0 帧头部裁切，坐标取 ui.cardPhoto。
			breed := string(c.Dog.Breed)
			p.Photo = &screens.PopupPhoto{
				Sprite: "dog_" + breed, Breed: breed,
				W: l.CardPhoto.W, H: l.CardPhoto.H, SX: l.CardPhoto.X, SY: l.CardPhoto.Y, Crop: true,
			}
			// A233：名片也用可读的饮品列表代替 6 位星级数字串。
			add(f.line("ui.cards.skills"), render.Milk, 1)
			shown := 0
			for i := range c.Dog.Drinks {
				if shown >= 3 {
					break
				}
				di := core.DrinkIndex(c.Dog.Drinks[i])
				add(kv("ui.t0.drink", map[string]string{
					"n": f.drinkName(c.Dog.Drinks[i]), "s": itoa(int(c.Dog.Stars[di])),
				}), render.Latte, 1)
				shown++
			}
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
			{"popup.page", "ui.popup.pageKey"}, {"popup.back", "ui.popup.back"},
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
				// S10-B：去掉人效比，改显示今日剩余制作次数与擅长饮品（A213）。
				add(kv("ui.dog.todayCups", map[string]string{
					"n": itoa(int(core.LiveCupsLeft(g, d.ID, &st.cfg))),
				}), render.Mint, 1)
				add(f.bestDrinkText(d), render.Gold, 1)
				add(kv("ui.dog.complaints", map[string]string{"n": itoa(len(d.ComplaintsLog))}), render.Gray, 1)
			} else if f.page == 1 {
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
				// A233：用「意式浓缩 1 星」的列表代替 6 位星级数字串（最多 3 行）。
				shown := 0
				for i := range d.Drinks {
					if shown >= 3 {
						break
					}
					di := core.DrinkIndex(d.Drinks[i])
					add(kv("ui.t0.drink", map[string]string{
						"n": f.drinkName(d.Drinks[i]), "s": itoa(int(d.Stars[di])),
					}), render.Latte, 1)
					shown++
				}
			} else {
				add(f.line("ui.dog.careerTitle"), render.Milk, 1)
				rows := core.CareerRows(d, &st.cfg)
				for i := range rows {
					if i >= 6 {
						break
					}
					cr := &rows[i]
					add(kv("ui.dog.careerRow", map[string]string{
						"n": f.coffeeName(cr.ID), "c": itoa(int(cr.CareerCups)),
						"a": itoa(int(cr.LevelCups)), "b": itoa(int(cr.NeedCups)),
						"s": itoa(int(cr.Star)),
					}), render.Latte, 1)
				}
				if len(rows) == 0 {
					add(f.line("ui.dog.none"), render.Gray, 1)
				}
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
		if f.popup == popPickOrder {
			// v2.5（A240）：选狗用表格——表头是 6 款饮品简称 + 剩余杯数，
			// 每行是一只狗的饮品星级与今日剩余制作次数；置灰行不可点。
			p.Table = buildPickOrderTable(f, g, l)
			p.Hint = f.line("ui.pickdog.hint")
			rects := screens.PopupTableRowRects(l, len(f.pickIDs))
			for i := range f.pickIDs {
				if i >= len(rects) {
					break
				}
				b.plain("popup.pick:"+f.n(i), screens.HitRect(rects[i], l))
				if i < len(f.pickReasons) && f.pickReasons[i] != "" {
					b.hits[len(b.hits)-1].Disabled = true
					b.hits[len(b.hits)-1].Reason = f.pickReasons[i]
				}
			}
		} else {
			rects := screens.PopupRowRects(l, len(f.pickIDs))
			for i, id := range f.pickIDs {
				col := render.Cream
				line := itoa(i+1) + " " + dogName(g, id)
				if i < len(f.pickReasons) && f.pickReasons[i] != "" {
					col = render.Gray
					line += " " + f.pickReasons[i]
				}
				add(line, col, 1)
				if i < len(rects) {
					b.plain("popup.pick:"+f.n(i), screens.HitRect(rects[i], l))
					if i < len(f.pickReasons) && f.pickReasons[i] != "" {
						b.hits[len(b.hits)-1].Disabled = true
						b.hits[len(b.hits)-1].Reason = f.pickReasons[i]
					}
				}
			}
		}
		popupButtons(f, b, l, [][2]string{{"popup.cancel", "ui.popup.cancel"}}, nil)
	}
	return p, b.hits
}

// buildPickOrderTable 生成选狗表格的列头 / 数据 / 列宽（弹窗内宽 228px）。
// 列：员工、6 款饮品（简称）、余（今日剩余杯数）。
func buildPickOrderTable(f *flowState, g *core.GameState, l screens.Layout) *screens.PopupTable {
	headName := f.line("ui.pickdog.colName")
	headLeft := f.line("ui.pickdog.colLeft")
	// v2.5（A246）：列顺序把当前客人点的饮品放最前，其余按 AllDrinks 顺序。
	pref := f.currentDrink()
	order := make([]int, 0, len(core.AllDrinks))
	for i := range core.AllDrinks {
		if core.AllDrinks[i] == pref {
			order = append(order, i)
		}
	}
	for i := range core.AllDrinks {
		if core.AllDrinks[i] != pref {
			order = append(order, i)
		}
	}
	head := []string{headName}
	for _, idx := range order {
		head = append(head, f.line("drink.short."+string(core.AllDrinks[idx])))
	}
	head = append(head, headLeft)

	rows := make([][]string, 0, len(f.pickIDs))
	disabled := make([]bool, 0, len(f.pickIDs))
	for i, id := range f.pickIDs {
		d := f.dogByID(id)
		if d == nil {
			continue
		}
		row := []string{d.Name}
		for _, k := range order {
			st := int(d.Stars[k])
			if st <= 0 {
				row = append(row, "-")
			} else {
				row = append(row, itoa(st))
			}
		}
		row = append(row, itoa(int(core.LiveCupsLeft(g, id, &st.cfg))))
		rows = append(rows, row)
		disabled = append(disabled, i < len(f.pickReasons) && f.pickReasons[i] != "")
	}

	widths := make([]int, len(head))
	inner := l.Popup.W - 12
	if f.hasFont() {
		// 名字列 = 最宽的名字/表头 + 6；饮品列 = 最宽简称 + 4；余列 = 表头 + 4
		nameW := f.textWidth(headName) + 6
		for i := range f.pickIDs {
			if w := f.textWidth(dogName(g, f.pickIDs[i])); w+6 > nameW {
				nameW = w + 6
			}
		}
		drinkW := 0
		for i := range core.AllDrinks {
			if w := f.textWidth(f.line("drink.short." + string(core.AllDrinks[i]))); w > drinkW {
				drinkW = w
			}
		}
		if drinkW < f.textWidth("0") {
			drinkW = f.textWidth("0")
		}
		leftW := f.textWidth(headLeft) + 4
		if leftW < f.textWidth("0")+4 {
			leftW = f.textWidth("0") + 4
		}
		colW := drinkW + 4
		widths[0] = nameW
		for i := 1; i < len(widths)-1; i++ {
			widths[i] = colW
		}
		widths[len(widths)-1] = leftW
		// 超宽时压缩饮品列，保证不溢出弹窗。
		if total := nameW + 6*colW + leftW; total > inner && len(widths) > 7 {
			over := total - inner
			shrink := (over + 5) / 6
			colW -= shrink
			if colW < drinkW {
				colW = drinkW
			}
			for i := 1; i < len(widths)-1; i++ {
				widths[i] = colW
			}
		}
	} else {
		widths[0] = 40
		for i := 1; i < len(widths)-1; i++ {
			widths[i] = 26
		}
		widths[len(widths)-1] = 16
	}
	return &screens.PopupTable{Head: head, Widths: widths, Rows: rows, Disabled: disabled}
}

// textWidth / hasFont 供 viewmodel 预估表格列宽（字体在 Init 时加载）。
func (f *flowState) hasFont() bool { return st.dbg.Font != nil }

func (f *flowState) textWidth(s string) int {
	if st.dbg.Font == nil {
		return 0
	}
	return st.dbg.Font.Measure(s, 1)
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

// ledgerPages：账本页数——页 0 汇总、页 1 每只狗 / 备注、页 2 周报（周结算当天次日才有）。
func ledgerPages(g *core.GameState) int {
	if len(g.History) > 0 && g.Yesterday.Wages > 0 {
		return 3
	}
	return 2
}

// topWeekDog 返回周报里个人看板最高的一只狗（并列取 DogID 小的）。
func topWeekDog(week core.WeekReport) *core.DogWeek {
	var best *core.DogWeek
	for i := range week.PerDog {
		d := &week.PerDog[i]
		if best == nil || d.Board > best.Board || (d.Board == best.Board && d.DogID < best.DogID) {
			best = d
		}
	}
	return best
}

// lastWeek 返回最近一周的周报（还没结算过时返回占位）。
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
