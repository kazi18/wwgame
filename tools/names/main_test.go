package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// config/names.json 必须与 resource/name.xml 的清洗结果完全一致（生成物未过期）。
func TestNamesUpToDate(t *testing.T) {
	root, err := findRoot()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(root, nameXML))
	if err != nil {
		t.Fatal(err)
	}
	column, err := ReadNameColumn(raw)
	if err != nil {
		t.Fatal(err)
	}
	names, _ := CleanNames(column)
	want, err := EncodeNames(names)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(root, namesJSON))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("config/names.json 已过期，请运行 go generate ./...")
	}
}

func TestCleanAndCheck(t *testing.T) {
	names, dups := CleanNames([]string{" 豆豆 ", "", "豆豆", "球球"})
	if len(names) != 2 || names[0] != "豆豆" || names[1] != "球球" || len(dups) != 1 {
		t.Fatalf("CleanNames = %v, dups %v", names, dups)
	}
	if err := CheckNames([]string{"四个字名"}, Limits{MinPool: 1, MaxLen: 3}); err == nil {
		t.Fatal("超过 3 个字应报错")
	}
	if err := CheckNames([]string{"豆豆"}, Limits{MinPool: 2, MaxLen: 3}); err == nil {
		t.Fatal("名字池不足应报错")
	}
}

func TestReadNameColumnRejectsWrongField(t *testing.T) {
	xmlText := `<Root><TResHeadAll><x>1</x></TResHeadAll><Row><nick>a</nick></Row></Root>`
	if _, err := ReadNameColumn([]byte(xmlText)); err == nil {
		t.Fatal("字段名不是 name 时应报错")
	}
}
