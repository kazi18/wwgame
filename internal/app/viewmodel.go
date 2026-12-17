package app

// S7 ViewModel 构造（ASSUMPTIONS A146、A147）：只在 Init / 读档 / Apply / UI 操作时调用，
// 把 core.GameState + core.Derive + core.CanDo + Lines 变成一帧只读的 screens.View。
// Frame 不调用本文件，保证每帧 0 堆分配（B-8）。

import (
	"strconv"
	"strings"

	"wwgame/internal/app/screens"
	"wwgame/internal/core"
	"wwgame/internal/render"
)

type viewBuilder struct {
	v    *screens.View
	hits []screens.Hit
}

func (b *viewBuilder) hit(id, label string, r screens.Rect, a core.Action) {
	h := screens.Hit{ID: id, R: r, Label: label, Draw: true}
	if a.Type != "" && st.flow.hasGame {
		if reason := core.CanDo(&st.flow.game, a, &st.cfg); !reason.OK() {
			h.Disabled, h.Reason = true, st.flow.reasonText(reason)
		}
	}
	b.hits = append(b.hits, h)
}

func (b *viewBuilder) plain(id string, r screens.Rect) {
	b.hits = append(b.hits, screens.Hit{ID: id, R: r})
}

// hidden 是不画按钮、但仍由 CanDo 判定可用性的命中区（员工名字切换排班）。
func (b *viewBuilder) hidden(id string, r screens.Rect, a core.Action) {
	b.hit(id, "", r, a)
	b.hits[len(b.hits)-1].Draw = false
}

// money 取整 + 千分位（5.8：数字格式化在 app 层）。
func money(v float64) string {
	neg := v < 0
	if neg {
		v = -v
	}
	s := strconv.Itoa(int(v))
	if len(s) > 3 {
		var out strings.Builder
		first := len(s) % 3
		if first == 0 {
			first = 3
		}
		out.WriteString(s[:first])
		for i := first; i < len(s); i += 3 {
			out.WriteByte(',')
			out.WriteString(s[i : i+3])
		}
		s = out.String()
	}
	if neg {
		return "-" + s
	}
	return s
}

func (f *flowState) fmtKey(key string, kv map[string]string) string {
	return screens.Format(f.line(key), kv)
}

// newsTitle 把 NewsItem.ID 映射到 lines.json 的标题键。
func (f *flowState) newsTitle(id string) string {
	// v2.5 / S10-B：次日晨报的好评 / 差评是追加的 NewsItem，不进 events.json（A215）。
	if id == core.GoodReviewNewsID {
		return f.line("evt.good_review.title")
	}
	if id == core.BadReviewNewsID {
		return f.line("evt.bad_review.title")
	}
	for i := range st.cfg.News {
		if st.cfg.News[i].ID == id {
			return f.line(st.cfg.News[i].TitleKey)
		}
	}
	for i := range st.cfg.Events {
		if st.cfg.Events[i].ID == id {
			return f.line(st.cfg.Events[i].TitleKey)
		}
	}
	return f.line("ui.news.item")
}

func starsOf(d *core.Dog) []int {
	out := make([]int, 0, core.DrinkCount)
	for i := 0; i < core.DrinkCount; i++ {
		out = append(out, int(d.Stars[i]))
	}
	return out
}

func (f *flowState) currentVisitor() (core.Visitor, bool) {
	wantEvening := f.screen == scrEvening
	i := 0
	for _, v := range f.game.Visitors {
		if v.Evening != wantEvening {
			continue
		}
		if i == f.visitorIndex {
			return v, true
		}
		i++
	}
	return core.Visitor{}, false
}

func (f *flowState) weekdayName() string {
	d := (f.game.Day-1)%st.cfg.Balance.DaysPerWeek + 1
	return f.line("ui.weekday." + f.n(int(d)))
}

func (f *flowState) visitorLabel(v core.Visitor) string {
	if v.Kind == core.VisitorApplicant && len(f.game.Applicants) > 0 {
		return f.fmtKey("ui.dialog.name", map[string]string{"n": f.game.Applicants[0].Dog.Name})
	}
	key := "ui.visitor." + v.Kind
	if f.line(key) == "" {
		key = "ui.visitor.default"
	}
	return f.line(key)
}

func (f *flowState) dialogText(v core.Visitor, has bool) string {
	if !has {
		return f.line("ui.dialog.idle")
	}
	vars := v.Vars
	if vars == nil {
		vars = map[string]string{}
	}
	return screens.Format(f.line(v.LineKey), vars)
}

