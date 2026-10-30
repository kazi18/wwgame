// Package res 内嵌 go generate 生成的二进制资源（spec 2.3、2.8）。生成物进版本库。
package res

//go:generate go run ../../tools/bakefont

import _ "embed"

// FontBin 是 tools/bakefont 生成的 1 位位图字体（格式见 tools/bakefont）。
//
//go:embed font.bin
var FontBin []byte
