package main

// S10 批量模拟（spec 6.5、7.5）：100 个种子、玩家全选默认（AdvanceDay），
// 输出破产率 / 平均周净利率 / 平均工资占比 / 各事件触发次数 / 事件链触发次数 /
// 单次坏事最大损失与当周净利，并对照 6.5 的健康目标标出达标情况。
// 只统计，不改任何规则与配置数值；输出全部英文（B-7：cmd/ 不得有非 ASCII 字面量）。

import (
	"flag"
	"fmt"
	"io"
	"math"
	"sort"

	"wwgame/internal/core"
)

const (
	batchDefaultRuns = 100
	batchMaxRuns     = 10000
	// 6.5 的目标区间（只用于 status 标注，不是规则数值）。
	targetNetMarginLo = 15.0
	targetNetMarginHi = 25.0
	targetWageLo      = 40.0
	targetWageHi      = 55.0
	targetBankruptHi  = 3.0
	targetBadLossHi   = 2.0
)

// chainNewsIDs 是 4 条 scripted 链在晨报里的里程碑条目；chainFlags 是两条链的落地标志。
var chainNewsIDs = [4]string{
	"EVT_ROMANCE", "EVT_DOOR_SHIBA", "EVT_UNION_FLYER", "EVT_JAILBREAK_POLICE",
}
var chainFlags = [2]string{"jailbreak_hired", "good_shop"}

type batchStats struct {
	runs, weeks, bankrupt, weekCount int
	revenue, cost, wages, net        float64
	eventCounts, chainCounts         map[string]int
	maxBadLoss, thatWeekNet          float64
	thatWeek                         int
}

func batchCmd(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("batch", flag.ContinueOnError)
	runs := fs.Int("runs", batchDefaultRuns, "number of seeds")
	weeks := fs.Int("weeks", 0, "weeks per run (0 = balance.totalWeeks)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *runs < 1 || *runs > batchMaxRuns || *weeks < 0 {
		return fmt.Errorf("usage: batch --runs N [--weeks W] (1 <= N <= %d)", batchMaxRuns)
	}
	c, err := loadConfig()
	if err != nil {
		return err
	}
	w := int32(*weeks)
	if w == 0 {
		w = c.Balance.TotalWeeks
	}
	if w <= 0 {
		return fmt.Errorf("invalid weeks %d", w)
	}
	st := runBatch(c, *runs, w)
	printBatch(out, st)
	return nil
}

// runBatch 逐种子、逐天走 AdvanceDay（全选默认），累积统计。
func runBatch(c *core.Config, runs int, weeks int32) batchStats {
	st := batchStats{
		runs: runs, weeks: int(weeks),
		eventCounts: map[string]int{}, chainCounts: map[string]int{},
	}
	days := weeks * c.Balance.DaysPerWeek
	for seed := uint32(1); seed <= uint32(runs); seed++ {
		s := core.CreateGame(seed, c)
		flagSeen := map[string]bool{}
		for day := int32(0); day < days && s.Phase != core.PhaseEnded; day++ {
			s = core.AdvanceDay(&s, c)
			for _, it := range s.Newspaper {
				st.eventCounts[it.ID]++
			}
			for _, key := range chainNewsIDs {
				for _, it := range s.Newspaper {
					if it.ID == key {
						st.chainCounts[key]++
					}
				}
			}
			for _, key := range chainFlags {
				if s.Flags[key] != 0 && !flagSeen[key] {
					st.chainCounts["flag."+key]++
					flagSeen[key] = true
				}
			}
		}
		if s.Ending == core.EndingBankrupt {
			st.bankrupt++
		}
		for _, w := range s.History {
			st.weekCount++
			st.revenue += w.Revenue
			st.cost += w.Cost
			st.wages += w.Wages
			st.net += w.Net
			if w.EventGold < st.maxBadLoss {
				st.maxBadLoss, st.thatWeekNet, st.thatWeek = w.EventGold, w.Net, int(w.Week)
			}
		}
	}
	return st
}

func sortedCounts(m map[string]int) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func rangeStatus(v, lo, hi float64) string {
	if v < lo {
		return "low"
	}
	if v > hi {
		return "high"
	}
	return "ok"
}

func printBatch(out io.Writer, st batchStats) {
	fmt.Fprintf(out, "batch %d runs x %d weeks (AdvanceDay: all default answers)\n\n", st.runs, st.weeks)
	bankruptRate := pct(float64(st.bankrupt), float64(st.runs))
	netMargin := pct(st.net, st.revenue)
	wageRatio := pct(st.wages, st.revenue)
	badRatio := 0.0
	if st.thatWeekNet != 0 {
		// 6.5 是"疼但不致命"的倍数，亏损周用绝对值做分母，避免负比值误判为达标。
		badRatio = -st.maxBadLoss / math.Abs(st.thatWeekNet)
	}
	bankruptStatus := "ok"
	if bankruptRate >= targetBankruptHi {
		bankruptStatus = "high"
	}
	badStatus := "ok"
	if badRatio > targetBadLossHi {
		badStatus = "high"
	}
	fmt.Fprintf(out, "%-22s %10s  %-12s %s\n", "metric", "value", "target", "status")
	fmt.Fprintf(out, "%-22s %9.2f%%  %-12s %s\n", "bankruptRate", bankruptRate, "< 3%", bankruptStatus)
	fmt.Fprintf(out, "%-22s %9.2f%%  %-12s %s\n", "avgWeeklyNetMargin", netMargin, "15%-25%", rangeStatus(netMargin, targetNetMarginLo, targetNetMarginHi))
	fmt.Fprintf(out, "%-22s %9.2f%%  %-12s %s\n", "avgWageRatio", wageRatio, "40%-55%", rangeStatus(wageRatio, targetWageLo, targetWageHi))
	fmt.Fprintf(out, "%-22s %10.2f  %-12s %s\n", "maxBadLoss", st.maxBadLoss, "n/a", "-")
	fmt.Fprintf(out, "%-22s %10.2f  %-12s %s\n", "thatWeekNet", st.thatWeekNet, "n/a", "-")
	fmt.Fprintf(out, "%-22s %10.2f  %-12s %s\n", "badLoss/weekNet", badRatio, "<= 2", badStatus)
	fmt.Fprintf(out, "%-22s %10d  %-12s %s\n\n", "weeksObserved", st.weekCount, "n/a", "-")

	fmt.Fprintf(out, "%-24s %10s\n", "event", "count")
	for _, k := range sortedCounts(st.eventCounts) {
		fmt.Fprintf(out, "%-24s %10d\n", k, st.eventCounts[k])
	}
	fmt.Fprintln(out, "note: EVT_NONE draws no news item and is not counted above")
	fmt.Fprintln(out)
	fmt.Fprintf(out, "%-24s %10s\n", "chain", "count")
	for _, k := range sortedCounts(st.chainCounts) {
		fmt.Fprintf(out, "%-24s %10d\n", k, st.chainCounts[k])
	}
	if st.thatWeek != 0 {
		fmt.Fprintf(out, "\nmaxBadLoss in week %d: %.2f (net %.2f)\n",
			st.thatWeek, st.maxBadLoss, st.thatWeekNet)
	}
}
