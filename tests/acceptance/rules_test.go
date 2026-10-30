package acceptance

import (
	"os/exec"
	"strings"
	"testing"

	"wwgame/internal/core"
)

// #15 go run ./tools/checkrules 通过（B-7）
func TestA15_CheckRules(t *testing.T) {
	cmd := exec.Command("go", "run", "./tools/checkrules")
	cmd.Dir = repoRoot(t)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("checkrules 未通过：%v\n%s", err, out)
	}
}

// #20 ValidateConfig(正式配置) 返回空；再注入一个未知 condition 键 → 返回包含该键名的错误
func TestA20_ValidateConfig(t *testing.T) {
	cfg := loadCfg(t)
	if errs := core.ValidateConfig(cfg); len(errs) != 0 {
		t.Fatalf("正式配置应合法，实际错误：%v", errs)
	}

	const badKey = "zzUnknownCondKey"
	files := loadFiles(t)
	files["events.json"] = []byte(`[{
		"id": "EVT_TEST_BAD_CONDITION", "tag": "info", "titleKey": "evt.snow.title",
		"condition": { "weekGte": 1, "` + badKey + `": 1 },
		"weight": 1, "cooldownDays": 0,
		"default": [ { "type": "trafficMul", "value": 1.25, "days": 1 } ]
	}]`)
	bad := loadCfgFrom(t, files)
	errs := core.ValidateConfig(bad)
	found := false
	for _, e := range errs {
		if strings.Contains(e, badKey) {
			found = true
		}
	}
	if !found {
		t.Fatalf("注入未知 condition 键 %q 后，错误列表应包含该键名，实际：%v", badKey, errs)
	}
}
