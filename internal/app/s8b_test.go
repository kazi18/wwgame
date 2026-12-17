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
	if t := v.Popup.Table; t != nil {
		for _, h := range t.Head {
			b.WriteString(" ")
			b.WriteString(h)
		}
		for _, row := range t.Rows {
			for _, cell := range row {
				b.WriteString(" ")
				b.WriteString(cell)
			}
		}
	}
	if card := v.Popup.Card; card != nil {
		b.WriteString(" ")
		b.WriteString(card.Name)
		b.WriteString(" ")
		b.WriteString(card.Role)
	}
	if perf := v.Popup.Perfect; perf != nil {
		for _, s := range []string{perf.Name, perf.Caption, perf.Score, perf.Tip, perf.Price} {
			b.WriteString(" ")
			b.WriteString(s)
		}
	}
	if cal := v.Popup.Calendar; cal != nil {
		b.WriteString(" ")
		b.WriteString(cal.Week)
		for _, d := range cal.Dates {
			b.WriteString(" ")
			b.WriteString(d)
		}
	}
	if ph := v.Popup.Photo; ph != nil {
		b.WriteString(" ")
		b.WriteString(ph.Sprite)
	}
	return b.String()
}

func TestT0PopupAndHire(t *testing.T) {
	mustInit(t, nil)
	StartSeed(7)
	if st.flow.popup != popT0 {
		t.Fatalf("新局应先弹 T-0 招聘：%s", st.flow.popup)
	}
	// S10-B：一次只显示一位，有「录用 / 上一位 / 下一位 / 完成」四个按钮。
	v := st.dbg.View
	for _, id := range []string{"t0.hire", "t0.prev", "t0.next", "t0.skip"} {
		found := false
		for _, h := range v.PopupHits {
			if h.ID == id {
				found = true
			}
		}
		if !found {
			t.Errorf("逐位面试弹窗应有按钮 %s", id)
		}
	}
	text := popupText()
	for _, want := range []string{"期望周薪", "意式浓缩", "已录用 0 只", "第 1/3 位"} {
		if !strings.Contains(text, want) {
			t.Errorf("T-0 弹窗应显示 %s：%s", want, text)
		}
	}
	if strings.Contains(text, "星级 ") {
		t.Errorf("不应再出现 6 位星级数字串：%s", text)
	}
	clickHitByID(t, "t0.next") // 看第 2 位
	if st.flow.t0Index != 1 || !strings.Contains(popupText(), "第 2/3 位") {
		t.Errorf("下一位后应显示第 2 位：%s", popupText())
	}
	clickHitByID(t, "t0.prev") // 翻回第 1 位
	if st.flow.t0Index != 0 || !strings.Contains(popupText(), "第 1/3 位") {
		t.Errorf("上一位应能回看第 1 位：%s", popupText())
	}
	before := len(st.flow.game.Dogs)
	clickHitByID(t, "t0.hire") // 录用第 1 位，不结束
	if len(st.flow.game.Dogs) != before+1 || st.flow.popup != popT0 {
		t.Errorf("录用一位后 dogs=%d popup=%s", len(st.flow.game.Dogs), st.flow.popup)
	}
	if !strings.Contains(popupText(), "已录用 1 只") {
		t.Errorf("应显示已录用数量：%s", popupText())
	}
	clickHitByID(t, "t0.hire") // 再录用一位
	if len(st.flow.game.Dogs) != before+2 || st.flow.popup != popT0 {
		t.Errorf("可连续录用：dogs=%d popup=%s", len(st.flow.game.Dogs), st.flow.popup)
	}
	clickHitByID(t, "t0.skip") // 点「完成」结束
	if st.flow.popup != popIntro || !st.flow.game.T0Done {
		t.Errorf("点完成应结束招聘：popup=%s done=%v", st.flow.popup, st.flow.game.T0Done)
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
