//go:build windows || darwin

// Command wwgame 是 Windows / macOS 桌面 demo 的外壳（spec 2.10）。
//
// 只用 Ebitengine 的窗口、图像上传、绘制一张图、鼠标、键盘；不用文字、矢量、着色器、音频。
// 只调用 internal/app 的 Host 接口（2.6），不绘制任何像素：画面外只用 #1b1420 清屏。
// 存档：exe 同目录下 save/save.json。
// 图标：窗口 / 任务栏用内嵌的 icons/*.png（SetWindowIcon）；exe 文件图标来自 rsrc_windows_amd64.syso。
// 两者都由 tools/winicon 从 icon/wwgame.png 生成。
package main

import (
	"embed"
	"errors"
	"image"
	"image/color"
	"image/png"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"wwgame/internal/app"
)

//go:embed icons/*.png
var iconFS embed.FS

// windowIcons 解码内嵌的各尺寸图标，交给系统挑选合适的尺寸。
func windowIcons() []image.Image {
	paths, err := fs.Glob(iconFS, "icons/*.png")
	if err != nil {
		return nil
	}
	var out []image.Image
	for _, p := range paths {
		f, err := iconFS.Open(p)
		if err != nil {
			continue
		}
		img, err := png.Decode(f)
		f.Close()
		if err == nil {
			out = append(out, img)
		}
	}
	return out
}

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
	img         *ebiten.Image
	savePath    string
	physW       int
	physH       int
	lastX       int
	lastY       int
	hasCursor   bool
	showRegions bool
	last        time.Time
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

	// F1 显示 5.2 的区域框、F5 从磁盘重载 config/（2.10）；只转发输入，不绘制像素。
	if inpututil.IsKeyJustPressed(ebiten.KeyF1) {
		g.showRegions = !g.showRegions
		app.DebugScreen("", g.showRegions)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyF5) {
		reloadConfig()
	}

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

func parseSeed(s string, seed *uint32, ok *bool) {
	v, err := strconv.ParseUint(s, 10, 32)
	if err != nil {
		return
	}
	*seed, *ok = uint32(v), true
}

// reloadConfig 是 F5 的调试路径（A186）：平台层读取 config/*.json，把字节交给 app，
// app 重建配置 / 布局 / 质感表并刷新 ViewModel；字体仍是内嵌的 font.bin。
func reloadConfig() {
	files := map[string][]byte{}
	entries, err := os.ReadDir("config")
	if err != nil {
		log.Printf("reload config: %v", err)
		return
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		b, err := os.ReadFile(filepath.Join("config", e.Name()))
		if err != nil {
			log.Printf("reload config: %v", err)
			return
		}
		files[e.Name()] = b
	}
	if !app.DebugReloadConfig(files) {
		log.Print("reload config: invalid config")
	}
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
	seed, hasSeed := uint32(0), false
	args := os.Args[1:]
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--show-regions":
			g.showRegions = true
		case strings.HasPrefix(args[i], "--seed="):
			parseSeed(strings.TrimPrefix(args[i], "--seed="), &seed, &hasSeed)
		case args[i] == "--seed" && i+1 < len(args):
			i++
			parseSeed(args[i], &seed, &hasSeed)
		}
	}
	if err := app.Init(readSave(g.savePath)); err != nil {
		log.Fatal(err)
	}
	if hasSeed {
		app.StartSeed(seed) // 2.10：跳过开局页直接开局（A154）
	}
	app.DebugScreen("", g.showRegions)
	ebiten.SetWindowTitle(windowTitle)
	if icons := windowIcons(); len(icons) > 0 {
		ebiten.SetWindowIcon(icons)
	}
	ebiten.SetWindowSize(fbW*windowScale, fbH*windowScale)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowClosingHandled(true)
	if err := ebiten.RunGame(g); err != nil && !errors.Is(err, ebiten.Termination) {
		log.Fatal(err)
	}
}
