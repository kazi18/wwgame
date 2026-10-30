// Command names 把 resource/name.xml 转成 config/names.json（spec 2.8、4.3）。
//
// 规则：去首尾空格、跳过空行；重复的名字只保留第 1 个并打印警告；
// 名字超过 balance.nameMaxLen 个字、或去重后少于 balance.namesMinPool 个时报错。
// 挂在 config/embed.go 的 //go:generate 上。
package main

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

const (
	nameXML    = "resource/name.xml"
	namesJSON  = "config/names.json"
	balanceCfg = "config/balance.json"
	headTag    = "TResHeadAll"
	nameField  = "name"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "[names] 错误：", err)
		os.Exit(1)
	}
}

func run() error {
	root, err := findRoot()
	if err != nil {
		return err
	}
	limits, err := readLimits(filepath.Join(root, balanceCfg))
	if err != nil {
		return err
	}
	raw, err := os.ReadFile(filepath.Join(root, nameXML))
	if err != nil {
		return err
	}
	column, err := ReadNameColumn(raw)
	if err != nil {
		return err
	}
	names, dups := CleanNames(column)
	for _, d := range dups {
		fmt.Fprintf(os.Stderr, "[names] 警告：重复的名字 %q 只保留 1 个\n", d)
	}
	if err := CheckNames(names, limits); err != nil {
		return err
	}
	out, err := EncodeNames(names)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(root, namesJSON), out, 0o644); err != nil {
		return err
	}
	fmt.Printf("[names] 已写入 %d 个名字 → %s\n", len(names), namesJSON)
	return nil
}

// Limits 是 balance.json 中与名字池有关的两个键。
type Limits struct {
	MinPool int `json:"namesMinPool"`
	MaxLen  int `json:"nameMaxLen"`
}

func readLimits(path string) (Limits, error) {
	var l Limits
	b, err := os.ReadFile(path)
	if err != nil {
		return l, err
	}
	if err := json.Unmarshal(b, &l); err != nil {
		return l, fmt.Errorf("%s: %w", path, err)
	}
	if l.MinPool <= 0 || l.MaxLen <= 0 {
		return l, fmt.Errorf("%s 缺少 namesMinPool / nameMaxLen", path)
	}
	return l, nil
}

// ReadNameColumn 读取 TRes 风格 xml：跳过 TResHeadAll，根节点下其余每个子元素是一行，取其中的 <name>。
func ReadNameColumn(raw []byte) ([]string, error) {
	dec := xml.NewDecoder(bytes.NewReader(raw))
	depth := 0
	var column []string
	inHead := false
	inRow := false
	rowHasName := false
	field := ""
	var text strings.Builder
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			depth++
			switch {
			case depth == 2:
				inHead = t.Name.Local == headTag
				inRow = !inHead
				rowHasName = false
			case depth == 3 && inRow:
				field = t.Name.Local
				text.Reset()
			}
		case xml.CharData:
			if depth == 3 && inRow {
				text.Write(t)
			}
		case xml.EndElement:
			if depth == 3 && inRow && field == nameField {
				column = append(column, text.String())
				rowHasName = true
			}
			if depth == 2 && inRow && !rowHasName {
				return nil, fmt.Errorf("第 %d 行没有 <%s> 字段（表头应为 %q）", len(column)+1, nameField, nameField)
			}
			if depth == 2 {
				inHead, inRow = false, false
			}
			depth--
		}
	}
	return column, nil
}

// CleanNames：trim、去空行、去重（保留首次出现）。返回清洗结果与重复项。
func CleanNames(column []string) (names, dups []string) {
	seen := map[string]bool{}
	for _, raw := range column {
		n := strings.TrimSpace(raw)
		if n == "" {
			continue
		}
		if seen[n] {
			dups = append(dups, n)
			continue
		}
		seen[n] = true
		names = append(names, n)
	}
	return names, dups
}

// CheckNames 检查每个名字的字数和名字池大小。
func CheckNames(names []string, l Limits) error {
	var bad []string
	for _, n := range names {
		if utf8.RuneCountInString(n) > l.MaxLen {
			bad = append(bad, n)
		}
	}
	if len(bad) > 0 {
		return fmt.Errorf("以下名字超过 %d 个字：%s", l.MaxLen, strings.Join(bad, "、"))
	}
	if len(names) < l.MinPool {
		return fmt.Errorf("名字池只有 %d 个，至少需要 %d 个", len(names), l.MinPool)
	}
	return nil
}

// EncodeNames 输出缩进 2 格的 JSON 数组（UTF-8，不转义 HTML），末尾带换行。
func EncodeNames(names []string) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if names == nil {
		names = []string{}
	}
	if err := enc.Encode(names); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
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
