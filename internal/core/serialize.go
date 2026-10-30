package core

// 序列化（spec 2.5、D-8）：internal/core 中只有本文件可以 import encoding/json。

import (
	"bytes"
	"encoding/json"
	"errors"
)

const (
	fileBalance = "balance.json"
	fileBreeds  = "breeds.json"
	fileTraits  = "traits.json"
	fileDrinks  = "drinks.json"
	fileNews    = "news.json"
	fileEvents  = "events.json"
	fileTells   = "tells.json"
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
		{fileNews, &c.News},
		{fileEvents, &c.Events},
		{fileTells, &c.Tells},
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

// ToJSON 序列化状态，只含 ASCII（非 ASCII 转义为 \uXXXX）。S3 实现。
func ToJSON(s *GameState) []byte {
	return nil
}

// FromJSON 反序列化状态。S3 实现。
func FromJSON(b []byte) (GameState, error) {
	return GameState{}, errors.New(ErrNotImplemented)
}

// StateHash = FNV-1a 64 of ToJSON。S3 实现。
func StateHash(s *GameState) uint64 {
	return 0
}
