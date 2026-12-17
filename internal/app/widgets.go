package app

// S7 即时模式输入（spec 5.4、5.9；ASSUMPTIONS A146、A157）：
// 命中表由 buildView 预建，Pointer 只遍历，不分配；弹窗打开时下层不响应点击。

import (
	"strings"

	"wwgame/internal/app/screens"
	"wwgame/internal/core"
)

// hitTest 从后往前遍历（按钮优先于纯命中区）；弹窗打开时只看弹窗按钮。
func hitTest(x, y int) (screens.Hit, bool) {
	v := st.dbg.View
	if v == nil {
		return screens.Hit{}, false
	}
	hits := v.Hits
	if v.Popup != nil {
		hits = v.PopupHits
	}
	l := st.dbg.Layout
	for i := len(hits) - 1; i >= 0; i-- {
		r := screens.HitRect(hits[i].R, l)
		if x >= r.X && x < r.X+r.W && y >= r.Y && y < r.Y+r.H {
			return hits[i], true
		}
	}
	return screens.Hit{}, false
}

// click 处理一次单击；Disabled 的按钮只显示 CanDo 原因，不触发 Apply。
func click(x, y int) {
	h, ok := hitTest(x, y)
	if !ok {
		return
	}
	if h.Disabled {
		st.flow.lastReason = h.Reason
		return
	}
	f := &st.flow
	if f.popup != "" {
		popupClick(h.ID)
		return
	}
	switch hitPrefix(h.ID) {
	case "dialog":
		f.typeChars = -1
		if st.dbg.View != nil {
			st.dbg.View.TypeChars = -1
		}
	case "open":
		applyAction(core.Action{Type: core.ActOpenShop})
	case "next":
		applyAction(core.Action{Type: core.ActNextDay})
	case "finish":
		applyAction(core.Action{Type: core.ActFinishDay})
	case "nextorder":
		f.orderIndex++
		buildView()
	case "pickorder":
		f.popup = popPickOrder
		buildView()
	case "salesToday":
		f.popup, f.page = popSales, 0
		buildView()
	case "calendar":
		f.popup = popCalendar
		dpw := st.cfg.Balance.DaysPerWeek
		if dpw <= 0 {
			dpw = 1
		}
		f.calWeek = f.game.Week
		if f.calWeek < 1 {
			f.calWeek = 1
		}
		f.calSelDay = int((f.game.Day - 1) % dpw)
		buildView()
	case "menu":
		f.popup, f.page = popMenu, 0
		buildView()
	case "tv":
		f.popup = popTV
		buildView()
	case "cards":
		f.popup, f.page = popCards, 0
		buildView()
	case "book":
		f.popup, f.page = popBook, 0
		buildView()
	case "gear":
		f.popup = popSettings
		buildView()
	case "news":
		f.popup = popNews
		buildView()
	case "dog":
		f.dogIndex = atoi(hitArg(h.ID))
		f.popup, f.page = popDog, 0 // 属性面板从第 1 页开始
		buildView()
	case "opt":
		i := atoi(hitArg(h.ID))
		cur, has := f.currentVisitor()
		if has && i < len(cur.Options) {
			if cur.Kind == core.VisitorRaise && cur.Options[i] == core.OptRaiseAccept &&
				st.cfg.Balance.LoyaltyEnabled {
				f.raiseVisitorID, f.popup = cur.ID, popRaise
				buildView()
			} else {
				applyAction(core.Action{Type: core.ActAnswer, VisitorID: cur.ID, Option: cur.Options[i]})
			}
		}
	case "pick":
		i := atoi(hitArg(h.ID))
		cur, has := f.currentVisitor()
		if has && i < len(cur.Options) {
			f.pickAction = core.Action{Type: core.ActAnswer, VisitorID: cur.ID, Option: cur.Options[i]}
			f.pickIDs = shiftableDogIDs(f)
			f.popup = popPickDog
			buildView()
		}
	case "hire":
		if len(f.game.Applicants) > 0 {
			id := f.game.Applicants[0].Dog.ID
			if st.cfg.Balance.MenuEnabled {
				f.initOffer(id)
				f.popup = popOffer
				buildView()
			} else {
				applyAction(core.Action{Type: core.ActHire, ApplicantDogID: id})
			}
		}
	case "report":
		if len(f.game.Applicants) > 0 {
			applyAction(core.Action{Type: core.ActReport, ApplicantDogID: f.game.Applicants[0].Dog.ID})
		}
	case "keepCard", "rejectApplicant":
		if len(f.game.Applicants) > 0 {
			id := f.game.Applicants[0].Dog.ID
			applyAction(core.Action{Type: core.ActionType(h.ID), ApplicantDogID: id})
		}
	case "seed":
		seedClick(hitArg(h.ID))
	case "start":
		startGame(f.seedValue())
	case "again":
		backToTitle()
	}
}

