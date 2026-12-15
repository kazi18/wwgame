package app

// v2.5：打烊后的休息安排弹窗、员工行不再可点击切班次、疲劳值显示（A237）。

import (
	"strings"
	"testing"

	"wwgame/internal/core"
)

func TestRestPopupAfterFinishDay(t *testing.T) {
	openGame(t)
	if !applyAction(core.Action{Type: core.ActOpenShop}) {
		t.Fatalf("openShop 失败：%s", st.flow.lastReason)
	}
	if !applyAction(core.Action{Type: core.ActFinishDay}) {
		t.Fatalf("finishDay 失败：%s", st.flow.lastReason)
	}
	if st.flow.screen != scrEvening {
		t.Fatalf("应进入打烊：%s", st.flow.screen)
	}
	if st.flow.popup != popRest {
		t.Fatalf("打烊后应弹休息安排：%s", st.flow.popup)
	}
	text := popupText()
	for _, want := range []string{"安排明天休息", "疲劳"} {
		if !strings.Contains(text, want) {
			t.Errorf("休息弹窗应显示 %s：%s", want, text)
		}
	}
	before := st.flow.game.Dogs[0].OnShift
	clickHitByID(t, "rest:0")
	if st.flow.game.Dogs[0].OnShift == before {
		t.Error("点员工应切换明天上班 / 休息")
	}
	clickHitByID(t, "popup.ok")
	if st.flow.popup != "" {
		t.Errorf("确认后应关闭弹窗：%s", st.flow.popup)
	}
}

func TestStaffRowNoShiftSwitchAndShowsFatigue(t *testing.T) {
	openGame(t)
	v := st.dbg.View
	if v == nil || len(v.Staff) == 0 {
		t.Fatal("应有员工行")
	}
	for _, h := range v.Hits {
		if strings.HasPrefix(h.ID, "staff:") {
			t.Errorf("员工行不应再有可点击切班次的命中区：%s", h.ID)
		}
	}
	// 正式流程应开启疲劳支路并显示疲劳值
	if !st.cfg.Balance.FatigueEnabled {
		t.Error("正式流程应开启疲劳支路")
	}
	if v.Staff[0].Fatigue != int(st.flow.game.Dogs[0].Fatigue) {
		t.Errorf("员工行疲劳值 = %d, want %d", v.Staff[0].Fatigue, st.flow.game.Dogs[0].Fatigue)
	}
}
