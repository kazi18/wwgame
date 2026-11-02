// Package res 内嵌 go generate 生成的二进制资源（spec 2.3、2.8）。生成物进版本库。
package res

//go:generate go run ../../tools/bakefont
//go:generate go run ../../tools/winicon
// tools/winicon 的产物在 cmd/wwgame/（Windows 图标）；cmd/wwgame 只在 windows 下编译，go generate 读不到那里的指令，所以挂在这里。

import _ "embed"

// FontBin 是 tools/bakefont 生成的 1 位位图字体（格式见 tools/bakefont）。
//
//go:embed font.bin
var FontBin []byte
