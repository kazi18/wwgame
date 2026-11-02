package main

import (
	"bytes"
	"debug/pe"
	"encoding/binary"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"testing"
)

// 生成物未过期：已提交的 PNG 与源图重新缩放的像素一致；.syso 与由这些 PNG 重新组装的字节一致。
// （比较像素而不是 PNG 字节，避免 Go 版本升级后压缩输出不同导致误报。）
func TestGeneratedUpToDate(t *testing.T) {
	root, err := findRoot()
	if err != nil {
		t.Fatal(err)
	}
	src, err := loadPNG(filepath.Join(root, srcIcon))
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range sizes {
		got, err := loadPNG(filepath.Join(root, iconPath(n)))
		if err != nil {
			t.Fatal(err)
		}
		want := Resize(src, n)
		if got.Bounds() != want.Bounds() {
			t.Fatalf("%s 尺寸不对", iconPath(n))
		}
		for y := 0; y < n; y++ {
			for x := 0; x < n; x++ {
				if color.NRGBAModel.Convert(got.At(x, y)) != want.NRGBAAt(x, y) {
					t.Fatalf("%s 已过期，请运行 go generate ./...（像素 %d,%d）", iconPath(n), x, y)
				}
			}
		}
	}
	syso, err := BuildSyso(root)
	if err != nil {
		t.Fatal(err)
	}
	committed, err := os.ReadFile(filepath.Join(root, sysoFile))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(syso, committed) {
		t.Fatal(sysoFile + " 已过期，请运行 go generate ./...")
	}
}

func TestResizeAreaAverage(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 4, 4))
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			v := uint8(0)
			if x >= 2 {
				v = 200
			}
			src.SetNRGBA(x, y, color.NRGBA{v, v, v, 255})
		}
	}
	got := Resize(src, 2)
	if got.NRGBAAt(0, 0).R != 0 || got.NRGBAAt(1, 1).R != 200 {
		t.Errorf("整数倍缩放 = %v %v", got.NRGBAAt(0, 0), got.NRGBAAt(1, 1))
	}
	got = Resize(src, 1)
	if c := got.NRGBAAt(0, 0); c.R != 100 || c.A != 255 {
		t.Errorf("4→1 平均 = %v, want 100", c)
	}
	got = Resize(src, 3) // 非整数倍：中间一格跨两种颜色
	if c := got.NRGBAAt(1, 1); c.R != 100 {
		t.Errorf("4→3 中间格 = %v, want 100", c)
	}
}

// 把 .syso 的 .rsrc 节按链接器的方式重定位（节放在 RVA 0x5000），再用 verify 的同一套逻辑检查。
func TestSysoStructure(t *testing.T) {
	root, err := findRoot()
	if err != nil {
		t.Fatal(err)
	}
	syso, err := BuildSyso(root)
	if err != nil {
		t.Fatal(err)
	}
	f, err := pe.NewFile(bytes.NewReader(syso))
	if err != nil {
		t.Fatalf("debug/pe 无法解析 .syso：%v", err)
	}
	if f.Machine != pe.IMAGE_FILE_MACHINE_AMD64 || len(f.Sections) != 1 || f.Sections[0].Name != ".rsrc" {
		t.Fatalf("COFF 头不对：machine %#x sections %d", f.Machine, len(f.Sections))
	}
	sec := f.Sections[0]
	data, err := sec.Data()
	if err != nil {
		t.Fatal(err)
	}
	if len(sec.Relocs) != len(sizes)+1 {
		t.Fatalf("重定位 %d 条，应为 %d", len(sec.Relocs), len(sizes)+1)
	}
	if len(f.Symbols) != 1 || f.Symbols[0].Name != ".rsrc" || f.Symbols[0].SectionNumber != 1 {
		t.Fatalf("符号表不对：%+v", f.Symbols)
	}
	const rva = 0x5000
	linked := append([]byte(nil), data...)
	for _, r := range sec.Relocs {
		if r.Type != relAMD64Addr32NB || r.SymbolTableIndex != 0 {
			t.Fatalf("重定位类型 / 符号不对：%+v", r)
		}
		v := binary.LittleEndian.Uint32(linked[r.VirtualAddress:])
		binary.LittleEndian.PutUint32(linked[r.VirtualAddress:], v+rva)
	}
	if err := checkIcons(rsrcReader{data: linked, base: rva}); err != nil {
		t.Fatal(err)
	}
	if err := checkIcons(rsrcReader{data: data, base: rva}); err == nil {
		t.Fatal("未重定位的数据应检查失败（证明 verify 确实在检查地址）")
	}
}
