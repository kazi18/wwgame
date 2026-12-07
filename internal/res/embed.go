// Package res 内嵌 go generate 生成的二进制资源（spec 2.3、2.8）。生成物进版本库。
package res

//go:generate go run ../../tools/bakefont
//go:generate go run ../../tools/winicon
//go:generate go run ../../tools/packassets
// tools/winicon 的产物在 cmd/wwgame/（Windows 图标）；cmd/wwgame 只在 windows 下编译，go generate 读不到那里的指令，所以挂在这里。
// tools/packassets 的 B-6 检查也在这一步执行：素材不合规会直接让 go generate（以及 tools/build all）失败。

import _ "embed"

// FontBin 是 tools/bakefont 生成的 1 位位图字体（格式见 tools/bakefont）。
//
//go:embed font.bin
var FontBin []byte

// AtlasBin 是 tools/packassets 生成的 4 位索引图集（格式见 spec 5.6 / ASSUMPTIONS A180）。
// assets_src/ 为空时它只有 8 字节头部，运行时全部回退占位图。
//
//go:embed atlas.bin
var AtlasBin []byte
