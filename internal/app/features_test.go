package app

import (
	"strings"
	"testing"

	"wwgame/internal/core"
)

func TestSalesLedgerAppearsAfterAllOrdersHandled(t *testing.T) {
	mustInit(t, nil)
	StartSeed(13)
	clickHitByID(t, "popup.ok")
	if !applyAction(core.Action{Type: core.ActOpenShop}) {
		t.Fatal("openShop 失败")
	}
	for _, h := range st.dbg.View.Hits {
		if h.ID == "auto" {
			t.Fatal("营业界面不应再有一键自动按钮")
		}
	}
	idx := firstOpenOrder(&st.flow.game)
	if idx < len(st.flow.game.Today.Timeline) && len(st.flow.pickIDs) > 0 {
		if !applyAction(core.Action{Type: core.ActServe, OrderIndex: int32(idx), DogID: st.flow.pickIDs[0]}) {
			t.Fatalf("serve 失败：%s", st.flow.lastReason)
		}
		if st.flow.popup != popReview {
			t.Fatalf("serve 后应弹反馈：%s", st.flow.popup)
		}
		clickHitByID(t, "popup.ok")
	}
	for st.flow.orderIndex < len(st.flow.game.Today.Timeline) {
		clickHitByID(t, "nextorder")
	}
	hasSales, hasPick, hasNext := false, false, false
	for _, h := range st.dbg.View.Hits {
		switch h.ID {
		case "salesToday":
			hasSales = true
		case "pickorder":
			hasPick = true
		case "nextorder":
			hasNext = true
		}
	}
	if !hasSales || hasPick || hasNext {
		t.Fatalf("完成后按钮状态不对：sales=%v pick=%v next=%v", hasSales, hasPick, hasNext)
	}
	clickHitByID(t, "salesToday")
	if st.flow.popup != popSales {
		t.Fatalf("应打开今日销售记录：%s", st.flow.popup)
	}
	text := popupText()
	if !strings.Contains(text, "销售记录") {
		t.Errorf("销售记录弹窗标题不对：%s", text)
	}
	if len(st.flow.game.Today.Timeline) > 0 && !strings.Contains(text, "分") {
		t.Errorf("已指派订单应显示分数：%s", text)
	}
	clickHitByID(t, "popup.back")
	if st.flow.popup != "" {
		t.Error("销售记录关闭后应回到营业画面")
	}
}

func TestCalendarPopupShowsPaydayAndDetails(t *testing.T) {
	mustInit(t, nil)
	StartSeed(7)
	clickHitByID(t, "popup.ok")
	clickHitByID(t, "calendar")
	if st.flow.popup != popCalendar {
		t.Fatalf("点日历应打开营业日历：%s", st.flow.popup)
	}
	cal := st.dbg.View.Popup.Calendar
	if cal == nil || cal.Dates[0] != "1" || cal.Selected != 0 || cal.Today != 0 {
		t.Fatalf("日历初始状态不对：%+v", cal)
	}
	// 周五（下标 4）：发薪日，详情显示工资合计与员工周薪。
	clickHitByID(t, "cal.day:4")
	text := popupText()
	for _, want := range []string{"发薪日", "工资合计"} {
		if !strings.Contains(text, want) {
			t.Errorf("发薪日详情缺少 %q：%s", want, text)
		}
	}
	if len(st.flow.game.Dogs) > 0 && !strings.Contains(text, st.flow.game.Dogs[0].Name) {
		t.Errorf("发薪日详情应列出员工：%s", text)
	}
	// 翻到第 4 周第 1 天：情人节 + 摩卡解锁。
	clickHitByID(t, "cal.next")
	clickHitByID(t, "cal.next")
	clickHitByID(t, "cal.next")
	clickHitByID(t, "cal.day:0")
	text = popupText()
	for _, want := range []string{"情人节", "摩卡"} {
		if !strings.Contains(text, want) {
			t.Errorf("第 4 周第 1 天详情缺少 %q：%s", want, text)
		}
	}
	clickHitByID(t, "popup.back")
	if st.flow.popup != "" {
		t.Error("日历关闭后应回到主画面")
	}
}

