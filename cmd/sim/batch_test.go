package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestBatchCmdTable(t *testing.T) {
	var out bytes.Buffer
	if err := batchCmd([]string{"--runs", "5"}, &out); err != nil {
		t.Fatal(err)
	}
	s := out.String()
	for _, want := range []string{
		"batch 5 runs", "bankruptRate", "avgWeeklyNetMargin", "avgWageRatio",
		"maxBadLoss", "thatWeekNet", "badLoss/weekNet", "weeksObserved",
		"event", "chain", "count", "EVT_SHIFT_TRAINING",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("统计表缺少 %q：\n%s", want, s)
		}
	}
	var again bytes.Buffer
	if err := batchCmd([]string{"--runs", "5"}, &again); err != nil {
		t.Fatal(err)
	}
	if out.String() != again.String() {
		t.Error("同参数的批量统计应完全可复现")
	}
}

func TestBatchCmdArgs(t *testing.T) {
	var out bytes.Buffer
	for _, args := range [][]string{
		{"--runs", "0"}, {"--runs", "-1"}, {"--runs", "10001"},
		{"--runs", "5", "--weeks", "-2"},
	} {
		if err := batchCmd(args, &out); err == nil {
			t.Errorf("%v 应报错", args)
		}
	}
}

func TestBatchStatsCounters(t *testing.T) {
	c, err := loadConfig()
	if err != nil {
		t.Fatal(err)
	}
	st := runBatch(c, 3, 8)
	if st.runs != 3 || st.weekCount == 0 || st.revenue <= 0 || st.wages <= 0 {
		t.Errorf("统计值不合理：%+v", st)
	}
	// EVT_NONE 抽中时当天无资讯、不进 Newspaper，所以用一条真实事件验证计数。
	if len(st.eventCounts) == 0 || st.eventCounts["EVT_SNOW"] == 0 {
		t.Error("应按晨报条目统计事件触发次数")
	}
	if st.maxBadLoss > 0 {
		t.Error("maxBadLoss 应为负数或 0")
	}
}
