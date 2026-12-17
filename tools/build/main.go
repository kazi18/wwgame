// Command build 一键构建与门禁（spec 2.4、6.3）。
//
//	go run ./tools/build all  [--accept=require|report]   generate → vet → test → checkrules → win → wasm（B-2、smoke、B-3、B-4）
//	go run ./tools/build win                               只出 Windows exe
//	go run ./tools/build mac                               只出 macOS 二进制
//	go run ./tools/build wasm                              只出微信包并跑 B-2、smoke、B-4
//
// --accept：验收用例（tests/acceptance）的处理方式。require（默认）= 有失败即构建失败；
// report = 照常运行并列出通过 / 失败，但不让构建失败（S1–S4 期间验收用例尚未全部实现，ASSUMPTIONS A48）。
// 其余测试无论哪种模式都必须全部通过。
//
// 所有 go 命令都设置 GOAMD64=v1（D-4）；交叉构建的 GOOS / GOARCH / -buildmode 固定在本文件里。
package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/andybalholm/brotli"
)

const (
	acceptPkg   = "wwgame/tests/acceptance"
	exeOut      = "build/wwgame.exe"
	macOut      = "build/wwgame_mac"
	wasmOut     = "build/wwgame.wasm"
	brOut       = "minigame/wwgame.wasm.br"
	brQuality   = 11
	brWindow    = 24
	acceptTotal = 25
	debugTag    = "wwdebug" // 测试时启用 core 的不变式检查（ASSUMPTIONS A97）
)

var (
	envWin = []string{"GOOS=windows", "GOARCH=amd64", "GOAMD64=v1", "CGO_ENABLED=0"}
	// macOS 外壳依赖 cgo（Ebitengine 的 Cocoa/Metal 绑定）；GOARCH 固定 amd64（D-4 禁止 arm64 发布构建）。
	envMac  = []string{"GOOS=darwin", "GOARCH=amd64", "GOAMD64=v1", "CGO_ENABLED=1"}
	envWasm = []string{"GOOS=wasip1", "GOARCH=wasm"}
)

type step struct {
	name string
	gate string
	run  func(root string) error
}

type options struct {
	acceptRequire bool
}

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	opts := options{acceptRequire: true}
	for _, a := range os.Args[2:] {
		switch a {
		case "--accept=require":
			opts.acceptRequire = true
		case "--accept=report":
			opts.acceptRequire = false
		default:
			usage()
		}
	}
	root, err := findRoot()
	if err != nil {
		fail(err)
	}
	var steps []step
	switch os.Args[1] {
	case "all":
		steps = []step{
			{"generate", "go generate ./...（names、B-5 bakefont、winicon、B-6 packassets）", func(r string) error { return goCmd(r, nil, "generate", "./...") }},
			{"vet", "B-1 gofmt -l . + go vet（本机 + windows + wasip1）", vet},
			{"test", "B-1 go test ./...", func(r string) error { return test(r, opts) }},
			{"checkrules", "B-7", func(r string) error { return goCmd(r, nil, "run", "./tools/checkrules") }},
			{"win", "Windows exe", buildWin},
			{"wasm", "微信 wasm + brotli", buildWasm},
			{"checkwasm imports", "B-2", checkwasm("imports")},
			{"checkwasm smoke", "wasm 与原生逐字节一致", checkwasm("smoke")},
			{"checkwasm hash", "B-3 种子 1–20 × 8 周 StateHash 与原生一致", checkwasm("hash")},
			{"checkwasm size", "B-4", checkwasm("size")},
		}
	case "win":
		steps = []step{{"win", "Windows exe", buildWin}}
	case "mac":
		steps = []step{{"mac", "macOS binary", buildMac}}
	case "wasm":
		steps = []step{
			{"wasm", "微信 wasm + brotli", buildWasm},
			{"checkwasm imports", "B-2", checkwasm("imports")},
			{"checkwasm smoke", "wasm 与原生逐字节一致", checkwasm("smoke")},
			{"checkwasm size", "B-4", checkwasm("size")},
		}
	default:
		usage()
	}
	runSteps(root, steps)
	// S8：B-6 由 generate 步骤里的 tools/packassets 实质校验（报错即整个 all 失败），
	// 不再打印 packassets 的 TODO。B-3 已在上面的 checkwasm hash 步骤实现。
	fmt.Printf("[build] %s：已实现的步骤全部通过\n", os.Args[1])
}

