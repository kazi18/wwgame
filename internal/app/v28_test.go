package app

import (
	"strings"
	"testing"

	"wwgame/internal/core"
)

func v28Visitor(t *testing.T, kind, lineKey string, options []string) core.Visitor {
	t.Helper()
	g := &st.flow.game
	if len(g.Dogs) == 0 {
		t.Fatal("没有员工")
	}
	d := &g.Dogs[0]
	v := core.Visitor{
		ID: g.NextVisitorID + 900, Kind: kind, Mandatory: true,
		Sprite: "dog:" + string(d.Breed), LineKey: lineKey,
		DogID: d.ID, Options: options,
		Vars: map[string]string{"name": d.Name},
	}
	g.NextVisitorID++
	g.Visitors = []core.Visitor{v}
	st.flow.screen, st.flow.popup, st.flow.visitorIndex = scrMorning, "", 0
	st.flow.derived = core.Derive(g, &st.cfg)
	buildView()
	return v
}

func TestV28RaisePopupFourOptions(t *testing.T) {
	openV27(t)
	g := &st.flow.game
	d := &g.Dogs[0]
	before := d.ContractWage
	v28Visitor(t, core.VisitorRaise, core.LineRaise,
		[]string{core.OptRaiseAccept, core.OptRaiseRefuse})
	clickHitByID(t, "opt:0")
	if st.flow.popup != popRaise {
		t.Fatalf("点同意应打开涨薪方案：%s", st.flow.popup)
	}
	for _, p := range []string{"5", "10", "20", "30"} {
		found := false
		for _, h := range st.dbg.View.PopupHits {
			if h.ID == "raise.opt:"+p {
				found = true
			}
		}
		if !found {
			t.Errorf("涨薪弹窗缺少 %s%% 按钮", p)
		}
	}
	text := popupText()
	if !strings.Contains(text, "涨薪方案") || !strings.Contains(text, "合同周薪") {
		t.Errorf("涨薪弹窗内容不对：%s", text)
	}
	clickHitByID(t, "raise.opt:30")
	if st.flow.popup != "" || len(st.flow.game.Visitors) != 0 {
		t.Fatalf("选 30%% 后应答复访客并关闭弹窗：%s", st.flow.popup)
	}
	if st.flow.game.Dogs[0].ContractWage != before*1.3 {
		t.Errorf("30%% 涨幅：%v -> %v", before, st.flow.game.Dogs[0].ContractWage)
	}
	if st.flow.game.Dogs[0].Loyalty != 100 {
		t.Errorf("30%% 应 +50 忠诚（夹到 100）：%d", st.flow.game.Dogs[0].Loyalty)
	}
}

func TestV28PoachAcceptRefuseLabelsAndHoverPenalty(t *testing.T) {
	openV27(t)
	if got := st.cfg.Lines[core.OptPoachFarewell]; got != "接受" {
		t.Errorf("放走按钮应写「接受」：%q", got)
	}
	if got := st.cfg.Lines[core.OptPoachRetain]; got != "拒绝" {
		t.Errorf("挽留按钮应写「拒绝」：%q", got)
	}
	if got := st.cfg.Lines[core.OptTopRelease]; got != "接受" {
		t.Errorf("销冠放走按钮应写「接受」：%q", got)
	}
	d := st.flow.game.Dogs[0]
	v28Visitor(t, core.VisitorPoach, core.LinePoach,
		[]string{core.OptPoachRetain, core.OptPoachFarewell})
	var tip string
	var cx, cy int
	for _, h := range st.dbg.View.Hits {
		if h.ID == "opt:1" {
			tip, cx, cy = h.Tooltip, h.R.X+h.R.W/2, h.R.Y+h.R.H/2
		}
	}
	want := money(d.ContractWage * st.cfg.Balance.PoachPenaltyWeeks)
	if !strings.Contains(tip, "获得") || !strings.Contains(tip, want) {
		t.Fatalf("接受按钮悬停提示应显示违约金 %s：%q", want, tip)
	}
	SetViewport(1440, 810, 0, 0, 1440, 810)
	px := vp.x + int32(cx)*vp.scale
	py := vp.y + int32(cy)*vp.scale
	Pointer(pointerMove, px, py)
	if st.dbg.View.Tooltip != tip {
		t.Errorf("悬停后 ViewModel 应带上提示：%q", st.dbg.View.Tooltip)
	}
	Pointer(pointerUp, px, py)
	if st.dbg.View.Tooltip != "" {
		t.Error("抬起后提示应消失")
	}
	// 点击「接受」：狗离开、店收到违约金。
	gold := st.flow.game.Gold
	Pointer(pointerDown, px, py)
	Pointer(pointerUp, px, py)
	if len(st.flow.game.Dogs) != 0 {
		t.Error("接受跳槽后狗应离开")
	}
	if st.flow.game.Gold != gold+d.ContractWage*st.cfg.Balance.PoachPenaltyWeeks {
		t.Errorf("违约金未到账：%v", st.flow.game.Gold)
	}
}

func TestV28EmployeeCareerPage(t *testing.T) {
	openV27(t)
	if len(st.flow.game.Dogs[0].Career) == 0 {
		t.Fatal("开局应初始化生涯记录")
	}
	clickHitByID(t, "dog:0")
	clickHitByID(t, "popup.page")
	clickHitByID(t, "popup.page")
	if st.flow.page != 2 {
		t.Fatalf("员工详情应有第 3 页：%d", st.flow.page)
	}
	text := popupText()
	if !strings.Contains(text, "咖啡成长") || !strings.Contains(text, "杯") {
		t.Errorf("第 3 页应显示生涯杯数：%s", text)
	}
}
