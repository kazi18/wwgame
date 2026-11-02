package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"os"
	"path/filepath"
)

// Windows 资源（.rsrc）与 COFF 目标文件（.syso）的最小生成器。
//
// 资源树：RT_ICON(3) / id 1..N / 语言 0x0409，RT_GROUP_ICON(14) / id 1 / 语言 0x0409。
// 数据项的 OffsetToData 写节内偏移，并为每项加一条 IMAGE_REL_AMD64_ADDR32NB 重定位，
// 由 Go 链接器在链接时加上 .rsrc 的 RVA（与 windres / rsrc / go-winres 生成的 .syso 相同）。

const (
	rtIcon      = 3
	rtGroupIcon = 14
	langEnUS    = 0x0409
	groupID     = 1

	dirSize       = 16
	dirEntrySize  = 8
	dataEntrySize = 16
	subdirFlag    = 0x80000000
	blobAlign     = 8

	coffMachineAMD64 = 0x8664
	coffHeaderSize   = 20
	sectionHdrSize   = 40
	relocSize        = 10
	symbolSize       = 18
	relAMD64Addr32NB = 3
	scnInitDataRead  = 0x40000040
	symClassStatic   = 3

	bmpHeaderSize = 40
	pngLimit      = 256 // ≥ 256 的尺寸以 PNG 存储
)

// iconImage 是一个图标尺寸的资源数据。
type iconImage struct {
	size int
	data []byte
}

// BuildSyso 读取已生成的 cmd/wwgame/icons/*.png，组装 .syso。只依赖磁盘上的 PNG，结果确定。
func BuildSyso(root string) ([]byte, error) {
	var imgs []iconImage
	for _, n := range sizes {
		raw, err := os.ReadFile(filepath.Join(root, iconPath(n)))
		if err != nil {
			return nil, err
		}
		img, err := loadPNG(filepath.Join(root, iconPath(n)))
		if err != nil {
			return nil, err
		}
		if b := img.Bounds(); b.Dx() != n || b.Dy() != n {
			return nil, fmt.Errorf("%s 尺寸 %dx%d，应为 %d", iconPath(n), b.Dx(), b.Dy(), n)
		}
		data := raw
		if n < pngLimit {
			data = toDIB(img)
		}
		imgs = append(imgs, iconImage{size: n, data: data})
	}
	rsrc, relocs := buildRsrc(imgs)
	return buildCOFF(rsrc, relocs), nil
}

// toDIB：32 位 BGRA 自下而上 + 全 0 的 AND 掩码（ICO 内的 BITMAPINFOHEADER，高度写 2h）。
func toDIB(img image.Image) []byte {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	maskStride := (w + 31) / 32 * 4
	var buf bytes.Buffer
	le := binary.LittleEndian
	hdr := make([]byte, bmpHeaderSize)
	le.PutUint32(hdr[0:], bmpHeaderSize)
	le.PutUint32(hdr[4:], uint32(w))
	le.PutUint32(hdr[8:], uint32(2*h))
	le.PutUint16(hdr[12:], 1)
	le.PutUint16(hdr[14:], 32)
	le.PutUint32(hdr[20:], uint32(w*h*4+maskStride*h))
	buf.Write(hdr)
	for y := h - 1; y >= 0; y-- {
		for x := 0; x < w; x++ {
			r, g, bl, a := img.At(b.Min.X+x, b.Min.Y+y).RGBA()
			// RGBA() 是预乘 alpha 的 16 位值；还原为非预乘 8 位
			if a > 0 {
				r, g, bl = r*0xffff/a, g*0xffff/a, bl*0xffff/a
			}
			buf.Write([]byte{uint8(bl >> 8), uint8(g >> 8), uint8(r >> 8), uint8(a >> 8)})
		}
	}
	buf.Write(make([]byte, maskStride*h))
	return buf.Bytes()
}

// groupIconDir 是 RT_GROUP_ICON 的数据（GRPICONDIR + GRPICONDIRENTRY × N）。
func groupIconDir(imgs []iconImage) []byte {
	le := binary.LittleEndian
	out := make([]byte, 6+14*len(imgs))
	le.PutUint16(out[2:], 1) // idType = 1（图标）
	le.PutUint16(out[4:], uint16(len(imgs)))
	for i, im := range imgs {
		e := out[6+14*i:]
		if im.size < pngLimit {
			e[0], e[1] = byte(im.size), byte(im.size)
		} // 256 写 0
		le.PutUint16(e[4:], 1)  // planes
		le.PutUint16(e[6:], 32) // bit count
		le.PutUint32(e[8:], uint32(len(im.data)))
		le.PutUint16(e[12:], uint16(i+1)) // nId
	}
	return out
}

