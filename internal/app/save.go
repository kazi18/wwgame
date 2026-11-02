package app

import (
	"encoding/json"
	"unicode/utf8"
)

// 存档（spec 4.5）：{"version":3,"game":...,"ui":{...}}，整个字符串只含 ASCII。
const saveVersion = 3 // v2.2（4.5）

// uiState 是不影响规则的界面状态。Clicks 只给 S1 测试画面用（ASSUMPTIONS A47）。
type uiState struct {
	LedgerSeenDay int32 `json:"ledgerSeenDay"`
	NewsSeenDay   int32 `json:"newsSeenDay"`
	Grain         bool  `json:"grain"`
	Clicks        int32 `json:"clicks"`
}

func defaultUI() uiState { return uiState{Grain: true} }

type saveFile struct {
	Version int32           `json:"version"`
	Game    json.RawMessage `json:"game"` // S1：null（core.ToJSON 在 S3 实现，S7 接入）
	UI      uiState         `json:"ui"`
}

var jsonNull = json.RawMessage("null")

// parseSave 解析存档；为空、格式错误或 version 不匹配时丢弃，返回默认界面状态（4.5：不做迁移）。
func parseSave(b []byte) (uiState, bool) {
	if len(b) == 0 {
		return defaultUI(), false
	}
	var f saveFile
	if err := json.Unmarshal(b, &f); err != nil || f.Version != saveVersion {
		return defaultUI(), false
	}
	return f.UI, true
}

func encodeSave(ui uiState) []byte {
	b, err := json.Marshal(saveFile{Version: saveVersion, Game: jsonNull, UI: ui})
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
