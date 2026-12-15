package app

// S8-b / v2.4 的 app 层回归：T-0 弹窗与选聘、属性面板两页、正式流程支路开关。

import (
	"strings"
	"testing"
)

func popupText() string {
	v := st.dbg.View
	if v == nil || v.Popup == nil {
		return ""
	}
	var b strings.Builder
	b.WriteString(v.Popup.Title)
	for _, r := range v.Popup.Rows {
		b.WriteString(" ")
		b.WriteString(r.Text)
	}
	return b.String()
}

func TestT0PopupAndHire(t *testing.T) {
	mustInit(t, nil)
	StartSeed(7)
	if st.flow.popup != popT0 {
		t.Fatalf("新局应先弹 T-0 招聘：%s", st.flow.popup)
	}
	v := st.dbg.View
	count := 0
	for _, h := range v.PopupHits {
		if strings.HasPrefix(h.ID, "t0:") {
			count++
		}
	}
	if count != int(st.cfg.Balance.T0CandidateCount) {
		t.Errorf("候选命中区 = %d, want %d", count, st.cfg.Balance.T0CandidateCount)
	}
	text := popupText()
	for _, want := range []string{"周薪", "星级"} {
		if !strings.Contains(text, want) {
			t.Errorf("T-0 弹窗应显示 %s：%s", want, text)
		}
	}
	before := len(st.flow.game.Dogs)
	clickHitByID(t, "t0:0")
	if len(st.flow.game.Dogs) != before+1 || !st.flow.game.T0Done || st.flow.popup != popIntro {
		t.Errorf("选聘后 dogs=%d done=%v popup=%s", len(st.flow.game.Dogs),
			st.flow.game.T0Done, st.flow.popup)
	}
}

func TestT0SkipAndReload(t *testing.T) {
	mustInit(t, nil)
	StartSeed(13)
	clickHitByID(t, "t0.skip")
	if st.flow.popup != popIntro || !st.flow.game.T0Done {
		t.Fatalf("跳过后 popup=%s done=%v", st.flow.popup, st.flow.game.T0Done)
	}
	data := append([]byte(nil), SaveData()...)
	mustInit(t, data)
	if !st.flow.game.T0Done || st.flow.popup == popT0 {
		t.Error("读档不应重复弹 T-0")
	}
}

func TestDogAttributePanel(t *testing.T) {
	mustInit(t, nil)
	StartSeed(7)
	clickHitByID(t, "t0.skip")
	clickHitByID(t, "popup.ok")
	clickHitByID(t, "dog:0")
	if st.flow.popup != popDog {
		t.Fatalf("应打开员工详情：%s", st.flow.popup)
	}
	first := popupText()
	for _, want := range []string{"吸引力", "合同周薪", "忠诚"} {
		if !strings.Contains(first, want) {
			t.Errorf("第 1 页应显示 %s：%s", want, first)
		}
	}
	clickHitByID(t, "popup.page")
	second := popupText()
	for _, want := range []string{"每日上限", "平均星级"} {
		if !strings.Contains(second, want) {
			t.Errorf("第 2 页应显示 %s：%s", want, second)
		}
	}
}

// ② 用户反馈：第 1 天选狗处理第一单后不该"忙不过来"。
func TestFirstDayNoBusyInLiveFlow(t *testing.T) {
	mustInit(t, nil)
	StartSeed(7)
	clickHitByID(t, "t0.skip")
	clickHitByID(t, "popup.ok")
	answerVisitorsByPointer(t, 12)
	clickHitByID(t, "open")
	if st.flow.screen != scrOpen {
		t.Fatalf("应进入营业：%s（%s）", st.flow.screen, st.flow.lastReason)
	}
	if st.flow.game.Today.LostBusy != 0 {
		t.Errorf("正式流程第 1 天不该忙不过来：LostBusy=%d Customers=%d",
			st.flow.game.Today.LostBusy, st.flow.game.Today.Customers)
	}
}

func TestLiveBranchSwitch(t *testing.T) {
	mustInit(t, nil)
	b := &st.cfg.Balance
	if !b.DailyCupsEnabled || b.DailyCupsEnabled != b.LiveDailyCupsEnabled {
		t.Error("正式流程应开启每日杯数上限支路")
	}
	if b.PaydayWeekday != b.LivePaydayWeekday {
		t.Errorf("正式流程发薪日 = %d, want %d", b.PaydayWeekday, b.LivePaydayWeekday)
	}
	StartSeed(7)
	clickHitByID(t, "t0.skip")
	clickHitByID(t, "popup.ok")
	if len(st.flow.derived.Dogs) == 0 || st.flow.derived.Dogs[0].DailyCups <= 0 {
		t.Error("派生值应含每日杯数上限技能特性")
	}
}
