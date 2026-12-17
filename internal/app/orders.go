package app

// S7b 逐单指派（spec 3.6.1、5.3、5.4；A149、A164）：
// 订单游标是 UI 状态，不进 GameState、不进存档；按钮可否点击全部由 core.CanDo 判定（铁律 7）。

import (
	"wwgame/internal/app/screens"
	"wwgame/internal/core"
)

// firstOpenOrder 返回第一个还能指派的单（跳过流失单与已 serve 的单）；没有则返回总数。
func firstOpenOrder(g *core.GameState) int {
	for i := range g.Today.Timeline {
		s := &g.Today.Timeline[i]
		if s.Lost == "" && !s.Assigned {
			return i
		}
	}
	return len(g.Today.Timeline)
}

func (f *flowState) drinkName(d core.Drink) string {
	for i := range st.cfg.Drinks {
		if st.cfg.Drinks[i].ID == d {
			return f.line(st.cfg.Drinks[i].NameKey)
		}
	}
	return string(d)
}

func (f *flowState) guestName(id string) string {
	for i := range st.cfg.Guests {
		if st.cfg.Guests[i].ID == id {
			return f.line(st.cfg.Guests[i].NameKey)
		}
	}
	return id
}

// buildOrderView 把当前订单变成一帧只读的绘制数据，并用 CanDo 生成可选狗列表。
func buildOrderView(f *flowState, v *screens.View) {
	tl := f.game.Today.Timeline
	v.OrderTotal = len(tl)
	v.OrderIdx = f.orderIndex
	f.pickIDs = nil
	if f.orderIndex >= len(tl) {
		v.OrderDone = true
		v.OrderTitle = f.line("ui.order.none")
		return
	}
	sale := &tl[f.orderIndex]
	v.OrderTitle = f.fmtKey("ui.order.title", map[string]string{
		"n": f.n(f.orderIndex + 1), "m": f.n(len(tl)),
	})
	// #4：每张订单的顾客外观独立于玩法；同一订单重画时保持不变（A248）。
	v.CustomerShow, v.CustomerX = true, st.dbg.Layout.VisitorDoorX
	v.CustomerSprite, v.CustomerFallback = screens.CustomerSprites(f.game.Seed, f.game.Day, f.orderIndex)
	if sale.Lost != "" {
		v.OrderLost = true
		v.CustomerLost = true
		key := "ui.order.lost.noskill"
		if sale.Lost == core.LostBusy {
			key = "ui.order.lost.busy"
		} else if sale.Lost == core.LostLeft {
			key = "ui.order.leave"
		}
		v.OrderDrink = f.line(key)
		return
	}
	v.OrderGuest = f.fmtKey("ui.order.guest", map[string]string{"n": f.guestName(sale.Guest)})
	v.OrderDrink = f.fmtKey("ui.order.drink", map[string]string{"n": f.saleDrinkName(sale)})
	v.OrderDrinkSprite = f.saleDrinkSprite(sale)
	v.OrderPrice = f.fmtKey("ui.order.price", map[string]string{"n": money(sale.Price)})
	if sale.Assigned {
		v.OrderAssigned = true
		v.OrderFeedback = f.line(sale.FeedbackKey)
		return
	}

	// S10-B：列出全部狗，能否选择 / 置灰原因完全由 CanDo 决定（M-5⑩）。
	// 次数用尽的狗仍显示，但按钮置灰并给出 err.no_cups（A213）。
	f.pickIDs, f.pickReasons = nil, nil
	allDisabled := true
	firstReason := ""
	for i := range f.game.Dogs {
		a := core.Action{
			Type: core.ActServe, OrderIndex: int32(f.orderIndex),
			DogID: f.game.Dogs[i].ID,
		}
		r := core.CanDo(&f.game, a, &st.cfg)
		f.pickIDs = append(f.pickIDs, a.DogID)
		why := ""
		if !r.OK() {
			why = f.line(r.Key)
			if firstReason == "" {
				firstReason = why
			}
		} else {
			allDisabled = false
		}
		f.pickReasons = append(f.pickReasons, why)
	}
	v.OrderPickDisabled = allDisabled
	if allDisabled {
		v.OrderPickReason = firstReason
	} else {
		v.OrderFeedback = f.line("ui.order.hint")
	}
}

// orderDogName 是选狗弹窗里显示的名字。
func (f *flowState) orderDogName(id uint32) string {
	for i := range f.game.Dogs {
		if f.game.Dogs[i].ID == id {
			return f.game.Dogs[i].Name
		}
	}
	return ""
}

// dogByID 供弹窗展示属性；返回 nil 时调用方回退到空文本。
func (f *flowState) dogByID(id uint32) *core.Dog {
	for i := range f.game.Dogs {
		if f.game.Dogs[i].ID == id {
			return &f.game.Dogs[i]
		}
	}
	return nil
}

// bestDrinkText 返回最擅长（星级最高且会做）的饮品名与星级（A213）。
func (f *flowState) bestDrinkText(d *core.Dog) string {
	if d == nil {
		return f.line("ui.dog.none")
	}
	best, star := core.Drink(""), int32(0)
	for i, drink := range core.AllDrinks {
		if d.Stars[i] > star {
			star, best = d.Stars[i], drink
		}
	}
	if best == "" {
		return f.line("ui.dog.none")
	}
	return f.fmtKey("ui.dog.best", map[string]string{
		"n": f.drinkName(best), "s": f.n(int(star)),
	})
}
