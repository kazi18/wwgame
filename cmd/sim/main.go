// Command sim 是命令行工具 ww_sim（spec 2.4）：expected / random / batch / hash / screenshot。
//
// screenshot 支持 2.10 的 8 张静态画面与 --show-regions（S6）；batch 在 S10。
// cmd/ 下不得出现非 ASCII 字符串字面量（B-7），所以输出全部用英文。
package main

import (
	"errors"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strconv"

	"wwgame/internal/app"
)

const (
	fbW, fbH    = 480, 270
	shotScale   = 2
	exitUsage   = 2
	bytesPerPix = 4
)

const flagShowRegions = "--show-regions"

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
	fmt.Fprintln(os.Stderr, "usage: ww_sim screenshot <screen> <out.png> [--show-regions]")
	fmt.Fprintln(os.Stderr, "       ww_sim expected --fixture <json>")
	fmt.Fprintln(os.Stderr, "       ww_sim random --seed N --weeks W")
	fmt.Fprintln(os.Stderr, "       ww_sim hash --seed N --weeks W      (16 hex digits)")
	fmt.Fprintln(os.Stderr, "       ww_sim batch ...                    (not implemented yet)")
	os.Exit(exitUsage)
}

// screenshot 通过 Host 接口出图：Init → DebugScreen → SetViewport(960×540) → Frame(0)，
// 再把帧缓冲按 2 倍最近邻放大写成 PNG（ASSUMPTIONS A49、A136）。
func screenshot(args []string) error {
	if len(args) < 2 || len(args) > 5 {
		return errors.New("usage: screenshot <screen> <out.png> [--show-regions] [--seed N]")
	}
	name, out := args[0], args[1]
	showRegions := false
	seed, hasSeed := uint32(0), false
	for i := 2; i < len(args); i++ {
		switch args[i] {
		case flagShowRegions:
			showRegions = true
		case "--seed":
			if i+1 >= len(args) {
				return errors.New("--seed needs a number")
			}
			i++
			v, err := strconv.ParseUint(args[i], 10, 32)
			if err != nil {
				return fmt.Errorf("bad seed %q", args[i])
			}
			seed, hasSeed = uint32(v), true
		default:
			return fmt.Errorf("unknown option %q", args[i])
		}
	}
	if err := app.Init(nil); err != nil {
		return err
	}
	if hasSeed {
		app.StartSeed(seed)
	}
	if !app.DebugScreen(name, showRegions) {
		return fmt.Errorf("unknown screen %q", name)
	}
	w, h := int32(fbW*shotScale), int32(fbH*shotScale)
	app.SetViewport(w, h, 0, 0, w, h)
	frames := 1
	if name == "flow" {
		frames = 20 // 让打字机 / 访客走入动画走完，便于人工验收
	}
	for i := 0; i < frames; i++ {
		app.Frame(100)
	}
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