func findPerfectServe(t *testing.T) (core.Action, bool) {
	t.Helper()
	var out core.Action
	found := false
	for idx := range st.flow.game.Today.Timeline {
		for i := range st.flow.game.Dogs {
			a := core.Action{
				Type: core.ActServe, OrderIndex: int32(idx), DogID: st.flow.game.Dogs[i].ID,
			}
			if !core.CanDo(&st.flow.game, a, &st.cfg).OK() {
				continue
			}
			tmp := st.flow.game.Clone()
			next, r := core.Apply(&tmp, a, &st.cfg)
			if !r.OK() {
				continue
			}
			if float64(next.Today.Timeline[idx].CoffeeScore) > st.cfg.Balance.CoffeePerfectAnimMin {
				return a, true
			}
			if !found {
				out = a
			}
		}
	}
	return out, false
}

func TestPerfectCoffeeReviewAnimationUsesBaristaSprite(t *testing.T) {
	mustInit(t, nil)
	StartSeed(7)
	clickHitByID(t, "popup.ok")
	for i := range st.flow.game.Dogs {
		d := &st.flow.game.Dogs[i]
		for _, dr := range d.Drinks {
			d.Stars[core.DrinkIndex(dr)] = 3
		}
	}
	if !applyAction(core.Action{Type: core.ActOpenShop}) {
		t.Fatal("openShop 失败")
	}
	target, ok := findPerfectServe(t)
	if !ok {
		t.Skip("当前种子没有超过阈值的组合")
	}
	if !applyAction(target) {
		t.Fatalf("serve 失败：%s", st.flow.lastReason)
	}
	if st.flow.popup != popReview || st.dbg.View.Popup == nil || st.dbg.View.Popup.Perfect == nil {
		t.Fatalf("超过 90 分应显示完美动画：popup=%s", st.flow.popup)
	}
	perf := st.dbg.View.Popup.Perfect
	d := st.flow.dogByID(target.DogID)
	if d == nil || perf.Sprite != "dog_"+string(d.Breed) {
		t.Errorf("完美动画应使用咖啡师立绘 %q，实际 %q", "dog_"+string(d.Breed), perf.Sprite)
	}
	if perf.Score == "" || perf.Tip == "" || perf.Price == "" {
		t.Errorf("完美动画应显示分数 / 小费 / 金额：%+v", perf)
	}
	SetViewport(960, 540, 0, 0, 960, 540)
	for i := 0; i < 4; i++ {
		Frame(100)
	}
	if st.dbg.View.Popup == nil || st.dbg.View.Popup.Perfect == nil {
		t.Fatal("完美弹窗不应自动消失")
	}
	if st.dbg.View.Popup.Perfect.Phase == 0 {
		t.Error("完美动画应逐帧切换 Phase")
	}
	if n := testing.AllocsPerRun(30, func() { Frame(16) }); n > 20 {
		t.Errorf("完美动画稳定帧分配 %v 次，B-8 要求 ≤20", n)
	}
}

func TestCardsAndResumeShowIDPhoto(t *testing.T) {
	mustInit(t, nil)
	StartSeed(7)
	clickHitByID(t, "popup.ok")
	g := &st.flow.game
	if len(g.Dogs) == 0 {
		t.Fatal("开局应有狗")
	}
	g.Cards = []core.Card{{Dog: g.Dogs[0], Intent: 100, KeptDay: 1}}
	clickHitByID(t, "cards")
	ph := st.dbg.View.Popup.Photo
	wantSprite := "dog_" + string(g.Dogs[0].Breed) + "_id"
	if ph == nil || ph.Sprite != wantSprite || ph.W != 32 || ph.H != 40 {
		t.Fatalf("名片夹应显示证件照 %q 32×40：%+v", wantSprite, ph)
	}
	clickHitByID(t, "popup.back")
	// 面试简历小卡同样带证件照。
	g.Applicants = []core.Applicant{{Dog: g.Dogs[0]}}
	g.Visitors = []core.Visitor{{
		ID: 9001, Kind: core.VisitorApplicant, Mandatory: true,
		Sprite: "dog:" + string(g.Dogs[0].Breed), LineKey: "visit.applicant",
	}}
	st.flow.screen, st.flow.popup = scrMorning, ""
	st.flow.derived = core.Derive(g, &st.cfg)
	buildView()
	if !st.dbg.View.ShowResume || st.dbg.View.Resume == nil ||
		st.dbg.View.Resume.PhotoSprite != wantSprite {
		t.Fatalf("简历小卡应带证件照 %q：%+v", wantSprite, st.dbg.View.Resume)
	}
}
