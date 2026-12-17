package app

// S10-B 的 app 层回归：反馈弹窗 / 小费 / 老王商店 / 选狗属性 / 员工详情。

import (
	"strings"
	"testing"

	"wwgame/internal/app/screens"
	"wwgame/internal/core"
)

func openGame(t *testing.T) {
	t.Helper()
	mustInit(t, nil)
	StartSeed(7)
	clickHitByID(t, "t0.skip")
	if st.flow.popup == popIntro {
		clickHitByID(t, "popup.ok")
	}
}

func TestReviewPopupShowsTipAndGrade(t *testing.T) {
	mustInit(t, nil)
	StartSeed(13)
	clickHitByID(t, "t0.skip")
	clickHitByID(t, "popup.ok")
	if !applyAction(core.Action{Type: core.ActOpenShop}) {
		t.Fatal("openShop 失败")
	}
	idx := firstOpenOrder(&st.flow.game)
	if idx >= len(st.flow.game.Today.Timeline) || len(st.flow.pickIDs) == 0 {
		t.Skip("今天没有可指派的订单")
	}
	if !applyAction(core.Action{
		Type: core.ActServe, OrderIndex: int32(idx), DogID: st.flow.pickIDs[0],
	}) {
		t.Fatalf("serve 失败：%s", st.flow.lastReason)
	}
	if st.flow.popup != popReview {
		t.Fatalf("应弹客人反馈：%s", st.flow.popup)
	}
	text := popupText()
	for _, want := range []string{"小费", "这一单", "好喝程度"} {
		if !strings.Contains(text, want) {
			t.Errorf("反馈弹窗应显示 %s：%s", want, text)
		}
	}
	if st.flow.game.Today.Timeline[idx].Tip == 0 &&
		st.flow.game.Today.Timeline[idx].PayMul == 1 {
		t.Log("这一单恰好无小费（普通客人）")
	}
	clickHitByID(t, "popup.ok")
	if st.flow.popup != "" {
		t.Error("关掉反馈后应回到订单卡")
	}
}

func TestShopPopupAndBuy(t *testing.T) {
	openGame(t)
	clickHitByID(t, "gear")
	if st.flow.popup != popSettings {
		t.Fatalf("齿轮应打开设置：%s", st.flow.popup)
	}
	clickHitByID(t, "settings.shop")
	if st.flow.popup != popShop {
		t.Fatalf("应打开老王商店：%s", st.flow.popup)
	}
	text := popupText()
	for _, want := range []string{"声望", "宣传", "扩编"} {
		if !strings.Contains(text, want) {
			t.Errorf("商店应显示 %s：%s", want, text)
		}
	}
	if !strings.Contains(text, "扩编 4→5") {
		t.Errorf("商店应显示当前扩编阶梯：%s", text)
	}
	// A250：弹窗带老王名片卡（名字 + 身份），且名片不进入任何按钮的命中区。
	v := st.dbg.View
	card := v.Popup.Card
	if card == nil || card.Sprite != shopOwnerSprite {
		t.Fatalf("商店应带老王名片卡：%+v", card)
	}
	for _, want := range []string{card.Name, card.Role, "吉娃娃"} {
		if !strings.Contains(text, want) {
			t.Errorf("商店名片应显示 %s：%s", want, text)
		}
	}
	if cardR, _, _, ok := screens.PopupCardRects(st.dbg.Layout, st.dbg.Layout.Popup, len(v.Popup.Rows)); !ok {
		t.Error("商店弹窗应放得下名片卡")
	} else {
		for _, h := range v.PopupHits {
			if hr := screens.HitRect(h.R, st.dbg.Layout); cardR.Y+cardR.H > hr.Y {
				t.Errorf("名片卡底 %d 进入按钮 %s 的命中区（顶 %d）", cardR.Y+cardR.H, h.ID, hr.Y)
			}
		}
	}
	gold := st.flow.game.Gold
	clickHitByID(t, "shop.buy:0")
	if st.flow.game.Gold >= gold || len(st.flow.game.Effects) == 0 {
		t.Errorf("购买宣传应扣金币并给次日客流：gold %.2f effects %d",
			st.flow.game.Gold, len(st.flow.game.Effects))
	}
	if st.flow.popup != popShop {
		t.Error("购买后商店应保持打开")
	}
}

func TestPickOrderAndDogDetailShowAttributes(t *testing.T) {
	openGame(t)
	clickHitByID(t, "dog:0")
	if !strings.Contains(popupText(), "擅长") || strings.Contains(popupText(), "人效比") {
		t.Errorf("员工详情应显示擅长饮品、去掉人效比：%s", popupText())
	}
	if !strings.Contains(popupText(), "今日还可做") {
		t.Errorf("员工详情应显示今日剩余次数：%s", popupText())
	}
	clickHitByID(t, "popup.back")
	if !applyAction(core.Action{Type: core.ActOpenShop}) {
		t.Fatal("openShop 失败")
	}
	clickHitByID(t, "pickorder")
	if st.flow.popup != popPickOrder {
		t.Fatalf("应打开选狗弹窗：%s", st.flow.popup)
	}
	// v2.5（A240）：选狗弹窗是表格——列头含饮品简称与「余」，数据行含名字、星级与剩余杯数。
	text := popupText()
	for _, want := range []string{"浓缩", "美式", "拿铁", "余", "员工"} {
		if !strings.Contains(text, want) {
			t.Errorf("选狗表格应包含 %s：%s", want, text)
		}
	}
	tbl := st.dbg.View.Popup.Table
	if tbl == nil || len(tbl.Head) != 8 || len(tbl.Rows) != len(st.flow.pickIDs) {
		t.Fatalf("选狗表格列数 / 行数不对：head=%v rows=%d pickIDs=%d",
			tblHead(tbl), len(tblRows(tbl)), len(st.flow.pickIDs))
	}
	for i, row := range tbl.Rows {
		if len(row) != 8 {
			t.Errorf("第 %d 行应有 8 列：%v", i, row)
		}
		if row[0] == "" || row[7] == "" {
			t.Errorf("第 %d 行缺名字或剩余杯数：%v", i, row)
		}
	}
}

func tblHead(t *screens.PopupTable) []string {
	if t == nil {
		return nil
	}
	return t.Head
}

func tblRows(t *screens.PopupTable) [][]string {
	if t == nil {
		return nil
	}
	return t.Rows
}
