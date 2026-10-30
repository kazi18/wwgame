package acceptance

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"wwgame/internal/core"
)

// #10 RunExpected(config, 6.2 夹具) → 每周营收、饮品成本、工资、净利（及期末资金）与 6.2 表一致
// （误差 < 0.5%）；整体净利率 23.9%、工资占比 45.5%。期望值全部来自夹具 tests/fixtures/excel_8w.json。
func TestA10_ExcelReconcile(t *testing.T) {
	cfg := loadCfg(t)
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), "tests", "fixtures", "excel_8w.json"))
	if err != nil {
		t.Fatal(err)
	}
	var f core.Fixture
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&f); err != nil {
		t.Fatalf("夹具解析失败：%v", err)
	}
	if len(f.StartDogs) != 4 || len(f.Expected.Weeks) != 8 {
		t.Fatalf("夹具应有 4 只开局狗、8 周期望值，实际 %d / %d", len(f.StartDogs), len(f.Expected.Weeks))
	}

	rep := core.RunExpected(cfg, f)
	if len(rep.Weeks) != len(f.Expected.Weeks) {
		t.Fatalf("RunExpected 输出 %d 周, want %d", len(rep.Weeks), len(f.Expected.Weeks))
	}
	for i, w := range f.Expected.Weeks {
		g := rep.Weeks[i]
		t.Run("week_"+strconv.Itoa(int(w.Week)), func(t *testing.T) {
			if g.Week != w.Week {
				t.Errorf("week = %d, want %d", g.Week, w.Week)
			}
			t.Run("revenue", func(t *testing.T) { approx(t, g.Revenue, w.Revenue) })
			t.Run("cost", func(t *testing.T) { approx(t, g.Cost, w.Cost) })
			t.Run("wages", func(t *testing.T) { approx(t, g.Wages, w.Wages) })
			t.Run("net", func(t *testing.T) { approx(t, g.Net, w.Net) })
			t.Run("goldEnd", func(t *testing.T) { approx(t, g.GoldEnd, w.GoldEnd) })
		})
	}
	t.Run("total", func(t *testing.T) {
		e, g := f.Expected.Total, rep.Total
		t.Run("revenue", func(t *testing.T) { approx(t, g.Revenue, e.Revenue) })
		t.Run("cost", func(t *testing.T) { approx(t, g.Cost, e.Cost) })
		t.Run("wages", func(t *testing.T) { approx(t, g.Wages, e.Wages) })
		t.Run("net", func(t *testing.T) { approx(t, g.Net, e.Net) })
	})
	t.Run("netMarginPct", func(t *testing.T) { approx(t, rep.NetMarginPct, f.Expected.NetMarginPct) })
	t.Run("wageRatioPct", func(t *testing.T) { approx(t, rep.WageRatioPct, f.Expected.WageRatioPct) })
}
