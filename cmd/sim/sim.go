package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"wwgame/config"
	"wwgame/internal/core"
)

// expected / random / hash 子命令（spec 2.4、7.5 S4）。输出全部是英文（B-7）。

const percent = 100

func loadConfig() (*core.Config, error) {
	files, err := config.Files()
	if err != nil {
		return nil, err
	}
	c, err := core.LoadConfig(files)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

// expected --fixture <json>：RunExpected 的逐周表（3.14、6.2）。
func expectedCmd(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("expected", flag.ContinueOnError)
	path := fs.String("fixture", "", "fixture json (e.g. tests/fixtures/excel_8w.json)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *path == "" {
		return errors.New("usage: expected --fixture <json>")
	}
	raw, err := os.ReadFile(*path)
	if err != nil {
		return err
	}
	var f core.Fixture
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&f); err != nil {
		return fmt.Errorf("fixture: %w", err)
	}
	c, err := loadConfig()
	if err != nil {
		return err
	}
	rep := core.RunExpected(c, f)
	if len(rep.Weeks) == 0 {
		return errors.New("fixture not supported (allOnShift must be true; schedule effects only breedM / trafficMul)")
	}
	fmt.Fprintf(out, "%-5s %10s %10s %10s %10s %8s %8s %10s\n", "week", "revenue", "cost", "wages", "net", "net%", "wage%", "goldEnd")
	for _, w := range rep.Weeks {
		fmt.Fprintf(out, "%-5d %10.2f %10.2f %10.2f %10.2f %7.2f%% %7.2f%% %10.2f\n",
			w.Week, w.Revenue, w.Cost, w.Wages, w.Net, pct(w.Net, w.Revenue), pct(w.Wages, w.Revenue), w.GoldEnd)
	}
	t := rep.Total
	fmt.Fprintf(out, "%-5s %10.2f %10.2f %10.2f %10.2f %7.2f%% %7.2f%% %10s\n",
		"total", t.Revenue, t.Cost, t.Wages, t.Net, rep.NetMarginPct, rep.WageRatioPct, "-")
	return nil
}

func pct(a, b float64) float64 {
	if b == 0 {
		return 0
	}
	return a / b * percent
}

// simFlags 解析 --seed N --weeks W。
func simFlags(name string, args []string) (uint32, int32, error) {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	seed := fs.Uint64("seed", 0, "seed (uint32)")
	weeks := fs.Int("weeks", 0, "weeks to simulate (1-8)")
	if err := fs.Parse(args); err != nil {
		return 0, 0, err
	}
	if *seed > uint64(^uint32(0)) || *weeks <= 0 {
		return 0, 0, fmt.Errorf("usage: %s --seed N --weeks W (seed 0-4294967295, weeks >= 1)", name)
	}
	return uint32(*seed), int32(*weeks), nil
}

// runDefault：CreateGame 后用 AdvanceDay（全选默认）跑 weeks 周，已结束则提前停。
func runDefault(c *core.Config, seed uint32, weeks int32) core.GameState {
	s := core.CreateGame(seed, c)
	days := weeks * c.Balance.DaysPerWeek
	for i := int32(0); i < days && s.Phase != core.PhaseEnded; i++ {
		s = core.AdvanceDay(&s, c)
	}
	return s
}

// random --seed N --weeks W：一局随机模拟（默认操作）的逐周周报。
func randomCmd(args []string, out io.Writer) error {
	seed, weeks, err := simFlags("random", args)
	if err != nil {
		return err
	}
	c, err := loadConfig()
	if err != nil {
		return err
	}
	s := runDefault(c, seed, weeks)
	fmt.Fprintf(out, "seed %d, %d weeks (AdvanceDay: all default answers)\n", seed, weeks)
	fmt.Fprintf(out, "%-5s %10s %10s %10s %10s %10s %10s\n", "week", "revenue", "cost", "wages", "event", "net", "goldEnd")
	for _, w := range s.History {
		fmt.Fprintf(out, "%-5d %10.2f %10.2f %10.2f %10.2f %10.2f %10.2f\n", w.Week, w.Revenue, w.Cost, w.Wages, w.EventGold, w.Net, w.GoldEnd)
	}
	ending := s.Ending
	if ending == "" {
		ending = "(running)"
	}
	fmt.Fprintf(out, "day %d phase %s ending %s gold %.2f dogs %d cards %d\n", s.Day, s.Phase, ending, s.Gold, len(s.Dogs), len(s.Cards))
	fmt.Fprintf(out, "hash %s\n", hex16(core.StateHash(&s)))
	return nil
}

// hash --seed N --weeks W：只输出 16 位十六进制 StateHash（与 B-3 同一算法）。
func hashCmd(args []string, out io.Writer) error {
	seed, weeks, err := simFlags("hash", args)
	if err != nil {
		return err
	}
	c, err := loadConfig()
	if err != nil {
		return err
	}
	s := runDefault(c, seed, weeks)
	fmt.Fprintln(out, hex16(core.StateHash(&s)))
	return nil
}

func hex16(h uint64) string { return fmt.Sprintf("%016x", h) }
