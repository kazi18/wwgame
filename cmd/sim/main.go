// Command sim 是命令行工具 ww_sim（spec 2.4）：expected / random / batch / hash / screenshot。
//
// screenshot 只支持 title（S1）；expected / random / hash 在 S4 实现；batch 在 S10。
// cmd/ 下不得出现非 ASCII 字符串字面量（B-7），所以输出全部用英文。
package main

import (
	"errors"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"

	"wwgame/internal/app"
)

const (
	fbW, fbH    = 480, 270
	shotScale   = 2
	exitUsage   = 2
	bytesPerPix = 4
)

// screens 是 screenshot 支持的屏幕名（2.10）。S1 只有 title（显示测试画面，ASSUMPTIONS A49）。
var screens = map[string]bool{"title": true}

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	var err error
	switch os.Args[1] {
	case "screenshot":
		err = screenshot(os.Args[2:])
	case "expected":
		err = expectedCmd(os.Args[2:], os.Stdout)
	case "random":
		err = randomCmd(os.Args[2:], os.Stdout)
	case "hash":
		err = hashCmd(os.Args[2:], os.Stdout)
	case "batch":
		err = fmt.Errorf("%s: not implemented yet (S10)", os.Args[1])
	default:
		usage()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "ww_sim:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: ww_sim screenshot <screen> <out.png>")
	fmt.Fprintln(os.Stderr, "       ww_sim expected --fixture <json>")
	fmt.Fprintln(os.Stderr, "       ww_sim random --seed N --weeks W")
	fmt.Fprintln(os.Stderr, "       ww_sim hash --seed N --weeks W      (16 hex digits)")
	fmt.Fprintln(os.Stderr, "       ww_sim batch ...                    (not implemented yet)")
	os.Exit(exitUsage)
}

// screenshot 只通过 Host 接口出图：Init → SetViewport(960×540) → Frame(0)，再把帧缓冲按 2 倍最近邻放大写成 PNG。
func screenshot(args []string) error {
	if len(args) != 2 {
		return errors.New("usage: screenshot <screen> <out.png>")
	}
	name, out := args[0], args[1]
	if !screens[name] {
		return fmt.Errorf("unknown or not yet implemented screen %q", name)
	}
	if err := app.Init(nil); err != nil {
		return err
	}
	w, h := int32(fbW*shotScale), int32(fbH*shotScale)
	app.SetViewport(w, h, 0, 0, w, h)
	app.Frame(0)
	img := upscale(app.Framebuffer(), shotScale)
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	f, err := os.Create(out)
	if err != nil {
		return err
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	fmt.Printf("wrote %s (%dx%d)\n", out, img.Rect.Dx(), img.Rect.Dy())
	return nil
}

// upscale 把 480×270 RGBA 帧缓冲按整数倍最近邻放大（不改变任何像素颜色）。
func upscale(fb []byte, s int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, fbW*s, fbH*s))
	for y := 0; y < fbH*s; y++ {
		for x := 0; x < fbW*s; x++ {
			src := ((y/s)*fbW + x/s) * bytesPerPix
			dst := img.PixOffset(x, y)
			copy(img.Pix[dst:dst+bytesPerPix], fb[src:src+bytesPerPix])
		}
	}
	return img
}
