package app

// S7 流程单元测试（spec 5.4、4.5；M-3 的自动化部分，ASSUMPTIONS A147–A152）。
// 测试与被测代码同包，直接调用 app 内部流程，不依赖窗口 / Windows 真机。

import (
	"strings"
	"testing"

	"wwgame/internal/core"
)

func TestCanDoReasonText(t *testing.T) {
	mustInit(t, nil)
	StartSeed(3)
	f := &st.flow
	if got := f.reasonText(core.Reason{Key: core.ErrStaffFull}); !strings.Contains(got, "/5") {
		t.Errorf("员工已满原因应带 n/m：%q", got)
	}
	if got := f.reasonText(core.Reason{Key: core.ErrWrongPhase}); got != f.line(core.ErrWrongPhase) {
		t.Errorf("错误原因应来自 lines.json：%q", got)
	}
	if got := f.reasonText(core.Reason{Key: core.ErrVisitorsPending,
		Vars: map[string]string{"n": "2"}}); !strings.Contains(got, "2") {
		t.Errorf("Reason.Vars 的 {n} 未替换：%q", got)
	}
	if f.reasonText(core.Reason{}) != "" {
		t.Error("允许的操作不应有原因文本")
	}
}

func TestApplyDrivesPhaseAndDirty(t *testing.T) {
	mustInit(t, nil)
	StartSeed(5)
	SaveAck()
	if SaveDirty() {
		t.Fatal("SaveAck 后不应 dirty")
	}
	if !applyAction(core.Action{Type: core.ActOpenShop}) || st.flow.screen != scrOpen {
		t.Fatalf("开店后 screen=%s", st.flow.screen)
	}
	if !SaveDirty() {
		t.Error("Apply 成功后应标记待写（4.5）")
	}
	if !applyAction(core.Action{Type: core.ActFinishDay}) || st.flow.screen != scrEvening {
		t.Fatalf("打烊后 screen=%s", st.flow.screen)
	}
	if !applyAction(core.Action{Type: core.ActNextDay}) {
		t.Fatal("nextDay 失败")
	}
	if st.flow.game.Day != 2 || st.flow.screen != scrMorning {
		t.Errorf("第 2 天早晨：day=%d screen=%s", st.flow.game.Day, st.flow.screen)
	}
	if st.flow.popup != popLedger {
		t.Errorf("第 2 天应弹昨日账本，实际 %s", st.flow.popup)
	}
}

func TestMorningPopupsNotRepeatedAfterRead(t *testing.T) {
	mustInit(t, nil)
	StartSeed(9)
	applyAction(core.Action{Type: core.ActOpenShop})
	applyAction(core.Action{Type: core.ActFinishDay})
	applyAction(core.Action{Type: core.ActNextDay})
	if st.flow.popup != popLedger {
		t.Fatalf("第 2 天应弹账本：%s", st.flow.popup)
	}
	popupClick("popup.ok")
	if st.flow.popup != popNews {
		t.Errorf("关账本后应弹晨报：%s", st.flow.popup)
	}
	popupClick("popup.ok")
	if st.flow.popup != "" {
		t.Errorf("关晨报后应回到主画面：%s", st.flow.popup)
	}
	data := append([]byte(nil), SaveData()...)
	mustInit(t, data)
	if st.flow.popup != "" {
		t.Errorf("M-3：读档后账本 / 晨报不应重复弹，实际 %s", st.flow.popup)
	}
	if st.flow.game.Day != 2 || st.flow.screen != scrMorning || !st.flow.hasGame {
		t.Errorf("M-3：读档应回到同一天同一阶段：day=%d screen=%s", st.flow.game.Day, st.flow.screen)
	}
	if st.ui.LedgerSeenDay != 2 || st.ui.NewsSeenDay != 2 {
		t.Errorf("ui.*SeenDay = %d / %d", st.ui.LedgerSeenDay, st.ui.NewsSeenDay)
	}
}

