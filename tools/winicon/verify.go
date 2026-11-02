package main

import (
	"bytes"
	"debug/pe"
	"encoding/binary"
	"errors"
	"fmt"
)

var pngMagic = []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}

// rsrcReader 在一段 .rsrc 数据上按资源目录查找。base = 数据项 OffsetToData 的基准（exe 中为 .rsrc 的 RVA）。
type rsrcReader struct {
	data []byte
	base uint32
}

func (r rsrcReader) u16(off uint32) (uint16, error) {
	if int(off)+2 > len(r.data) {
		return 0, errors.New("资源目录越界")
	}
	return binary.LittleEndian.Uint16(r.data[off:]), nil
}

func (r rsrcReader) u32(off uint32) (uint32, error) {
	if int(off)+4 > len(r.data) {
		return 0, errors.New("资源目录越界")
	}
	return binary.LittleEndian.Uint32(r.data[off:]), nil
}

// child 在 dirOff 处的目录里找 id，返回目标偏移和是否为子目录；id = 0 时取第一项。
func (r rsrcReader) child(dirOff, id uint32) (uint32, bool, error) {
	named, err := r.u16(dirOff + 12)
	if err != nil {
		return 0, false, err
	}
	ids, err := r.u16(dirOff + 14)
	if err != nil {
		return 0, false, err
	}
	for i := uint32(0); i < uint32(named)+uint32(ids); i++ {
		e := dirOff + dirSize + dirEntrySize*i
		name, err := r.u32(e)
		if err != nil {
			return 0, false, err
		}
		target, err := r.u32(e + 4)
		if err != nil {
			return 0, false, err
		}
		if id == 0 || name == id {
			return target &^ subdirFlag, target&subdirFlag != 0, nil
		}
	}
	return 0, false, fmt.Errorf("资源目录中没有 id %d", id)
}

// lookup 取 类型 / id / 第一个语言 的数据。
func (r rsrcReader) lookup(typ, id uint32) ([]byte, error) {
	typeDir, isDir, err := r.child(0, typ)
	if err != nil || !isDir {
		return nil, fmt.Errorf("没有资源类型 %d", typ)
	}
	nameDir, isDir, err := r.child(typeDir, id)
	if err != nil || !isDir {
		return nil, fmt.Errorf("类型 %d 下没有 id %d", typ, id)
	}
	de, isDir, err := r.child(nameDir, 0)
	if err != nil || isDir {
		return nil, fmt.Errorf("类型 %d / id %d 下没有语言数据项", typ, id)
	}
	rva, err := r.u32(de)
	if err != nil {
		return nil, err
	}
	size, err := r.u32(de + 4)
	if err != nil {
		return nil, err
	}
	if rva < r.base || int(rva-r.base)+int(size) > len(r.data) {
		return nil, fmt.Errorf("类型 %d / id %d 的数据地址 %#x 不在 .rsrc 内（重定位未生效？）", typ, id, rva)
	}
	return r.data[rva-r.base : rva-r.base+size], nil
}

// checkIcons 检查资源里有 1 个图标组，组内条目与 sizes 一致，每个 RT_ICON 都存在且格式正确。
func checkIcons(r rsrcReader) error {
	grp, err := r.lookup(rtGroupIcon, groupID)
	if err != nil {
		return err
	}
	le := binary.LittleEndian
	if len(grp) < 6 || le.Uint16(grp[2:]) != 1 {
		return errors.New("RT_GROUP_ICON 头不对")
	}
	n := int(le.Uint16(grp[4:]))
	if n != len(sizes) || len(grp) != 6+14*n {
		return fmt.Errorf("图标组有 %d 个尺寸，应为 %d", n, len(sizes))
	}
	for i := 0; i < n; i++ {
		e := grp[6+14*i:]
		w := int(e[0])
		if w == 0 {
			w = pngLimit
		}
		if w != sizes[i] {
			return fmt.Errorf("图标组第 %d 项宽 %d，应为 %d", i, w, sizes[i])
		}
		id := uint32(le.Uint16(e[12:]))
		data, err := r.lookup(rtIcon, id)
		if err != nil {
			return err
		}
		if uint32(len(data)) != le.Uint32(e[8:]) {
			return fmt.Errorf("图标 %d 大小 %d，组内记录 %d", id, len(data), le.Uint32(e[8:]))
		}
		switch {
		case w >= pngLimit:
			if !bytes.HasPrefix(data, pngMagic) {
				return fmt.Errorf("%d 像素图标应为 PNG", w)
			}
		default:
			if len(data) < bmpHeaderSize || le.Uint32(data) != bmpHeaderSize || int(le.Uint32(data[4:])) != w {
				return fmt.Errorf("%d 像素图标的 DIB 头不对", w)
			}
		}
	}
	return nil
}

// verifyExe 读回 exe 的 .rsrc 节检查图标资源（链接器已把节内偏移重定位为 RVA）。
func verifyExe(path string) error {
	f, err := pe.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	sec := f.Section(".rsrc")
	if sec == nil {
		return fmt.Errorf("%s 没有 .rsrc 节（图标资源未链接进去）", path)
	}
	data, err := sec.Data()
	if err != nil {
		return err
	}
	if err := checkIcons(rsrcReader{data: data, base: sec.VirtualAddress}); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	fmt.Printf("[winicon] %s 图标资源 OK（%d 个尺寸）\n", path, len(sizes))
	return nil
}
