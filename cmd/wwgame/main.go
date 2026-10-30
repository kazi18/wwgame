//go:build windows

// Command wwgame 是 Windows 桌面 demo 的外壳（spec 2.10）。
//
// 只用 Ebitengine 的窗口、图像上传、绘制一张图、鼠标、键盘；不用文字、矢量、着色器、音频。
// 只调用 internal/app 的 Host 接口（2.6），不绘制任何像素：画面外只用 #1b1420 清屏。
// 存档：exe 同目录下 save/save.json。
package main

import (
	"errors"
	"image/color"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"wwgame/internal/app"
)

const (
	fbW, fbH     = 480, 270
	windowScale  = 3 // 默认窗口 1440×810（3 倍）
	pointerDown  = 0
	pointerMove  = 1
	pointerUp    = 2
	saveDirName  = "save"
	saveFileName = "save.json"
	windowTitle  = "wwgame"
)

var clearColor = color.RGBA{R: 0x1b, G: 0x14, B: 0x20, A: 0xff}

type shell struct {
	img       *ebiten.Image
	savePath  string
	physW     int
	physH     int
	lastX     int
	lastY     int
	hasCursor bool
	last      time.Time
}

func (g *shell) Update() error {
	x, y := ebiten.CursorPosition()
	switch {
	case inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft):
		app.Pointer(pointerDown, int32(x), int32(y))
	case inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft):
		app.Pointer(pointerUp, int32(x), int32(y))
	case !g.hasCursor || x != g.lastX || y != g.lastY:
		app.Pointer(pointerMove, int32(x), int32(y))
	}
	g.lastX, g.lastY, g.hasCursor = x, y, true

	closing := ebiten.IsWindowBeingClosed()
	if app.SaveDirty() {
		if err := writeSave(g.savePath, app.SaveData()); err != nil {
			log.Printf("save failed: %v", err)
		} else {
			app.SaveAck()
		}
	}
	if closing {
		return ebiten.Termination
	}
	return nil
}

func (g *shell) Draw(screen *ebiten.Image) {
	now := time.Now()
	dt := int32(0)
	if !g.last.IsZero() {
		dt = int32(now.Sub(g.last) / time.Millisecond)
	}
	g.last = now
	app.Frame(dt)

	g.img.WritePixels(app.Framebuffer())
	screen.Fill(clearColor)
	bx, by, bw, _ := app.BlitRect()
	s := float64(bw) / fbW
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterNearest}
	op.GeoM.Scale(s, s)
	op.GeoM.Translate(float64(bx), float64(by))
	screen.DrawImage(g.img, op)
}

// Layout 返回物理像素尺寸（乘以 DeviceScaleFactor），并在尺寸变化时更新视口。
func (g *shell) Layout(outsideW, outsideH int) (int, int) {
	f := ebiten.Monitor().DeviceScaleFactor()
	w, h := int(float64(outsideW)*f), int(float64(outsideH)*f)
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	if w != g.physW || h != g.physH {
		g.physW, g.physH = w, h
		app.SetViewport(int32(w), int32(h), 0, 0, int32(w), int32(h))
	}
	return w, h
}

func savePath() string {
	exe, err := os.Executable()
	if err != nil {
		return filepath.Join(saveDirName, saveFileName)
	}
	return filepath.Join(filepath.Dir(exe), saveDirName, saveFileName)
}

func readSave(path string) []byte {
	b, err := os.ReadFile(path)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			log.Printf("read save failed: %v", err)
		}
		return nil
	}
	return b
}

// writeSave 先写临时文件再改名，避免写到一半时崩溃损坏存档。
func writeSave(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func main() {
	g := &shell{img: ebiten.NewImage(fbW, fbH), savePath: savePath()}
	if err := app.Init(readSave(g.savePath)); err != nil {
		log.Fatal(err)
	}
	ebiten.SetWindowTitle(windowTitle)
	ebiten.SetWindowSize(fbW*windowScale, fbH*windowScale)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowClosingHandled(true)
	if err := ebiten.RunGame(g); err != nil && !errors.Is(err, ebiten.Termination) {
		log.Fatal(err)
	}
}