type leaf struct {
	id   uint32
	data []byte
}

// buildRsrc 组装 .rsrc 节内容，返回需要重定位的偏移（每个数据项的 OffsetToData 字段）。
func buildRsrc(imgs []iconImage) ([]byte, []uint32) {
	var icons []leaf
	for i, im := range imgs {
		icons = append(icons, leaf{uint32(i + 1), im.data})
	}
	types := []struct {
		id     uint32
		leaves []leaf
	}{
		{rtIcon, icons},
		{rtGroupIcon, []leaf{{groupID, groupIconDir(imgs)}}},
	}

	// 先算布局：根目录 → 类型目录 → 每个名字下的语言目录 → 数据项 → 数据
	off := dirSize + dirEntrySize*len(types)
	typeDirOff := make([]int, len(types))
	for i, t := range types {
		typeDirOff[i] = off
		off += dirSize + dirEntrySize*len(t.leaves)
	}
	langDirOff := make([][]int, len(types))
	for i, t := range types {
		for range t.leaves {
			langDirOff[i] = append(langDirOff[i], off)
			off += dirSize + dirEntrySize
		}
	}
	dataEntryOff := make([][]int, len(types))
	for i, t := range types {
		for range t.leaves {
			dataEntryOff[i] = append(dataEntryOff[i], off)
			off += dataEntrySize
		}
	}
	blobOff := make([][]int, len(types))
	for i, t := range types {
		for _, l := range t.leaves {
			off = align(off, blobAlign)
			blobOff[i] = append(blobOff[i], off)
			off += len(l.data)
		}
	}
	out := make([]byte, align(off, blobAlign))
	le := binary.LittleEndian
	putDir := func(at, nIDs int) {
		le.PutUint16(out[at+14:], uint16(nIDs))
	}
	putEntry := func(at int, id uint32, target int, subdir bool) {
		le.PutUint32(out[at:], id)
		v := uint32(target)
		if subdir {
			v |= subdirFlag
		}
		le.PutUint32(out[at+4:], v)
	}

	var relocs []uint32
	putDir(0, len(types))
	for i, t := range types {
		putEntry(dirSize+dirEntrySize*i, t.id, typeDirOff[i], true)
		putDir(typeDirOff[i], len(t.leaves))
		for j, l := range t.leaves {
			putEntry(typeDirOff[i]+dirSize+dirEntrySize*j, l.id, langDirOff[i][j], true)
			putDir(langDirOff[i][j], 1)
			putEntry(langDirOff[i][j]+dirSize, langEnUS, dataEntryOff[i][j], false)
			de := dataEntryOff[i][j]
			le.PutUint32(out[de:], uint32(blobOff[i][j])) // 链接时 + .rsrc 的 RVA
			le.PutUint32(out[de+4:], uint32(len(l.data)))
			relocs = append(relocs, uint32(de))
			copy(out[blobOff[i][j]:], l.data)
		}
	}
	return out, relocs
}

// buildCOFF：文件头 + 1 个 .rsrc 节 + 重定位 + 1 个符号（.rsrc 节本身）+ 空字符串表。
func buildCOFF(rsrc []byte, relocs []uint32) []byte {
	le := binary.LittleEndian
	rawOff := coffHeaderSize + sectionHdrSize
	relocOff := rawOff + len(rsrc)
	symOff := relocOff + relocSize*len(relocs)
	out := make([]byte, symOff+symbolSize+4)

	le.PutUint16(out[0:], coffMachineAMD64)
	le.PutUint16(out[2:], 1) // 节数
	le.PutUint32(out[8:], uint32(symOff))
	le.PutUint32(out[12:], 1) // 符号数

	sh := out[coffHeaderSize:]
	copy(sh[0:8], ".rsrc")
	le.PutUint32(sh[16:], uint32(len(rsrc)))
	le.PutUint32(sh[20:], uint32(rawOff))
	le.PutUint32(sh[24:], uint32(relocOff))
	le.PutUint16(sh[32:], uint16(len(relocs)))
	le.PutUint32(sh[36:], scnInitDataRead)

	copy(out[rawOff:], rsrc)
	for i, r := range relocs {
		e := out[relocOff+relocSize*i:]
		le.PutUint32(e[0:], r)
		le.PutUint32(e[4:], 0) // 符号 0 = .rsrc
		le.PutUint16(e[8:], relAMD64Addr32NB)
	}
	sym := out[symOff:]
	copy(sym[0:8], ".rsrc")
	le.PutUint16(sym[12:], 1) // 节号
	sym[16] = symClassStatic
	le.PutUint32(out[symOff+symbolSize:], 4) // 字符串表只有长度字段
	return out
}

func align(v, a int) int { return (v + a - 1) / a * a }
