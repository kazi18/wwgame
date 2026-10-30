package main

import (
	"errors"
	"fmt"
)

// 最小 wasm 二进制解析：只读类型段、导入段、导出段（B-2 用）。

const (
	secType   = 1
	secImport = 2
	secExport = 7

	kindFunc   = 0
	kindTable  = 1
	kindMemory = 2
	kindGlobal = 3

	funcTypeTag  = 0x60
	limitsHasMax = 0x01
)

var wasmMagic = []byte{0x00, 0x61, 0x73, 0x6d, 0x01, 0x00, 0x00, 0x00}

type funcType struct {
	params  []byte
	results []byte
}

type wasmImport struct {
	module string
	name   string
	kind   byte
	typ    funcType // 只对函数导入有效
}

type wasmExport struct {
	name string
	kind byte
}

type wasmInfo struct {
	imports []wasmImport
	exports []wasmExport
}

type reader struct {
	b   []byte
	pos int
	err error
}

var errEOF = errors.New("wasm: unexpected end of data")

func (r *reader) byte() byte {
	if r.err != nil {
		return 0
	}
	if r.pos >= len(r.b) {
		r.err = errEOF
		return 0
	}
	c := r.b[r.pos]
	r.pos++
	return c
}

func (r *reader) u32() uint32 {
	var v uint32
	for shift := uint(0); shift < 35; shift += 7 {
		c := r.byte()
		v |= uint32(c&0x7f) << shift
		if c < 0x80 {
			return v
		}
	}
	if r.err == nil {
		r.err = errors.New("wasm: bad LEB128")
	}
	return v
}

func (r *reader) bytes(n int) []byte {
	if r.err != nil {
		return nil
	}
	if n < 0 || r.pos+n > len(r.b) {
		r.err = errEOF
		return nil
	}
	s := r.b[r.pos : r.pos+n]
	r.pos += n
	return s
}

func (r *reader) name() string { return string(r.bytes(int(r.u32()))) }

func (r *reader) limits() {
	flags := r.byte()
	r.u32()
	if flags&limitsHasMax != 0 {
		r.u32()
	}
}

func parseWasm(b []byte) (*wasmInfo, error) {
	if len(b) < len(wasmMagic) || string(b[:len(wasmMagic)]) != string(wasmMagic) {
		return nil, errors.New("wasm: bad magic / version")
	}
	r := &reader{b: b, pos: len(wasmMagic)}
	var types []funcType
	var importTypeIdx []uint32
	info := &wasmInfo{}
	for r.pos < len(b) && r.err == nil {
		id := r.byte()
		size := int(r.u32())
		body := r.bytes(size)
		if r.err != nil {
			break
		}
		s := &reader{b: body}
		switch id {
		case secType:
			n := s.u32()
			for i := uint32(0); i < n && s.err == nil; i++ {
				if s.byte() != funcTypeTag {
					return nil, errors.New("wasm: bad func type")
				}
				p := s.bytes(int(s.u32()))
				q := s.bytes(int(s.u32()))
				types = append(types, funcType{params: p, results: q})
			}
		case secImport:
			n := s.u32()
			for i := uint32(0); i < n && s.err == nil; i++ {
				im := wasmImport{module: s.name(), name: s.name(), kind: s.byte()}
				switch im.kind {
				case kindFunc:
					importTypeIdx = append(importTypeIdx, s.u32())
				case kindTable:
					s.byte()
					s.limits()
				case kindMemory:
					s.limits()
				case kindGlobal:
					s.byte()
					s.byte()
				default:
					return nil, fmt.Errorf("wasm: unknown import kind %d", im.kind)
				}
				info.imports = append(info.imports, im)
			}
		case secExport:
			n := s.u32()
			for i := uint32(0); i < n && s.err == nil; i++ {
				ex := wasmExport{name: s.name(), kind: s.byte()}
				s.u32()
				info.exports = append(info.exports, ex)
			}
		}
		if s.err != nil {
			return nil, s.err
		}
	}
	if r.err != nil {
		return nil, r.err
	}
	fi := 0
	for i := range info.imports {
		if info.imports[i].kind != kindFunc {
			continue
		}
		idx := importTypeIdx[fi]
		fi++
		if int(idx) >= len(types) {
			return nil, fmt.Errorf("wasm: import %s type index %d out of range", info.imports[i].name, idx)
		}
		info.imports[i].typ = types[idx]
	}
	return info, nil
}