func usage() {
	fmt.Fprintln(os.Stderr, "用法：go run ./tools/build all [--accept=require|report] | win | mac | wasm")
	os.Exit(2)
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "[build] 失败：", err)
	os.Exit(1)
}

func runSteps(root string, steps []step) {
	for i, s := range steps {
		start := time.Now()
		fmt.Printf("[build] (%d/%d) %s — %s\n", i+1, len(steps), s.name, s.gate)
		if err := s.run(root); err != nil {
			fail(fmt.Errorf("%s: %w", s.name, err))
		}
		fmt.Printf("[build]       %s 通过（%.1fs）\n", s.name, time.Since(start).Seconds())
	}
}

// env 返回构建环境：固定 GOAMD64=v1（D-4，禁止生成 FMA 指令）。extra 中的同名变量覆盖前面的值。
func env(extra []string) []string {
	e := append(os.Environ(), "GOAMD64=v1")
	return append(e, extra...)
}

func goCmd(root string, extra []string, args ...string) error {
	cmd := exec.Command("go", args...)
	cmd.Dir = root
	cmd.Env = env(extra)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func goOutput(root string, extra []string, args ...string) ([]byte, error) {
	cmd := exec.Command("go", args...)
	cmd.Dir = root
	cmd.Env = env(extra)
	cmd.Stderr = os.Stderr
	return cmd.Output()
}

// ---------------------------------------------------------------- vet

func vet(root string) error {
	gofmt, err := exec.LookPath("gofmt")
	if err != nil {
		goroot, gerr := exec.Command("go", "env", "GOROOT").Output()
		if gerr != nil {
			return gerr
		}
		gofmt = filepath.Join(strings.TrimSpace(string(goroot)), "bin", "gofmt")
	}
	cmd := exec.Command(gofmt, "-l", ".")
	cmd.Dir = root
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return err
	}
	if s := strings.TrimSpace(out.String()); s != "" {
		return fmt.Errorf("gofmt -l 不为空：\n%s", s)
	}
	if err := goCmd(root, nil, "vet", "./..."); err != nil {
		return err
	}
	// 平台外壳带 build tag，本机 vet 看不到，按目标平台各 vet 一次（ASSUMPTIONS A54）。
	if err := goCmd(root, envWin, "vet", "./cmd/wwgame"); err != nil {
		return err
	}
	return goCmd(root, envWasm, "vet", "./cmd/wwgame-wasm")
}

// ---------------------------------------------------------------- test

var resultLine = regexp.MustCompile(`^--- (PASS|FAIL): (TestA\d\d_\w+)`)

