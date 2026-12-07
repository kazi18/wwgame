package app

// 布局装配：从内嵌的 ui.json 读 8 个区域、动画参数与 mock 假数据（静态回归用），
// 把 breeds.json 的品种色映射到 5.5 的 16 色后交给 screens 包。
// S7 起正式流程也复用同一份 Layout（ASSUMPTIONS A138、A140、A146）。

import (
	"errors"

	"wwgame/internal/app/screens"
	"wwgame/internal/core"
	"wwgame/internal/render"
)

// loadDebugUI 接收配置文件字节：Init 用内嵌的 config.Files()，F5 调试重载用磁盘读到的内容（A186）。
func loadDebugUI(cfg *core.Config, files map[string][]byte) (screens.Layout, screens.Mock, error) {
	data, ok := files["ui.json"]
	if !ok {
		return screens.Layout{}, screens.Mock{}, errors.New("config: missing ui.json")
	}
	colors := map[string]render.Color{}
	for _, b := range cfg.Breeds {
		if col, ok := render.ColorByHex(b.Color); ok {
			colors[string(b.ID)] = col
		}
	}
	return screens.ParseUI(data, cfg.Lines, colors, len(cfg.Drinks))
}
