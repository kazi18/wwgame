package app

// v2.5（A243）：账本 3 页且每页 ≤8 行（不重叠）、翻页按钮标签、好评晨报插最前。

import (
	"strings"
	"testing"

	"wwgame/internal/core"
)

func TestLedgerPagingNoOverlap(t *testing.T) {
	mustInit(t, nil)
	StartSeed(7)
	clickHitByID(t, "t0.skip")
	clickHitByID(t, "popup.ok")
	st.flow.popup = ""
	st.flow.game = core.AdvanceDay(&st.flow.game, &st.cfg)
	st.flow.derived = core.Derive(&st.flow.game, &st.cfg)
	syncScreen()
	openMorningPopups()
	buildView()
	if st.flow.popup != popLedger {
		t.Fatalf("应弹账本：%s", st.flow.popup)
	}
	v := st.dbg.View
	if v == nil || v.Popup == nil {
		t.Fatal("应有账本弹窗")
	}
	if len(v.Popup.Rows) > 8 {
		t.Errorf("账本第 1 页应 ≤ 8 行，实际 %d", len(v.Popup.Rows))
	}
	for _, r := range v.Popup.Rows {
		if strings.Contains(r.Text, "杯") && strings.Contains(r.Text, "营收") {
			t.Errorf("每只狗的行不应挤在汇总页：%s", r.Text)
		}
	}
	if !strings.Contains(v.Popup.Hint, "1/2") {
		t.Errorf("页码提示 = %q, want 1/2", v.Popup.Hint)
	}
	for _, h := range v.PopupHits {
		if strings.Contains(h.Label, "{n}") {
			t.Errorf("按钮标签未替换参数：%q", h.Label)
		}
	}
	clickHitByID(t, "popup.page")
	if st.flow.page != 1 {
		t.Fatalf("翻页后 page = %d", st.flow.page)
	}
	if v := st.dbg.View; v == nil || v.Popup == nil || len(v.Popup.Rows) > 8 {
		t.Error("账本第 2 页应 ≤ 8 行")
	}
}

func TestLedgerPagesWithWeek(t *testing.T) {
	mustInit(t, nil)
	StartSeed(7)
	clickHitByID(t, "t0.skip")
	clickHitByID(t, "popup.ok")
	st.flow.game.History = []core.WeekReport{{Week: 1}}
	st.flow.game.Yesterday.Wages = 10
	if got := ledgerPages(&st.flow.game); got != 3 {
		t.Errorf("周结算后账本应为 3 页：%d", got)
	}
	st.flow.game.History = nil
	st.flow.game.Yesterday.Wages = 0
	if got := ledgerPages(&st.flow.game); got != 2 {
		t.Errorf("普通日账本应为 2 页：%d", got)
	}
}

func TestGoodReviewNewsFirst(t *testing.T) {
	mustInit(t, nil)
	StartSeed(7)
	clickHitByID(t, "t0.skip")
	clickHitByID(t, "popup.ok")
	st.flow.popup = ""
	st.flow.game.PendingReview = 1 // reviewGood
	st.flow.game = core.AdvanceDay(&st.flow.game, &st.cfg)
	if len(st.flow.game.Newspaper) == 0 || st.flow.game.Newspaper[0].ID != core.GoodReviewNewsID {
		t.Fatalf("好评应在晨报最前：%+v", st.flow.game.Newspaper)
	}
	st.flow.derived = core.Derive(&st.flow.game, &st.cfg)
	st.flow.popup = ""
	syncScreen()
	buildView()
	if len(st.dbg.View.News) == 0 || !strings.Contains(st.dbg.View.News[0].Text, "好评") {
		t.Errorf("今日事项第一条应是好评：%+v", st.dbg.View.News)
	}
}

// v2.5（A246）：简历技能行与选狗表格列序都把当前订单饮品放最前。
func TestResumeSkillsPreferOrderDrink(t *testing.T) {
	mustInit(t, nil)
	StartSeed(7)
	clickHitByID(t, "t0.skip")
	clickHitByID(t, "popup.ok")
	d := &st.flow.game.Dogs[0]
	if len(d.Drinks) < 2 {
		t.Skip("只有一种饮品的狗")
	}
	pref := d.Drinks[len(d.Drinks)-1]
	skills := st.flow.resumeSkills(d, pref)
	if len(skills) == 0 || !strings.HasPrefix(skills[0], st.flow.drinkName(pref)) {
		t.Errorf("优先饮品应排第一行：%v (pref=%s)", skills, st.flow.drinkName(pref))
	}
	base := st.flow.resumeSkills(d, "")
	if len(base) == 0 || !strings.HasPrefix(base[0], st.flow.drinkName(d.Drinks[0])) {
		t.Errorf("无优先时应按原顺序：%v", base)
	}
}

func TestPickOrderTableColumnPriority(t *testing.T) {
	mustInit(t, nil)
	StartSeed(7)
	clickHitByID(t, "t0.skip")
	clickHitByID(t, "popup.ok")
	if !applyAction(core.Action{Type: core.ActOpenShop}) {
		t.Fatal("openShop 失败")
	}
	if st.flow.orderIndex >= len(st.flow.game.Today.Timeline) {
		t.Skip("今天没有订单")
	}
	drink := st.flow.game.Today.Timeline[st.flow.orderIndex].Drink
	clickHitByID(t, "pickorder")
	tbl := st.dbg.View.Popup.Table
	if tbl == nil || len(tbl.Head) < 8 {
		t.Fatal("选狗表格缺失")
	}
	want := st.flow.line("drink.short." + string(drink))
	if tbl.Head[1] != want {
		t.Errorf("第一饮品列应为当前订单饮品 %q，实际 %q", want, tbl.Head[1])
	}
}
