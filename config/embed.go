// Package config 内嵌运行时配置 JSON（spec 2.8、4.3）。
//
// names.json 由 tools/names 从 resource/name.xml 生成，不手改；其余文件手写。
package config

//go:generate go run ../tools/names

import (
	"embed"
	"io/fs"
)

// FS 内嵌 config/ 下全部 JSON。
//
//go:embed *.json
var FS embed.FS

// Files 返回 文件名 → 内容，供 core.LoadConfig 使用。
func Files() (map[string][]byte, error) {
	entries, err := fs.ReadDir(FS, ".")
	if err != nil {
		return nil, err
	}
	out := make(map[string][]byte, len(entries))
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		b, err := fs.ReadFile(FS, e.Name())
		if err != nil {
			return nil, err
		}
		out[e.Name()] = b
	}
	return out, nil
}
