package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseWasmMinimal(t *testing.T) {
	// (module (type (func (param i32 i32) (result i32)))
	//         (import "wasi_snapshot_preview1" "fd_close" (func (type 0)))
	//         (memory 1) (export "memory" (memory 0)))
	b := []byte{
		0x00, 0x61, 0x73, 0x6d, 0x01, 0x00, 0x00, 0x00,
		0x01, 0x07, 0x01, 0x60, 0x02, 0x7f, 0x7f, 0x01, 0x7f,
		0x02, 0x23, 0x01,
		0x16, 'w', 'a', 's', 'i', '_', 's', 'n', 'a', 'p', 's', 'h', 'o', 't', '_', 'p', 'r', 'e', 'v', 'i', 'e', 'w', '1',
		0x08, 'f', 'd', '_', 'c', 'l', 'o', 's', 'e',
		0x00, 0x00,
		0x05, 0x03, 0x01, 0x00, 0x01,
		0x07, 0x0a, 0x01, 0x06, 'm', 'e', 'm', 'o', 'r', 'y', 0x02, 0x00,
	}
	info, err := parseWasm(b)
	if err != nil {
		t.Fatal(err)
	}
	if len(info.imports) != 1 || info.imports[0].module != moduleWASI || info.imports[0].name != "fd_close" {
		t.Fatalf("imports = %+v", info.imports)
	}
	if got := info.imports[0].typ; len(got.params) != 2 || len(got.results) != 1 {
		t.Errorf("type = %+v", got)
	}
	if len(info.exports) != 1 || info.exports[0].name != "memory" || info.exports[0].kind != kindMemory {
		t.Errorf("exports = %+v", info.exports)
	}
	if _, err := parseWasm(b[:20]); err == nil {
		t.Error("截断的 wasm 应报错")
	}
}

// game.js 必须为 wasi_imports.txt 的每一项实现桩函数，且 smoke 的桩表与列表一致（不依赖 build/）。
func TestStubTablesMatchList(t *testing.T) {
	root, err := findRoot()
	if err != nil {
		t.Fatal(err)
	}
	listed, err := readImportList(filepath.Join(root, importsFile))
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) == 0 {
		t.Fatal("wasi_imports.txt 为空")
	}
	js, err := os.ReadFile(filepath.Join(root, gameJSFile))
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range listed {
		if _, ok := stubs[n]; !ok {
			t.Errorf("smoke 缺少 %s 的桩函数", n)
		}
		if !jsHasStub(js, n) {
			t.Errorf("game.js 缺少 %s 的桩函数", n)
		}
	}
	if len(stubs) != len(listed) {
		t.Errorf("smoke 桩函数 %d 个，列表 %d 个", len(stubs), len(listed))
	}
}