func TestLedgerNumbersFromYesterday(t *testing.T) {
	mustInit(t, nil)
	StartSeed(31)
	answerAllVisitors(false)
	if !applyAction(core.Action{Type: core.ActOpenShop}) {
		t.Fatalf("开店失败：%s", st.flow.lastReason)
	}
	yesterday := st.flow.game.Today
	if yesterday.Revenue <= 0 {
		t.Fatal("第 1 天应有营收，便于核对账本数字")
	}
	applyAction(core.Action{Type: core.ActFinishDay})
	answerAllVisitors(true)
	applyAction(core.Action{Type: core.ActNextDay})
	if st.flow.popup != popLedger || st.dbg.View.Popup == nil {
		t.Fatalf("第 2 天早晨应弹昨日账本：%s", st.flow.popup)
	}
	joined := ""
	for _, r := range st.dbg.View.Popup.Rows {
		joined += r.Text + " "
	}
	for _, want := range []string{money(yesterday.Revenue), money(yesterday.Cost), num(int(yesterday.Customers))} {
		if !strings.Contains(joined, want) {
			t.Errorf("账本缺少昨日数字 %q：%s", want, joined)
		}
	}
}

// 逐单点「下一单」走完与不点，规则结果应相同；走完后隐藏指定员工/下一单并出现查看账本。
func TestNextOrderAndDoneButtons(t *testing.T) {
	run := func(advance bool) uint64 {
		mustInit(t, nil)
		StartSeed(13)
		clickHitByID(t, "popup.ok") // 关掉第 1 天的开业须知
		if !applyAction(core.Action{Type: core.ActOpenShop}) {
			t.Fatal("openShop 失败")
		}
		if advance {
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
				t.Fatalf("处理完客人后应显示查看账本并隐藏前两个按钮：sales=%v pick=%v next=%v",
					hasSales, hasPick, hasNext)
			}
			for _, h := range st.dbg.View.Hits {
				if h.ID == "auto" {
					t.Fatal("营业界面不应再有一键自动按钮")
				}
			}
		}
		if !applyAction(core.Action{Type: core.ActFinishDay}) {
			t.Fatal("finishDay 失败")
		}
		if st.flow.screen != scrEvening {
			t.Fatalf("advance=%v 后 screen=%s", advance, st.flow.screen)
		}
		return core.StateHash(&st.flow.game)
	}
	if run(true) != run(false) {
		t.Error("逐单下一单与不点，规则结果应完全相同")
	}
}

// serve 只改被指派的那一单，并让玩家看到反馈。
func TestServeChangesOnlyAssignedOrder(t *testing.T) {
	mustInit(t, nil)
	StartSeed(13)
	clickHitByID(t, "popup.ok")
	if !applyAction(core.Action{Type: core.ActOpenShop}) {
		t.Fatal("openShop 失败")
	}
	idx := firstOpenOrder(&st.flow.game)
	tl := st.flow.game.Today.Timeline
	if idx >= len(tl) || len(st.flow.pickIDs) == 0 {
		t.Skip("这一天没有可指派的订单 / 候选狗")
	}
	before := core.StateHash(&st.flow.game)
	out := mustApplyServe(t, core.Action{
		Type: core.ActServe, OrderIndex: int32(idx), DogID: st.flow.pickIDs[0],
	})
	if !out.Today.Timeline[idx].Assigned || out.Today.Timeline[idx].FeedbackKey == "" {
		t.Errorf("serve 后应有反馈：%+v", out.Today.Timeline[idx])
	}
	if core.StateHash(&out) == before {
		t.Error("serve 应改变结果")
	}
	if out.Today.Customers != st.flow.game.Today.Customers ||
		out.Today.Cost != st.flow.game.Today.Cost ||
		len(out.Today.Timeline) != len(tl) {
		t.Error("serve 不应改变客流 / 成本 / 订单数")
	}
	if st.dbg.View == nil || st.dbg.View.OrderIdx != idx+1 {
		t.Errorf("订单游标应推进到 %d，实际 %+v", idx+1, st.dbg.View)
	}
}

