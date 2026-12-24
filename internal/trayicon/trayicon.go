package trayicon

type rgb struct{ r, g, b byte }

// RGBA returns a top-down 32-bit icon of the three monitor bars.
func RGBA(size int) []byte {
	if size < 1 {
		return nil
	}
	buf := make([]byte, size*size*4)
	paint(buf, size)
	return buf
}

func paint(buf []byte, size int) {
	pad := size / 8
	if pad < 1 {
		pad = 1
	}
	gap := size / 10
	if gap < 1 {
		gap = 1
	}
	inner := size - pad*2
	barW := (inner - gap*2) / 3
	if barW < 2 {
		barW = 2
	}
	used := barW*3 + gap*2
	x0 := (size - used) / 2
	base := size - pad
	heights := [3]int{inner * 46 / 100, inner * 72 / 100, inner}
	colors := [3]rgb{{28, 104, 164}, {72, 86, 102}, {24, 116, 82}}
	for i, h := range heights {
		if h < 2 {
			h = 2
		}
		fillRect(buf, size, x0+i*(barW+gap), base-h, barW, h, colors[i])
	}
}

func fillRect(buf []byte, size, x, y, w, h int, c rgb) {
	for py := y; py < y+h; py++ {
		for px := x; px < x+w; px++ {
			if px < 0 || py < 0 || px >= size || py >= size {
				continue
			}
			i := (py*size + px) * 4
			buf[i] = c.r
			buf[i+1] = c.g
			buf[i+2] = c.b
			buf[i+3] = 255
		}
	}
}