// buildView 构造并缓存一帧的 ViewModel。
func buildView() {
	f := &st.flow
	l := st.dbg.Layout
	st.dbg.Grain = st.ui.Grain // S8：正式流程按存档开关叠加质感（A181）
	v := &screens.View{
		Screen: f.screen, TypeChars: f.typeChars,
		VisitorFrame: f.visitorFrame, CloseStep: f.closeStep,
		Tooltip: st.hoverText, TooltipX: st.hoverX, TooltipY: st.hoverY,
	}
	b := &viewBuilder{v: v}

	if !f.hasGame {
		buildTitleView(f, b, l)
		st.dbg.View = v
		f.view = v
		return
	}
	if f.screen == scrEnded {
		buildEndingView(f, v, b, l)
		st.dbg.View = v
		f.view = v
		return
	}
	g := &f.game
	v.TopWeek = f.fmtKey("ui.top.week", map[string]string{
		"w": f.n(int(g.Week)), "d": f.weekdayName(), "n": f.n(int(g.Day)),
	})
	v.TopPhase = f.line("ui.phase." + f.screen)
	// v2.4 / S8-b：正式流程在发薪日（周五）的顶栏提示。
	if g.Day%st.cfg.Balance.DaysPerWeek == st.cfg.Balance.PaydayWeekday {
		v.TopPhase += " " + f.line("ui.payday")
	}
	v.TVHeadline = f.tvHeadline()
	v.TopGold = f.fmtKey("ui.top.gold", map[string]string{"n": money(g.Gold)})
	v.GoldText = v.TopGold
	v.GoldSteps = goldSteps(f, g.Gold) // #6：金币变化时预格式化滚动文本
	staffCap := int(st.cfg.Balance.StaffCap)
	if st.cfg.Balance.ReputationEnabled && g.StaffCapLive > 0 {
		staffCap = int(g.StaffCapLive) // v2.5 / S10-B：老王商店的扩编阶梯上限
	}
	v.StaffTitle = f.fmtKey("ui.staff.title", map[string]string{
		"n": f.n(len(g.Dogs)), "m": f.n(staffCap),
	})
	v.TodayTitle = f.line("ui.today.title")
	v.CardsText = f.fmtKey("ui.action.cards", map[string]string{
		"n": f.n(len(g.Cards)), "m": f.n(int(st.cfg.Balance.CardCap)),
	})

	// 员工列表
	for _, d := range g.Dogs {
		status, col := f.line("ui.staff.rest"), render.Gray
		if d.OnLeave || d.Investigating {
			status, col = f.line("ui.staff.leave"), render.Tomato
		} else if d.OnShift {
			status, col = f.line("ui.staff.on"), render.DarkMint
		}
		v.Staff = append(v.Staff, screens.ViewStaff{
			Name: d.Name, Status: status, Breed: string(d.Breed),
			Mood: int(d.Mood), Fatigue: int(d.Fatigue), StatusColor: col, Stars: starsOf(&d),
		})
	}

	// 今日事项
	for i, item := range g.Newspaper {
		if i >= 3 {
			break
		}
		v.News = append(v.News, screens.ViewNews{Tag: item.Tag, Text: f.newsTitle(item.ID)})
	}
	visitors := 0
	for _, x := range g.Visitors {
		if x.Evening == (f.screen == scrEvening) {
			visitors++
		}
	}
	v.VisitorsText = f.fmtKey("ui.today.visitors", map[string]string{
		"n": f.n(visitors), "m": f.n(int(st.cfg.UI.MaxVisitors)),
	})

	// 当前访客 / 打字机 / 简历小卡
	cur, has := f.currentVisitor()
	v.DialogName = f.visitorLabel(cur)
	v.DialogText = f.dialogText(cur, has)
	if has {
		v.TypeChars = f.typeChars
	} else {
		v.TypeChars = -1 // 没有访客时闲话直接全文
	}
	if has {
		v.ShowVisitor = true
		if breed, ok := strings.CutPrefix(cur.Sprite, core.SpriteDogPrefix); ok {
			v.VisitorBreed, v.VisitorSprite = breed, "dog_"+breed
		} else {
			v.VisitorBreed, v.VisitorSprite = "npc", "dog_npc"
			if id, ok := strings.CutPrefix(cur.Sprite, "npc_"); ok {
				v.VisitorSprite = cur.Sprite
				v.VisitorMark = f.line("ui.npc." + id)
			}
		}
		v.VisitorX = l.VisitorCounterX
		if f.visitorPhase == vpWalkIn || f.visitorPhase == vpWalkOut {
			v.VisitorX = l.VisitorDoorX
		}
		v.DialogTell = cur.Tell
		if cur.Kind == core.VisitorApplicant && len(g.Applicants) > 0 && len(f.derived.Applicants) > 0 {
			a := &g.Applicants[0].Dog
			v.ShowResume = true
			v.Resume = &screens.ViewResume{
				Breed: f.line(breedKey(a.Breed)), Trait: f.line(shownKey(a.Shown)),
				Wage: f.fmtKey("ui.resume.wage", map[string]string{"n": money(f.derived.Applicants[0].ExpectedWage)}),
				// A258：证件照改为裁这张立绘第 0 帧的头部，与柜台前的狗是同一张脸。
				PhotoSprite: "dog_" + string(a.Breed),
				Stars:       starsOf(a),
				Skills:      f.resumeSkills(a, f.currentDrink()),
			}
		}
	}
	v.Evening = f.screen == scrEvening
	if f.screen == scrOpen {
		buildOrderView(f, v)
		// #5 上一单的出品飘字（serve 后游标已推进到下一单）
		if prev := f.orderIndex - 1; prev >= 0 && prev < len(g.Today.Timeline) {
			sale := &g.Today.Timeline[prev]
			if sale.Assigned {
				v.FloatShow = !f.floatDone
				v.FloatText = f.fmtKey("ui.open.float", map[string]string{"n": money(sale.Price)})
				v.FloatColor = render.Gold
				if sale.PayMul > 0 && sale.PayMul < 1 {
					v.FloatColor = render.Tomato
				}
			}
		}
	}

	// 命中区 / 按钮
	buildMainHits(f, b, l, v, cur, has)
	v.Hits = b.hits

	if f.popup != "" {
		pb := &viewBuilder{v: v}
		v.Popup, v.PopupHits = buildPopup(f, pb, l)
	}
	st.dbg.View = v
	f.view = v
}

