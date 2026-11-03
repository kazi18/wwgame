package main

import (
	"bytes"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestExpectedCmdTable(t *testing.T) {
	var out bytes.Buffer
	fx := filepath.Join("..", "..", "tests", "fixtures", "excel_8w.json")
	if err := expectedCmd([]string{"--fixture", fx}, &out); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 10 || !strings.HasPrefix(lines[0], "week") || !strings.HasPrefix(lines[9], "total") {
		t.Fatalf("应为表头 + 8 周 + 合计：\n%s", out.String())
	}
	if !strings.Contains(lines[9], "23.93%") || !strings.Contains(lines[9], "45.48%") {
		t.Errorf("合计行：%s", lines[9])
	}
	if err := expectedCmd(nil, &out); err == nil {
		t.Error("缺少 --fixture 应报错")
	}
}

func TestHashCmd(t *testing.T) {
	var a, b bytes.Buffer
	if err := hashCmd([]string{"--seed", "1", "--weeks", "8"}, &a); err != nil {
		t.Fatal(err)
	}
	if err := hashCmd([]string{"--seed", "1", "--weeks", "8"}, &b); err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^[0-9a-f]{16}\n$`).MatchString(a.String()) || a.String() != b.String() {
		t.Errorf("hash 输出应为稳定的 16 位十六进制：%q %q", a.String(), b.String())
	}
	if err := hashCmd([]string{"--seed", "1"}, &a); err == nil {
		t.Error("缺少 --weeks 应报错")
	}
}
