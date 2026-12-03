package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

var allScreens = [8]string{
	"title", "ledger", "newspaper", "visitor", "open", "evening", "handbook", "ending",
}

func decodePNG(t *testing.T, path string) (image.Image, []byte) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	return img, raw
}

func TestScreenshotAllScreens(t *testing.T) {
	dir := t.TempDir()
	for _, name := range allScreens {
		out := filepath.Join(dir, name+".png")
		if err := screenshot([]string{name, out}); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		img, _ := decodePNG(t, out)
		if img.Bounds().Dx() != fbW*shotScale || img.Bounds().Dy() != fbH*shotScale {
			t.Errorf("%s 尺寸 = %dx%d, want %dx%d", name,
				img.Bounds().Dx(), img.Bounds().Dy(), fbW*shotScale, fbH*shotScale)
		}
		// 整数 2 倍最近邻：左上 2×2 块同色。
		rgba := func(x, y int) color.RGBA {
			return color.RGBAModel.Convert(img.At(x, y)).(color.RGBA)
		}
		c00 := rgba(0, 0)
		for _, p := range [3][2]int{{1, 0}, {0, 1}, {1, 1}} {
			if got := rgba(p[0], p[1]); got != c00 {
				t.Errorf("%s：放大不是最近邻（%d,%d）", name, p[0], p[1])
			}
		}
	}
}

func TestScreenshotShowRegions(t *testing.T) {
	dir := t.TempDir()
	plain := filepath.Join(dir, "a.png")
	boxes := filepath.Join(dir, "b.png")
	if err := screenshot([]string{"visitor", plain}); err != nil {
		t.Fatal(err)
	}
	if err := screenshot([]string{"visitor", boxes, flagShowRegions}); err != nil {
		t.Fatal(err)
	}
	_, a := decodePNG(t, plain)
	_, b := decodePNG(t, boxes)
	if bytes.Equal(a, b) {
		t.Error("--show-regions 版应与普通版不同")
	}
}

func TestScreenshotBadArgs(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "x.png")
	for _, args := range [][]string{
		{}, {"title"}, {"zzz", out}, {"title", out, "--bad"}, {"title", out, "extra"},
	} {
		if err := screenshot(args); err == nil {
			t.Errorf("screenshot(%v) 应报错", args)
		}
	}
}