func seedClick(arg string) {
	f := &st.flow
	switch arg {
	case "clear":
		f.digits = ""
	case "rand":
		f.digits = num(int(randomSeed()))
	default:
		if len(f.digits) < 10 && len(arg) == 1 && arg[0] >= '0' && arg[0] <= '9' {
			f.digits += arg
		}
	}
	buildView()
}

// popupClick 处理弹窗按钮；返回后一律重建 ViewModel（输入事件，不在 Frame 里）。
func popupClick(id string) {
	f := &st.flow
	g := &f.game
	// 日历弹窗：点击某一天切换选中日期。
	if strings.HasPrefix(id, "cal.day:") {
		f.calSelDay = atoi(hitArg(id))
		buildView()
		return
	}
	// 涨薪方案弹窗：选择比例或拒绝。
	if strings.HasPrefix(id, "raise.opt:") {
		p := float64(atoi(hitArg(id)))
		if applyAction(core.Action{
			Type: core.ActRaiseChoice, VisitorID: f.raiseVisitorID, RaisePercent: p,
		}) {
			f.popup = ""
			buildView()
		}
		return
	}
	// 菜单弹窗：点击一行上架 / 下架。
	if strings.HasPrefix(id, "menu.row:") {
		i := atoi(hitArg(id))
		all := core.MenuCandidates(g, &st.cfg)
		if i < len(all) {
			applyAction(core.Action{Type: core.ActToggleMenu, CoffeeID: all[i].ID})
		}
		return
	}
	// v2.5：打烊后的休息弹窗里，点某只员工切换"明天休息 / 明天上班"。
	if strings.HasPrefix(id, "rest:") {
		i := atoi(hitArg(id))
		if i < len(f.game.Dogs) {
			d := &f.game.Dogs[i]
			applyAction(core.Action{Type: core.ActSetShift, DogID: d.ID, Flag: !d.OnShift})
		}
		return
	}
	// v2.5 / S10-B：老王商店购买（弹窗内），可否点击由 CanDo 的按钮置灰决定。
	if strings.HasPrefix(id, "shop.buy:") {
		applyAction(core.Action{Type: core.ActShopBuy, ShopItem: int32(atoi(hitArg(id)))})
		return
	}
	// v2.5 / S10-B：T-0 一位一位面试，可翻页回看、可多次录用，点「完成」结束（A233）。
	switch id {
	case "settings.shop":
		f.popup = popShop
	case "t0.hire":
		if f.t0Index < len(g.T0Candidates) {
			id := g.T0Candidates[f.t0Index].ID
			applyAction(core.Action{Type: core.ActT0Hire, DogID: id})
			if f.t0Index >= len(g.T0Candidates) {
				f.t0Index = len(g.T0Candidates) - 1
				if f.t0Index < 0 {
					f.t0Index = 0
				}
			}
			if len(g.T0Candidates) == 0 {
				f.popup = popIntro // 全部录完
			}
			buildView()
			return
		}
	case "t0.prev":
		if f.t0Index > 0 {
			f.t0Index--
		}
		buildView()
		return
	case "t0.next":
		if f.t0Index+1 < len(g.T0Candidates) {
			f.t0Index++
		}
		buildView()
		return
	case "t0.skip":
		f.popup = popIntro
		applyAction(core.Action{Type: core.ActT0Skip})
		return
	case "popup.ok":
		switch f.popup {
		case popLedger:
			st.ui.LedgerSeenDay = g.Day
			if st.ui.NewsSeenDay < g.Day {
				f.popup, f.page = popNews, 0
			} else {
				f.popup = ""
			}
		case popNews:
			st.ui.NewsSeenDay = g.Day
			f.popup = ""
		default:
			f.popup = ""
		}
		st.dirty = true
	case "popup.page":
		f.page++
		if f.popup == popBook && f.page > 1 {
			f.page = 0
		}
		if f.popup == popDog && f.page > 2 {
			f.page = 0
		}
		if f.popup == popLedger && f.page >= ledgerPages(g) {
			f.page = 0
		}
		if f.popup == popSales && f.page >= salesPages(g) {
			f.page = 0
		}
		if f.popup == popMenu && f.page >= f.menuPageCount() {
			f.page = 0
		}
	case "offer.minus", "offer.plus":
		step := st.cfg.Balance.OfferStep
		lo := f.offerExpect * st.cfg.Balance.OfferMinMul
		hi := f.offerExpect * st.cfg.Balance.OfferMaxMul
		if id == "offer.minus" {
			f.offerWage -= step
		} else {
			f.offerWage += step
		}
		if f.offerWage < lo {
			f.offerWage = lo
		}
		if f.offerWage > hi {
			f.offerWage = hi
		}
	case "offer.accept":
		if applyAction(core.Action{
			Type: core.ActOfferWage, ApplicantDogID: f.offerDogID, OfferWage: f.offerWage,
		}) {
			f.popup = ""
		}
	case "raise.refuse":
		if applyAction(core.Action{
			Type: core.ActAnswer, VisitorID: f.raiseVisitorID, Option: core.OptRaiseRefuse,
		}) {
			f.popup = ""
		}
	case "cal.prev":
		if f.calWeek > 1 {
			f.calWeek--
		}
	case "cal.next":
		if f.calWeek < st.cfg.Balance.TotalWeeks {
			f.calWeek++
		}
	case "popup.back":
		f.popup = ""
	case "popup.grain":
		st.ui.Grain = !st.ui.Grain
		st.dirty = true
	case "popup.new":
		f.popup = popNewGame
	case "popup.cancel":
		switch f.popup {
		case popNewGame:
			f.popup = popSettings
		case popDiscard:
			f.popup = popCards
		default:
			f.popup = ""
		}
	case "popup.confirm":
		switch f.popup {
		case popNewGame:
			backToTitle()
			return
		case popDiscard:
			if f.cardIndex < len(g.Cards) {
				id := g.Cards[f.cardIndex].Dog.ID
				f.popup = popCards
				applyAction(core.Action{Type: core.ActDiscardCard, CardDogID: id})
			} else {
				f.popup = popCards
			}
		}
	case "popup.invite":
		if f.page < len(g.Cards) {
			id := g.Cards[f.page].Dog.ID
			f.popup = popCards
			applyAction(core.Action{Type: core.ActInviteCard, CardDogID: id})
		}
	case "popup.discard":
		f.cardIndex, f.popup = f.page, popDiscard
	case "popup.next":
		if len(g.Cards) > 0 {
			f.page = (f.page + 1) % len(g.Cards)
		}
	case "popup.investigate":
		if f.dogIndex < len(g.Dogs) {
			f.popup = ""
			applyAction(core.Action{Type: core.ActInvestigate, DogID: g.Dogs[f.dogIndex].ID})
		}
	case "popup.fire":
		if f.dogIndex < len(g.Dogs) {
			f.popup = ""
			applyAction(core.Action{Type: core.ActFire, DogID: g.Dogs[f.dogIndex].ID, Flag: true})
		}
	}
	if strings.HasPrefix(id, "popup.pick:") {
		i := atoi(hitArg(id))
		if i < len(f.pickIDs) {
			if f.popup == popPickOrder {
				f.popup = ""
				applyAction(core.Action{
					Type: core.ActServe, OrderIndex: int32(f.orderIndex),
					DogID: f.pickIDs[i],
				})
			} else {
				f.pickAction.DogID = f.pickIDs[i]
				f.popup = ""
				applyAction(f.pickAction)
			}
			return
		}
	}
	buildView()
}

// backToTitle 放弃当前进度回到开局页（新游戏 / 再来一局）。
func backToTitle() {
	st.flow = flowState{seed: st.flow.seed, screen: scrTitle}
	st.ui = defaultUI()
	st.dirty = true
	buildView()
}

// shiftableDogIDs 是 needDog 选项的候选：可否点击全部由 core.CanDo 判定（M-5⑩、A157）。
func shiftableDogIDs(f *flowState) []uint32 {
	var out []uint32
	for i := range f.game.Dogs {
		a := f.pickAction
		a.DogID = f.game.Dogs[i].ID
		if core.CanDo(&f.game, a, &st.cfg).OK() {
			out = append(out, a.DogID)
		}
	}
	return out
}

func atoi(s string) int {
	v := 0
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0
		}
		v = v*10 + int(s[i]-'0')
	}
	return v
}
