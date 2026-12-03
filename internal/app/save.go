package app

// 存档（spec 4.5）：{"version":3,"game":{...ToJSON(GameState)...},"ui":{...}}，只含 ASCII。
// S7 起 game 是正式对局；损坏 / 版本不符 / game 为 null 一律整份丢弃（ASSUMPTIONS A145）。

import (
	"encoding/json"
	"unicode/utf8"

	"wwgame/internal/core"
)

const saveVersion = 3 // v2.2（4.5）

// uiState 是不影响规则的界面状态（账本 / 晨报看过没有、颗粒质感开关）。
type uiState struct {
	LedgerSeenDay int32 `json:"ledgerSeenDay"`
	NewsSeenDay   int32 `json:"newsSeenDay"`
	Grain         bool  `json:"grain"`
}

func defaultUI() uiState { return uiState{Grain: true} }

type saveFile struct {
	Version int32           `json:"version"`
	Game    json.RawMessage `json:"game"`
	UI      uiState         `json:"ui"`
}

var jsonNull = json.RawMessage("null")

// parseSave 解析存档；为空 / 格式错误 / 版本不符 / game 缺失或损坏时丢弃，回到开局页。
func parseSave(b []byte) (core.GameState, uiState, bool) {
	if len(b) == 0 {
		return core.GameState{}, defaultUI(), false
	}
	var f saveFile
	if err := json.Unmarshal(b, &f); err != nil || f.Version != saveVersion {
		return core.GameState{}, defaultUI(), false
	}
	if len(f.Game) == 0 || string(f.Game) == "null" {
		return core.GameState{}, defaultUI(), false
	}
	game, err := core.FromJSON(f.Game)
	if err != nil || game.Phase == "" {
		return core.GameState{}, defaultUI(), false
	}
	return game, f.UI, true
}

// encodeSave 由 app 层组装：game 来自 core.ToJSON，ui 是不影响规则的界面状态。
func encodeSave(game *core.GameState, ui uiState) []byte {
	raw := jsonNull
	if game != nil {
		if b := core.ToJSON(game); len(b) > 0 {
			raw = b
		}
	}
	b, err := json.Marshal(saveFile{Version: saveVersion, Game: raw, UI: ui})
	if err != nil {
		return nil
	}
	return asciiJSON(b)
}

// asciiJSON 把 JSON 中的非 ASCII 字符转义为 \uXXXX（超出 BMP 的用代理对）。
func asciiJSON(b []byte) []byte {
	ascii := true
	for _, c := range b {
		if c >= utf8.RuneSelf {
			ascii = false
			break
		}
	}
	if ascii {
		return b
	}
	const hex = "0123456789abcdef"
	out := make([]byte, 0, len(b)+len(b)/2)
	put := func(u rune) {
		out = append(out, '\\', 'u', hex[u>>12&0xf], hex[u>>8&0xf], hex[u>>4&0xf], hex[u&0xf])
	}
	for len(b) > 0 {
		r, n := utf8.DecodeRune(b)
		b = b[n:]
		switch {
		case r < utf8.RuneSelf:
			out = append(out, byte(r))
		case r > 0xffff:
			r -= 0x10000
			put(0xd800 + (r>>10)&0x3ff)
			put(0xdc00 + r&0x3ff)
		default:
			put(r)
		}
	}
	return out
}