func mustApplyServe(t *testing.T, a core.Action) core.GameState {
	t.Helper()
	if !applyAction(a) {
		t.Fatalf("serve 被拒绝：%s", st.flow.lastReason)
	}
	return st.flow.game
}

// 用 2.6 的 Host 接口走一遍「指定员工 → 选狗 → 看到反馈 → 打烊」。
func TestServePointerFlow(t *testing.T) {
	mustInit(t, nil)
	SetViewport(1440, 810, 0, 0, 1440, 810)
	Frame(16)
	clickHitByID(t, "start")
	if st.flow.popup == popT0 {
		clickHitByID(t, "t0.skip")
	}
	if st.flow.popup == popIntro {
		clickHitByID(t, "popup.ok")
	}
	answerVisitorsByPointer(t, 12)
	clickHitByID(t, "open")
	if st.flow.screen != scrOpen {
		t.Fatalf("应进入营业：%s", st.flow.screen)
	}
	if len(st.flow.pickIDs) == 0 {
		t.Skip("今天没有可指派的订单")
	}
	clickHitByID(t, "pickorder")
	if st.flow.popup != popPickOrder {
		t.Fatalf("应打开选狗弹窗：%s", st.flow.popup)
	}
	clickHitByID(t, "popup.pick:0")
	// S10-B：指派后先弹客人反馈，点「知道了」再回到订单卡。
	if st.flow.popup != popReview {
		t.Fatalf("选完狗应弹客人反馈：%s", st.flow.popup)
	}
	if !strings.Contains(popupText(), "小费") {
		t.Errorf("反馈弹窗应显示小费：%s", popupText())
	}
	clickHitByID(t, "popup.ok")
	if st.flow.popup != "" {
		t.Fatalf("关掉反馈后弹窗应为空：%s", st.flow.popup)
	}
	if st.dbg.View == nil || st.dbg.View.OrderFeedback == "" {
		t.Error("订单卡应显示客人反馈")
	}
	assigned := false
	for _, sale := range st.flow.game.Today.Timeline {
		if sale.Assigned && sale.FeedbackKey != "" {
			assigned = true
		}
	}
	if !assigned {
		t.Error("时间线里应有一单记录玩家指派与客人反馈")
	}
	clickHitByID(t, "finish")
	if st.flow.screen != scrEvening {
		t.Errorf("点打烊后应进入 evening：%s", st.flow.screen)
	}
}

func TestSeedKeyboardAndStart(t *testing.T) {
	mustInit(t, nil)
	if st.flow.screen != scrTitle {
		t.Fatal("无存档应在开局页")
	}
	seedClick("1")
	seedClick("2")
	seedClick("clear")
	for _, d := range []string{"4", "2"} {
		seedClick(d)
	}
	if st.flow.digits != "42" {
		t.Fatalf("数字键盘 = %q", st.flow.digits)
	}
	click(0, 0) // 画面外，不应改动种子
	startGame(st.flow.seedValue())
	if st.flow.game.Seed != 42 || !st.flow.hasGame || st.flow.screen != scrMorning {
		t.Errorf("开局：seed=%d screen=%s", st.flow.game.Seed, st.flow.screen)
	}
}

