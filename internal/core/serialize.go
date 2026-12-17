package core

// 序列化（spec 2.5、D-8）：internal/core 中只有本文件可以 import encoding/json。

import (
	"bytes"
	"encoding/json"
	"errors"
	"hash/fnv"
	"unicode/utf8"
)

const (
	fileBalance = "balance.json"
	fileBreeds  = "breeds.json"
	fileTraits  = "traits.json"
	fileDrinks  = "drinks.json"
	fileCoffees = "coffees.json"
	fileSeasons = "seasons.json"
	fileNews    = "news.json"
	fileEvents  = "events.json"
	fileTells   = "tells.json"
	fileGuests  = "guests.json"
	fileLines   = "lines.json"
	fileUI      = "ui.json"
	fileNames   = "names.json"

	errConfigMissing = "config: missing file "
	errConfigPrefix  = "config: "
)

// LoadConfig 解析 文件名 → JSON 内容。除 ui.json（只取 core 需要的键）外，未知字段一律报错。
func LoadConfig(files map[string][]byte) (Config, error) {
	var c Config
	strict := []struct {
		name string
		dst  any
	}{
		{fileBalance, &c.Balance},
		{fileBreeds, &c.Breeds},
		{fileTraits, &c.Traits},
		{fileDrinks, &c.Drinks},
		{fileCoffees, &c.Coffees},
		{fileSeasons, &c.Seasons},
		{fileNews, &c.News},
		{fileEvents, &c.Events},
		{fileTells, &c.Tells},
		{fileGuests, &c.Guests},
		{fileLines, &c.Lines},
		{fileNames, &c.Names},
	}
	for _, f := range strict {
		b, ok := files[f.name]
		if !ok {
			return Config{}, errors.New(errConfigMissing + f.name)
		}
		dec := json.NewDecoder(bytes.NewReader(b))
		dec.DisallowUnknownFields()
		if err := dec.Decode(f.dst); err != nil {
			return Config{}, errors.New(errConfigPrefix + f.name + ": " + err.Error())
		}
	}
	b, ok := files[fileUI]
	if !ok {
		return Config{}, errors.New(errConfigMissing + fileUI)
	}
	if err := json.Unmarshal(b, &c.UI); err != nil {
		return Config{}, errors.New(errConfigPrefix + fileUI + ": " + err.Error())
	}
	return c, nil
}

// ToJSON 序列化状态，只含 ASCII（非 ASCII 转义为 \uXXXX，超出 BMP 的用代理对）。
// encoding/json 序列化 map 时按键排序，结果确定（D-5）。序列化失败（如出现 NaN）时返回 nil。
func ToJSON(s *GameState) []byte {
	b, err := json.Marshal(s)
	if err != nil {
		return nil
	}
	return asciiEscape(b)
}

// FromJSON 反序列化状态。
func FromJSON(b []byte) (GameState, error) {
	var s GameState
	if err := json.Unmarshal(b, &s); err != nil {
		return GameState{}, err
	}
	return s, nil
}

// StateHash = FNV-1a 64 of ToJSON（B-3）。
func StateHash(s *GameState) uint64 {
	h := fnv.New64a()
	_, _ = h.Write(ToJSON(s))
	return h.Sum64()
}

const (
	hexDigits      = "0123456789abcdef"
	hexShift3      = 12
	hexShift2      = 8
	hexShift1      = 4
	hexNibbleMask  = 0xf
	surrogateBase  = 0x10000
	surrogateHigh  = 0xd800
	surrogateLow   = 0xdc00
	surrogateShift = 10
	surrogateMask  = 0x3ff
	maxBMP         = 0xffff
	escapeLen      = 6
)

func asciiEscape(b []byte) []byte {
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
	out := make([]byte, 0, len(b)+len(b)/escapeLen)
	put := func(u rune) {
		out = append(out, '\\', 'u',
			hexDigits[u>>hexShift3&hexNibbleMask], hexDigits[u>>hexShift2&hexNibbleMask],
			hexDigits[u>>hexShift1&hexNibbleMask], hexDigits[u&hexNibbleMask])
	}
	for len(b) > 0 {
		r, n := utf8.DecodeRune(b)
		b = b[n:]
		switch {
		case r < utf8.RuneSelf:
			out = append(out, byte(r))
		case r > maxBMP:
			r -= surrogateBase
			put(surrogateHigh + (r>>surrogateShift)&surrogateMask)
			put(surrogateLow + r&surrogateMask)
		default:
			put(r)
		}
	}
	return out
}
