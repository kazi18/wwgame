// Command winicon 生成 Windows 图标（W1–W4）：
//
//	go run ./tools/winicon                 icon/wwgame.png → cmd/wwgame/icons/icon_{16,32,48,256}.png（窗口 / 任务栏图标）
//	                                       → cmd/wwgame/rsrc_windows_amd64.syso（exe 文件图标资源，链接时自动带上）
//	go run ./tools/winicon verify <exe>    读回构建出的 exe，确认图标资源完整（tools/build win 调用）
//
// 只用标准库。源图原样缩放（面积平均），不改美术（白色圆角保留，W4）。
// 挂在 internal/res/embed.go 的 //go:generate 上；生成物进版本库。
package main

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strconv"
)

const (
	srcIcon  = "icon/wwgame.png"
	iconsDir = "cmd/wwgame/icons"
	sysoFile = "cmd/wwgame/rsrc_windows_amd64.syso"
)

// sizes 是生成的图标尺寸（像素）。≥ 256 的以 PNG 存进 exe 资源，其余存 32 位 DIB。
var sizes = []int{16, 32, 48, 256}

func iconPath(size int) string {
	return filepath.Join(iconsDir, "icon_"+strconv.Itoa(size)+".png")
}

func main() {
	root, err := findRoot()
	if err != nil {
		fail(err)
	}
	switch {
	case len(os.Args) == 1:
		err = generate(root)
	case len(os.Args) == 3 && os.Args[1] == "verify":
		err = verifyExe(os.Args[2])
	default:
		fmt.Fprintln(os.Stderr, "用法：go run ./tools/winicon | go run ./tools/winicon verify <exe>")
		os.Exit(2)
	}
	if err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "[winicon] 错误：", err)
	os.Exit(1)
}

func generate(root string) error {
	src, err := loadPNG(filepath.Join(root, srcIcon))
	if err != nil {
		return err
	}
	if b := src.Bounds(); b.Dx() < sizes[len(sizes)-1] || b.Dy() != b.Dx() {
		return fmt.Errorf("%s 应为正方形且不小于 %d 像素，实际 %dx%d", srcIcon, sizes[len(sizes)-1], b.Dx(), b.Dy())
	}
	if err := os.MkdirAll(filepath.Join(root, iconsDir), 0o755); err != nil {
		return err
	}
	for _, n := range sizes {
		var buf bytes.Buffer
		if err := png.Encode(&buf, Resize(src, n)); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(root, iconPath(n)), buf.Bytes(), 0o644); err != nil {
			return err
		}
	}
	syso, err := BuildSyso(root)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(root, sysoFile), syso, 0o644); err != nil {
		return err
	}
	fmt.Printf("[winicon] %d 个尺寸 → %s/，exe 图标资源 → %s（%d 字节）\n", len(sizes), iconsDir, sysoFile, len(syso))
	return nil
}

func loadPNG(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return img, nil
}

// Resize 用面积平均把 src 缩到 n×n（每个目标像素 = 它覆盖的源像素按覆盖面积加权平均）。
func Resize(src image.Image, n int) *image.NRGBA {
	b := src.Bounds()
	wx := axisWeights(b.Dx(), n)
	wy := axisWeights(b.Dy(), n)
	nrgba := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			nrgba.Set(x, y, src.At(b.Min.X+x, b.Min.Y+y))
		}
	}
	dst := image.NewNRGBA(image.Rect(0, 0, n, n))
	for dy := 0; dy < n; dy++ {
		for dx := 0; dx < n; dx++ {
			var acc [4]float64
			total := 0.0
			for _, py := range wy[dy] {
				for _, px := range wx[dx] {
					w := py.w * px.w
					i := nrgba.PixOffset(px.i, py.i)
					a := float64(nrgba.Pix[i+3]) * w
					acc[0] += float64(nrgba.Pix[i]) * a
					acc[1] += float64(nrgba.Pix[i+1]) * a
					acc[2] += float64(nrgba.Pix[i+2]) * a
					acc[3] += a
					total += w
				}
			}
			o := dst.PixOffset(dx, dy)
			if acc[3] > 0 {
				for c := 0; c < 3; c++ {
					dst.Pix[o+c] = toByte(acc[c] / acc[3])
				}
			}
			dst.Pix[o+3] = toByte(acc[3] / total)
		}
	}
	return dst
}

type weight struct {
	i int
	w float64
}

// axisWeights：目标第 d 格覆盖源区间 [d·s, (d+1)·s)，s = src / n，返回每个源像素的覆盖长度。
func axisWeights(src, n int) [][]weight {
	out := make([][]weight, n)
	s := float64(src) / float64(n)
	for d := 0; d < n; d++ {
		lo, hi := float64(d)*s, float64(d+1)*s
		for i := int(lo); i < src && float64(i) < hi; i++ {
			a, b := float64(i), float64(i+1)
			if a < lo {
				a = lo
			}
			if b > hi {
				b = hi
			}
			if b > a {
				out[d] = append(out[d], weight{i, b - a})
			}
		}
	}
	return out
}

func toByte(v float64) uint8 {
	v += 0.5
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v)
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
			return "", errors.New("找不到 go.mod（请在仓库内运行）")
		}
		dir = parent
	}
}