func TestNeedDogPickList(t *testing.T) {
	mustInit(t, nil)
	StartSeed(17)
	f := &st.flow
	f.pickAction = core.Action{Type: core.ActAnswer, VisitorID: 1, Option: "opt.let_dog_host"}
	f.pickIDs = shiftableDogIDs(f) // 候选由 CanDo 决定，开局可能没有合法访客
	f.popup = popPickDog
	buildView()
	if st.dbg.View.Popup == nil {
		t.Fatal("选狗弹窗应打开")
	}
	cancel := false
	for _, h := range st.dbg.View.PopupHits {
		if h.ID == "popup.cancel" {
			cancel = true
		}
	}
	if !cancel {
		t.Error("选狗弹窗应能取消")
	}
	// 有候选时每只狗都要有命中区
	f.pickIDs = []uint32{f.game.Dogs[0].ID}
	buildView()
	found := false
	for _, h := range st.dbg.View.PopupHits {
		if strings.HasPrefix(h.ID, "popup.pick:") {
			found = true
		}
	}
	if !found {
		t.Error("选狗弹窗应有每只狗的命中区")
	}
}

func answerAllVisitors(evening bool) {
	for _, v := range append([]core.Visitor(nil), st.flow.game.Visitors...) {
		if v.Evening != evening {
			continue
		}
		if v.Kind == core.VisitorApplicant {
			applyAction(core.Action{Type: core.ActRejectApplicant, ApplicantDogID: v.DogID})
		} else {
			applyAction(core.Action{Type: core.ActAnswer, VisitorID: v.ID, Option: v.DefaultOption})
		}
	}
}

// TestWindowsPointerEndToEnd 用 2.6 的 Host 接口完整模拟 Windows 外壳：
// SetViewport → Frame → Pointer(按下) → SaveData → 重新 Init，验证真机上"点得到、走得通、读得回"。
func TestWindowsPointerEndToEnd(t *testing.T) {
	mustInit(t, nil)
	SetViewport(1440, 810, 0, 0, 1440, 810) // 默认窗口 1440×810，scale = 3
	Frame(16)
	if st.flow.screen != scrTitle {
		t.Fatalf("双击应停在开局页，实际 %s", st.flow.screen)
	}

	clickHitByID(t, "start") // 点开局页「开始」
	if !st.flow.hasGame || st.flow.screen != scrMorning {
		t.Fatalf("点开始后应进入第 1 天早晨：%s", st.flow.screen)
	}
	if SaveData() == nil || !SaveDirty() {
		t.Fatal("开局后应有待写存档")
	}
	if st.flow.popup != popT0 {
		t.Fatalf("第 1 天应先弹 T-0 招聘：%s", st.flow.popup)
	}
	clickHitByID(t, "t0.skip")
	if st.flow.popup != popIntro {
		t.Fatalf("T-0 后应回到开业须知：%s", st.flow.popup)
	}
	clickHitByID(t, "popup.ok")
	if st.flow.popup != "" {
		t.Fatalf("关掉须知后应回到主画面：%s", st.flow.popup)
	}

	answerVisitorsByPointer(t, 12)
	clickHitByID(t, "open")
	if st.flow.screen != scrOpen {
		t.Fatalf("点开店后应进入营业：%s（原因 %s）", st.flow.screen, st.flow.lastReason)
	}
	for st.flow.orderIndex < len(st.flow.game.Today.Timeline) {
		clickHitByID(t, "nextorder")
	}
	clickHitByID(t, "salesToday") // 完成后可查看今日销售记录
	if st.flow.popup != popSales {
		t.Fatalf("点查看账本应打开销售记录：%s", st.flow.popup)
	}
	clickHitByID(t, "popup.back")
	clickHitByID(t, "finish") // 打烊
	if st.flow.screen != scrEvening {
		t.Fatalf("打烊后应进入 evening：%s", st.flow.screen)
	}
	answerVisitorsByPointer(t, 12)
	clickHitByID(t, "next")
	if st.flow.game.Day != 2 || st.flow.screen != scrMorning {
		t.Fatalf("进入下一天：day=%d screen=%s（原因 %s）",
			st.flow.game.Day, st.flow.screen, st.flow.lastReason)
	}

	data := append([]byte(nil), SaveData()...)
	SaveAck()
	mustInit(t, data) // 模拟关闭 exe 后重新打开
	SetViewport(1440, 810, 0, 0, 1440, 810)
	Frame(16)
	if !st.flow.hasGame || st.flow.game.Day != 2 || st.flow.screen != scrMorning {
		t.Errorf("读档应回到同一天同一阶段：day=%d screen=%s", st.flow.game.Day, st.flow.screen)
	}
	if st.flow.popup != popLedger {
		t.Errorf("第 2 天早晨应弹昨日账本：%s", st.flow.popup)
	}
}