func test(root string, opts options) error {
	out, err := goOutput(root, nil, "list", "./...")
	if err != nil {
		return err
	}
	var pkgs []string
	for _, p := range strings.Fields(string(out)) {
		if p != acceptPkg {
			pkgs = append(pkgs, p)
		}
	}
	if err := goCmd(root, nil, append([]string{"test", "-tags", debugTag}, pkgs...)...); err != nil {
		return err
	}

	cmd := exec.Command("go", "test", "-count=1", "-tags", debugTag, "-v", "./tests/acceptance")
	cmd.Dir = root
	cmd.Env = env(nil)
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	runErr := cmd.Run()
	var passed, failed []string
	sc := bufio.NewScanner(&buf)
	sc.Buffer(make([]byte, 1024*1024), 16*1024*1024)
	for sc.Scan() {
		if m := resultLine.FindStringSubmatch(sc.Text()); m != nil {
			if m[1] == "PASS" {
				passed = append(passed, m[2])
			} else {
				failed = append(failed, m[2])
			}
		}
	}
	total := len(passed) + len(failed)
	if total == 0 {
		_, _ = io.Copy(os.Stderr, &buf)
		return fmt.Errorf("验收用例没有运行（编译失败？）：%v", runErr)
	}
	fmt.Printf("[build]       验收用例 %d/%d 通过\n", len(passed), total)
	if len(failed) > 0 {
		fmt.Printf("[build]       未通过：%s\n", strings.Join(failed, " "))
	}
	if total != acceptTotal {
		return fmt.Errorf("验收用例应有 %d 条，实际 %d 条", acceptTotal, total)
	}
	if len(failed) > 0 && opts.acceptRequire {
		return errors.New("验收用例未全部通过（S1–S4 期间可用 --accept=report）")
	}
	if runErr != nil && len(failed) == 0 {
		_, _ = io.Copy(os.Stderr, &buf)
		return runErr
	}
	return nil
}

// ---------------------------------------------------------------- 平台构建

func buildWin(root string) error {
	if err := goCmd(root, envWin, "build", "-trimpath", "-ldflags", "-H windowsgui", "-o", exeOut, "./cmd/wwgame"); err != nil {
		return err
	}
	if err := printSize(root, exeOut); err != nil {
		return err
	}
	// exe 图标资源（rsrc_windows_amd64.syso）确实链接进去了（ASSUMPTIONS A73）
	return goCmd(root, nil, "run", "./tools/winicon", "verify", exeOut)
}

func buildMac(root string) error {
	if runtime.GOOS != "darwin" && os.Getenv("CC") == "" {
		if _, err := exec.LookPath("o64-clang"); err != nil {
			return errors.New("在非 macOS 主机上构建 macOS 版需要 osxcross（设置 CC/CXX，例如 CC=o64-clang CXX=o64-clang++）")
		}
	}
	if err := goCmd(root, envMac, "build", "-trimpath", "-ldflags", "-s -w", "-o", macOut, "./cmd/wwgame"); err != nil {
		return err
	}
	return printSize(root, macOut)
}

func buildWasm(root string) error {
	if err := goCmd(root, envWasm, "build", "-buildmode=c-shared", "-trimpath", "-ldflags", "-s -w", "-o", wasmOut, "./cmd/wwgame-wasm"); err != nil {
		return err
	}
	raw, err := os.ReadFile(filepath.Join(root, wasmOut))
	if err != nil {
		return err
	}
	var br bytes.Buffer
	w := brotli.NewWriterOptions(&br, brotli.WriterOptions{Quality: brQuality, LGWin: brWindow})
	if _, err := w.Write(raw); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	back, err := io.ReadAll(brotli.NewReader(bytes.NewReader(br.Bytes())))
	if err != nil {
		return fmt.Errorf("brotli 解压校验失败：%w", err)
	}
	if !bytes.Equal(back, raw) {
		return errors.New("brotli 解压后与原 wasm 不一致")
	}
	if err := os.WriteFile(filepath.Join(root, brOut), br.Bytes(), 0o644); err != nil {
		return err
	}
	fmt.Printf("[build]       %s %d 字节 → %s %d 字节（%.1f%%）\n", wasmOut, len(raw), brOut, br.Len(), 100*float64(br.Len())/float64(len(raw)))
	return nil
}

func checkwasm(sub string) func(string) error {
	return func(root string) error { return goCmd(root, nil, "run", "./tools/checkwasm", sub) }
}

func printSize(root, rel string) error {
	fi, err := os.Stat(filepath.Join(root, rel))
	if err != nil {
		return err
	}
	fmt.Printf("[build]       %s %d 字节\n", rel, fi.Size())
	return nil
}

func findRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("找不到 go.mod（请在仓库内运行）")
		}
		dir = parent
	}
}