// goldSteps 在 buildView 里预格式化金币滚动的中间文本；金币不变时返回 nil（不滚动）。
func goldSteps(f *flowState, to float64) []string {
	from := f.goldShown
	f.goldShown = to
	if from == 0 || from == to {
		return nil
	}
	f.goldMs = 0
	n := st.dbg.Layout.Anim.GoldSteps
	if n <= 0 {
		n = 6
	}
	out := make([]string, 0, n)
	for i := 1; i <= n; i++ {
		out = append(out, f.fmtKey("ui.top.gold", map[string]string{
			"n": money(from + (to-from)*float64(i)/float64(n)),
		}))
	}
	return out
}

func breedKey(b core.Breed) string { return "breed." + string(b) }

// resumeSkills 生成简历小卡的「饮品 星级」行（A242 / A246）：
// 有当前订单饮品时把它排在第一行（优先展示客人要的技能），其余按 Drinks 原顺序。
func (f *flowState) resumeSkills(d *core.Dog, pref core.Drink) []string {
	out := make([]string, 0, 4)
	add := func(drink core.Drink) {
		di := core.DrinkIndex(drink)
		out = append(out, f.fmtKey("ui.t0.drink", map[string]string{
			"n": f.drinkName(drink), "s": f.n(int(d.Stars[di])),
		}))
	}
	if pref != "" {
		for i := range d.Drinks {
			if d.Drinks[i] == pref {
				add(pref)
				break
			}
		}
	}
	for i := range d.Drinks {
		if d.Drinks[i] == pref {
			continue
		}
		if len(out) >= 4 {
			break
		}
		add(d.Drinks[i])
	}
	return out
}

// currentDrink 是营业阶段当前订单要做的饮品；没有订单时返回空。
func (f *flowState) currentDrink() core.Drink {
	if f.screen != scrOpen || f.orderIndex < 0 || f.orderIndex >= len(f.game.Today.Timeline) {
		return ""
	}
	s := &f.game.Today.Timeline[f.orderIndex]
	if s.Lost != "" {
		return ""
	}
	return s.Drink
}

func shownKey(s core.Shown) string {
	if s == core.ShownRefined || s == core.ShownShrewd {
		return "shown." + string(s)
	}
	return "trait." + string(s)
}