// clickHitByID 按 ViewModel 里的命中矩形中心换算成物理像素，模拟一次鼠标左键按下。
func clickHitByID(t *testing.T, id string) {
	t.Helper()
	// S8-b：新局先弹 T-0 招聘，既有测试点其它按钮前先跳过它。
	if st.flow.popup == popT0 && id != "t0.skip" && id != "t0.hire" &&
		id != "t0.next" && id != "t0.prev" {
		clickHitByID(t, "t0.skip")
	}
	// v2.5：打烊后的休息安排弹窗会挡住 evening 的按钮，点其它按钮前先确认关闭。
	if st.flow.popup == popRest && id != "popup.ok" && !strings.HasPrefix(id, "rest:") {
		clickHitByID(t, "popup.ok")
	}
	v := st.dbg.View
	if v == nil {
		t.Fatal("没有 ViewModel")
	}
	hits := v.Hits
	if v.Popup != nil {
		hits = v.PopupHits
	}
	for _, h := range hits {
		if h.ID != id {
			continue
		}
		if h.Disabled {
			t.Fatalf("按钮 %s 被禁用：%s", id, h.Reason)
		}
		px := vp.x + int32(h.R.X+h.R.W/2)*vp.scale
		py := vp.y + int32(h.R.Y+h.R.H/2)*vp.scale
		Pointer(pointerDown, px, py)
		return
	}
	t.Fatalf("画面里没有按钮 %s", id)
}

// answerVisitorsByPointer 把当前阶段待答复的访客逐个点掉（优先「请回」/ 默认选项）。
func answerVisitorsByPointer(t *testing.T, max int) {
	t.Helper()
	for i := 0; i < max; i++ {
		v := st.dbg.View
		if v == nil || v.Popup != nil {
			return
		}
		id := ""
		for _, h := range v.Hits {
			if h.Disabled {
				continue
			}
			if h.ID == "rejectApplicant" || strings.HasPrefix(h.ID, "opt:") ||
				strings.HasPrefix(h.ID, "pick:") {
				id = h.ID
				break
			}
		}
		if id == "" {
			return
		}
		clickHitByID(t, id)
		if st.flow.popup == popPickDog {
			clickHitByID(t, "popup.pick:0")
		}
	}
}

func TestEndingScreenAfterEightWeeks(t *testing.T) {
	mustInit(t, nil)
	StartSeed(21)
	for i := 0; i < 60 && st.flow.screen != scrEnded; i++ {
		answerAllVisitors(false) // 早晨访客全选默认（面试者请回）
		if !applyAction(core.Action{Type: core.ActOpenShop}) {
			t.Fatalf("第 %d 天开店失败：%s", st.flow.game.Day, st.flow.lastReason)
		}
		if !applyAction(core.Action{Type: core.ActFinishDay}) {
			t.Fatalf("第 %d 天打烊失败", st.flow.game.Day)
		}
		answerAllVisitors(true) // 晚间访客全选默认
		applyAction(core.Action{Type: core.ActNextDay})
	}
	if st.flow.screen != scrEnded {
		t.Fatalf("8 周后应到结算页，实际 %s day=%d", st.flow.screen, st.flow.game.Day)
	}
	if st.dbg.View == nil || st.dbg.View.Screen != scrEnded || len(st.dbg.View.EndingRows) == 0 {
		t.Error("结算页应有结局标题与统计行")
	}
}
