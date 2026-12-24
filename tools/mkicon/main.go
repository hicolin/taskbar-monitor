package main

import (
	"encoding/binary"
	"os"

	"taskbar-monitor/internal/trayicon"
)

func main() {
	sizes := []int{16, 20, 24, 32, 40, 48, 64, 256}
	images := make([][]byte, len(sizes))
	for i, size := range sizes {
		images[i] = iconImage(size)
	}
	out, err := os.Create("app.ico")
	if err != nil {
		panic(err)
	}
	defer out.Close()

	_ = binary.Write(out, binary.LittleEndian, uint16(0))
	_ = binary.Write(out, binary.LittleEndian, uint16(1))
	_ = binary.Write(out, binary.LittleEndian, uint16(len(sizes)))

	offset := uint32(6 + 16*len(sizes))
	for i, size := range sizes {
		w, h := byte(size), byte(size)
		if size >= 256 {
			w, h = 0, 0
		}
		_ = binary.Write(out, binary.LittleEndian, w)
		_ = binary.Write(out, binary.LittleEndian, h)
		_ = binary.Write(out, binary.LittleEndian, byte(0))
		_ = binary.Write(out, binary.LittleEndian, byte(0))
		_ = binary.Write(out, binary.LittleEndian, uint16(1))
		_ = binary.Write(out, binary.LittleEndian, uint16(32))
		_ = binary.Write(out, binary.LittleEndian, uint32(len(images[i])))
		_ = binary.Write(out, binary.LittleEndian, offset)
		offset += uint32(len(images[i]))
	}
	for _, img := range images {
		if _, err := out.Write(img); err != nil {
			panic(err)
		}
	}
}

func iconImage(size int) []byte {
	rgba := trayicon.RGBA(size)
	xor := make([]byte, size*size*4)
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			src := (y*size + x) * 4
			dst := ((size-1-y)*size + x) * 4
			xor[dst] = rgba[src+2]
			xor[dst+1] = rgba[src+1]
			xor[dst+2] = rgba[src]
			xor[dst+3] = rgba[src+3]
		}
	}
	maskStride := ((size + 31) / 32) * 4
	mask := make([]byte, maskStride*size)
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			yy := size - 1 - y
			if xor[(yy*size+x)*4+3] == 0 {
				mask[yy*maskStride+x/8] |= 0x80 >> (x % 8)
			}
		}
	}
	header := make([]byte, 40)
	binary.LittleEndian.PutUint32(header[0:], 40)
	binary.LittleEndian.PutUint32(header[4:], uint32(size))
	binary.LittleEndian.PutUint32(header[8:], uint32(size*2))
	binary.LittleEndian.PutUint16(header[12:], 1)
	binary.LittleEndian.PutUint16(header[14:], 32)
	binary.LittleEndian.PutUint32(header[20:], uint32(len(xor)+len(mask)))
	img := append(header, xor...)
	return append(img, mask...)
}
