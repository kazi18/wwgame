package main

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// internal/res/font.bin 必须与当前配置 + 字体重新烘焙的结果完全一致（生成物未过期）。
func TestFontBinUpToDate(t *testing.T) {
	root, err := findRoot()
	if err != nil {
		t.Fatal(err)
	}
	want, _, err := Bake(root)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(root, outFile))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("internal/res/font.bin 已过期，请运行 go generate ./...")
	}
}

func TestMissingGlyphFails(t *testing.T) {
	root, err := findRoot()
	if err != nil {
		t.Fatal(err)
	}
	ttf, err := os.ReadFile(filepath.Join(root, fontFile))
	if err != nil {
		t.Fatal(err)
	}
	_, err = Render(ttf, []rune{'A', '\u2212'})
	if err == nil || !strings.Contains(err.Error(), "U+2212") {
		t.Fatalf("缺字应报错并列出码点，实际：%v", err)
	}
}

func TestLayout(t *testing.T) {
	root, err := findRoot()
	if err != nil {
		t.Fatal(err)
	}
	ttf, err := os.ReadFile(filepath.Join(root, fontFile))
	if err != nil {
		t.Fatal(err)
	}
	out, err := Render(ttf, []rune{' ', '0', '喵'})
	if err != nil {
		t.Fatal(err)
	}
	if string(out[:4]) != magic || out[4] != pixelSize {
		t.Fatalf("文件头不符：% x", out[:headerSize])
	}
	if n := binary.LittleEndian.Uint32(out[8:12]); n != 3 {
		t.Fatalf("count = %d, want 3", n)
	}
	rec := 6 + 2*pixelSize
	widths := map[rune]byte{' ': halfWidth, '0': halfWidth, '喵': fullWidth}
	for i := 0; i < 3; i++ {
		p := out[headerSize+i*rec:]
		r := rune(binary.LittleEndian.Uint32(p))
		if p[4] != widths[r] {
			t.Errorf("%q 宽度 = %d, want %d", r, p[4], widths[r])
		}
		lit := 0
		for y := 0; y < pixelSize; y++ {
			if binary.LittleEndian.Uint16(p[6+2*y:]) != 0 {
				lit++
			}
		}
		if (r == ' ') != (lit == 0) {
			t.Errorf("%q 点亮行数 = %d", r, lit)
		}
	}
}
