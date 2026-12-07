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
	// #4 逐单客人：从门口逐帧到柜台，流失单走到一半转身（A187）
	l := st.dbg.Layout
	v.CustomerShow, v.CustomerX, v.CustomerFrame = true, l.VisitorDoorX, 0
	if sale.Lost != "" {
		v.OrderLost = true
		v.CustomerLost = true
		key := "ui.order.lost.noskill"
		if sale.Lost == core.LostBusy {
			key = "ui.order.lost.busy"
		}
		v.OrderDrink = f.line(key)
		return
	}
	v.OrderGuest = f.fmtKey("ui.order.guest", map[string]string{"n": f.guestName(sale.Guest)})
	v.OrderDrink = f.fmtKey("ui.order.drink", map[string]string{"n": f.drinkName(sale.Drink)})
	v.OrderPrice = f.fmtKey("ui.order.price", map[string]string{"n": money(sale.Price)})
	if sale.Assigned {
		v.OrderAssigned = true
		v.OrderFeedback = f.line(sale.FeedbackKey)
		return
	}

	// 选狗候选：逐只问 CanDo，app 不自行判断"会不会做 / 当不当班"（M-5⑩）。
	for i := range f.game.Dogs {
		a := core.Action{
			Type: core.ActServe, OrderIndex: int32(f.orderIndex),
			DogID: f.game.Dogs[i].ID,
		}
		if core.CanDo(&f.game, a, &st.cfg).OK() {
			f.pickIDs = append(f.pickIDs, a.DogID)
		}
	}
	v.OrderPickDisabled = len(f.pickIDs) == 0
	if v.OrderPickDisabled {
		v.OrderPickReason = f.line(core.ErrNoSkill)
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
