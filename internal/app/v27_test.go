package app

import (
	"strings"
	"testing"

	"wwgame/internal/core"
)

func openV27(t *testing.T) {
	t.Helper()
	mustInit(t, nil)
	StartSeed(7)
	clickHitByID(t, "popup.ok")
	if st.flow.popup == popIntro {
		clickHitByID(t, "popup.ok")
	}
}

func v27Applicant(t *testing.T) uint32 {
	t.Helper()
	g := &st.flow.game
	d := g.Dogs[0]
	d.ID = g.NextDogID
	g.NextDogID++
	d.Name = "面试狗"
	g.Applicants = []core.Applicant{{Dog: d}}
	g.Visitors = []core.Visitor{{
		ID: 9100 + g.NextVisitorID, Kind: core.VisitorApplicant, Mandatory: true,
		Sprite: "dog:" + string(d.Breed), LineKey: core.LineApplicant, DogID: d.ID,
		Options: []string{core.OptHire, core.OptKeepCard, core.OptReject, core.OptReport},
	}}
	g.NextVisitorID++
	st.flow.screen, st.flow.popup = scrMorning, ""
	st.flow.derived = core.Derive(g, &st.cfg)
	buildView()
	return d.ID
}

func TestV27MenuPopupTogglesAndTVNews(t *testing.T) {
	openV27(t)
	if len(st.flow.game.Menu) == 0 || len(st.flow.game.Menu) > int(st.cfg.Balance.MenuCap) {
		t.Fatalf("开局应初始化菜单：%v", st.flow.game.Menu)
	}
	clickHitByID(t, "menu")
	if st.flow.popup != popMenu || st.dbg.View.Popup == nil {
		t.Fatalf("点菜单应打开菜单弹窗：%s", st.flow.popup)
	}
	if len(st.dbg.View.Popup.Rows) == 0 {
		t.Error("菜单弹窗应列出可上架咖啡")
	}
	before := append([]string(nil), st.flow.game.Menu...)
	clickHitByID(t, "menu.row:0")
	after := append([]string(nil), st.flow.game.Menu...)
	if len(before) == len(after) && strings.Join(before, ",") == strings.Join(after, ",") {
		t.Error("点击菜单行应上架或下架一款咖啡")
	}
	clickHitByID(t, "popup.back")
	clickHitByID(t, "tv")
	if st.flow.popup != popTV {
		t.Fatalf("点电视应打开新闻弹窗：%s", st.flow.popup)
	}
	if st.dbg.View.TVHeadline == "" {
		t.Error("大电视应有一行新闻标题")
	}
	if text := popupText(); !strings.Contains(text, "电视") {
		t.Errorf("电视弹窗标题不对：%s", text)
	}
	clickHitByID(t, "popup.back")
}

func TestV27FourInterviewButtonsOfferAndReport(t *testing.T) {
	openV27(t)
	v27Applicant(t)
	ids := map[string]bool{}
	for _, h := range st.dbg.View.Hits {
		ids[h.ID] = true
	}
	for _, want := range []string{"hire", "keepCard", "rejectApplicant", "report"} {
		if !ids[want] {
			t.Errorf("面试对话框应包含按钮 %s", want)
		}
	}
	// 录用改为议价：强制接受后合同工资等于开价。
	st.cfg.Balance.OfferAnchor = 0
	st.cfg.Balance.OfferMinChance = 1
	clickHitByID(t, "hire")
	if st.flow.popup != popOffer {
		t.Fatalf("点录用应打开议价弹窗：%s", st.flow.popup)
	}
	wage := st.flow.offerWage
	clickHitByID(t, "offer.plus")
	if st.flow.offerWage <= wage {
		t.Error("加价按钮应提高开价")
	}
	wage = st.flow.offerWage
	clickHitByID(t, "offer.accept")
	if st.flow.popup != "" || len(st.flow.game.Dogs) != 2 {
		t.Fatalf("接受后应关闭弹窗并入职：popup=%s dogs=%d", st.flow.popup, len(st.flow.game.Dogs))
	}
	if st.flow.game.Dogs[1].ContractWage != wage {
		t.Errorf("合同周薪 = %v，want 开价 %v", st.flow.game.Dogs[1].ContractWage, wage)
	}
	// 报警（假报警）：罚款并答复掉面试者。
	gold := st.flow.game.Gold
	rid := v27Applicant(t)
	_ = rid
	clickHitByID(t, "report")
	if st.flow.game.Gold != gold-st.cfg.Balance.ReportFalseFine {
		t.Errorf("误报应罚款：gold %v -> %v", gold, st.flow.game.Gold)
	}
	if len(st.flow.game.Applicants) != 0 {
		t.Error("报警后面试者应离开")
	}
}

func TestV27TrueReportAwardsBounty(t *testing.T) {
	openV27(t)
	id := v27Applicant(t)
	st.flow.game.Scripted.JailbreakDogID = id
	buildView()
	gold := st.flow.game.Gold
	clickHitByID(t, "report")
	if st.flow.game.Gold != gold+st.cfg.Balance.ReportBounty {
		t.Errorf("真报警应有悬赏：gold %v -> %v", gold, st.flow.game.Gold)
	}
	if st.flow.game.Scripted.JailbreakDogID != 0 {
		t.Error("真报警后越狱链应结束")
	}
}