// buildMainHits 生成主画面的按钮与命中区；按钮可否点击与原因全部来自 CanDo。
func buildMainHits(f *flowState, b *viewBuilder, l screens.Layout, v *screens.View, cur core.Visitor, has bool) {
	b.plain("gear", screens.HitRect(screens.GearRect(l), l))
	icons := screens.StaffIconRects(l, len(v.Staff))
	for i := range v.Staff {
		// v2.5（A237）：员工行只保留点头像打开详情；去掉点击「上班」随意切休息，
		// 改由打烊后的休息弹窗决定第二天谁休息。
		b.plain("dog:"+f.n(i), screens.HitRect(icons[i], l))
	}
	newsRects := screens.NewsRowRects(l, len(v.News))
	for i := range v.News {
		b.plain("news:"+f.n(i), screens.HitRect(newsRects[i], l))
	}
	b.plain("dialog", screens.Rect{
		X: l.Dialog.X, Y: l.Dialog.Y + 2,
		W: l.Dialog.W, H: l.Dialog.H - l.MinHit - 8,
	})

	cardsR, bookR := screens.ActionSmallRects(l)
	b.hit("cards", v.CardsText, cardsR, core.Action{})
	b.hit("book", f.line("ui.action.handbook"), bookR, core.Action{})
	b.hit("calendar", f.line("ui.calendar.button"), screens.CalendarButtonRect(l), core.Action{})
	b.hit("menu", f.line("ui.menu.button"), screens.MenuButtonRect(l), core.Action{})
	b.plain("tv", screens.TVRect(l))

	switch f.screen {
	case scrMorning:
		main := screens.ActionMainRect(l)
		h := b.hitReason("open", f.line("ui.action.open"), main,
			core.Action{Type: core.ActOpenShop})
		v.MainReason = h
	case scrEvening:
		main := screens.ActionMainRect(l)
		h := b.hitReason("next", f.line("ui.action.next"), main,
			core.Action{Type: core.ActNextDay})
		v.MainReason = h
	case scrOpen:
		// 营业主玩法：未完成时「指定员工 / 下一单」+「打烊」；
		// 当天客人全部处理完后隐藏前两个按钮，改为整行的「查看账本」+「打烊」。
		finishR := screens.OrderBottomRect(l)
		b.hit("finish", f.line("ui.order.finish"), finishR, core.Action{})
		if v.OrderDone {
			b.hit("salesToday", f.line("ui.order.sales"), screens.OrderLedgerRect(l), core.Action{})
		} else {
			left, right := screens.OrderTopRects(l)
			b.hit("pickorder", f.line("ui.order.pick"), left, core.Action{})
			b.hit("nextorder", f.line("ui.order.next"), right, core.Action{})
			if v.OrderPickDisabled {
				for i := range b.hits {
					if b.hits[i].ID == "pickorder" {
						b.hits[i].Disabled = true
						b.hits[i].Reason = v.OrderPickReason
					}
				}
			}
		}
	}

	// 对话框选项 / 面试固定三按钮 / needDog 选狗
	if has {
		if cur.Kind == core.VisitorApplicant && len(f.game.Applicants) > 0 {
			dogID := f.game.Applicants[0].Dog.ID
			rects := screens.DialogOptionRects(l, 4)
			keys := [4]string{"opt.hire", "opt.keep_card", "opt.reject", "opt.report"}
			acts := [4]core.ActionType{core.ActHire, core.ActKeepCard, core.ActRejectApplicant, core.ActReport}
			for i := 0; i < 4; i++ {
				h := b.hitReason(string(acts[i]), f.line(keys[i]), rects[i],
					core.Action{Type: acts[i], ApplicantDogID: dogID})
				if h != "" && v.DialogReason == "" {
					v.DialogReason = h
				}
			}
		} else {
			n := len(cur.Options)
			if n > l.DialogMaxOptions {
				n = l.DialogMaxOptions
			}
			rects := screens.DialogOptionRects(l, n)
			for i := 0; i < n; i++ {
				opt := cur.Options[i]
				id := "opt:" + f.n(i)
				act := core.Action{Type: core.ActAnswer, VisitorID: cur.ID, Option: opt}
				if optionWantsDog(cur.EventID, opt) {
					// needDog 选项先弹"选一只狗"，CanDo 的 err.need_dog 不应把按钮置灰（A157）。
					id, act = "pick:"+f.n(i), core.Action{}
				}
				b.hit(id, f.line(opt), rects[i], act)
				if opt == core.OptPoachFarewell || opt == core.OptTopRelease {
					b.hits[len(b.hits)-1].Tooltip = f.fmtKey("ui.poach.penalty", map[string]string{
						"n": money(penaltyAmount(f, cur.DogID)),
					})
				}
			}
		}
	}
}

// hitReason 在 hit 之后回传禁用原因（供 5.3 的下方一行显示）。
func (b *viewBuilder) hitReason(id, label string, r screens.Rect, a core.Action) string {
	b.hit(id, label, r, a)
	if len(b.hits) > 0 {
		return b.hits[len(b.hits)-1].Reason
	}
	return ""
}

// optionWantsDog 查事件配置里的 needDog（A157）。
func optionWantsDog(eventID, option string) bool {
	for i := range st.cfg.Events {
		e := &st.cfg.Events[i]
		if e.ID != eventID {
			continue
		}
		for j := range e.Options {
			if e.Options[j].LabelKey == option && e.Options[j].NeedDog {
				return true
			}
		}
	}
	return false
}
