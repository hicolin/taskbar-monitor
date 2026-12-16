package main

import (
	"fmt"
	"math"
	"runtime"
	"unsafe"
)

type tipRow struct {
	label, value string
	color        color
}

func (r *renderer) presentTip(hwnd uintptr, dpi uint32, anchor, screen rect, snap snapshot, pal palette) (rect, error) {
	barH := int(anchor.Bottom - anchor.Top)
	if barH < 36 {
		barH = 48
	}
	if err := r.ensureFont(barH, dpi); err != nil {
		return rect{}, err
	}
	if r.maskBits == 0 {
		if err := r.ensureBitmaps(420, 200); err != nil {
			return rect{}, err
		}
	}
	rows := tipRows(snap, pal)
	cardW, cardH := r.tipCardSize(rows)
	shadow := r.px(12)
	bw, bh := cardW+shadow*2, cardH+shadow*2
	if err := r.ensureBitmaps(bw, bh); err != nil {
		return rect{}, err
	}
	clearAll(r.outBits, r.w*r.h*4)
	r.paintCard(shadow, cardW, cardH, rows, pal)

	gap := int32(r.px(6))
	x := anchor.Left - int32(shadow)
	y := anchor.Top - int32(cardH) - int32(shadow) - gap
	if y < 4 {
		y = anchor.Bottom + gap - int32(shadow)
	}
	if x < screen.Left {
		x = screen.Left
	}
	if x+int32(bw) > screen.Right {
		x = screen.Right - int32(bw)
	}

	dst := point{x, y}
	sz := size{int32(bw), int32(bh)}
	src := point{}
	blend := blendFunction{SourceConstantAlpha: 255, AlphaFormat: acSrcAlpha}
	ret, _, err := procUpdateLayeredWindow.Call(
		hwnd, 0,
		uintptr(unsafe.Pointer(&dst)),
		uintptr(unsafe.Pointer(&sz)),
		r.outDC,
		uintptr(unsafe.Pointer(&src)),
		0,
		uintptr(unsafe.Pointer(&blend)),
		ulwAlpha,
	)
	runtime.KeepAlive(&dst)
	runtime.KeepAlive(&sz)
	runtime.KeepAlive(&src)
	runtime.KeepAlive(&blend)
	if ret == 0 {
		return rect{}, fmt.Errorf("更新悬浮窗失败: %v", err)
	}
	left := x + int32(shadow)
	top := y + int32(shadow)
	return rect{left, top, left + int32(cardW), top + int32(cardH)}, nil
}

func tipRows(snap snapshot, pal palette) []tipRow {
	upN, upU := formatRate(snap.up, snap.hasRate)
	dnN, dnU := formatRate(snap.down, snap.hasRate)
	memColor := pal.value
	switch {
	case snap.mem >= 90:
		memColor = pal.warnHigh
	case snap.mem >= 80:
		memColor = pal.warn
	}
	return []tipRow{
		{"上传", upN + " " + upU, pal.up},
		{"下载", dnN + " " + dnU, pal.down},
		{"CPU", fmt.Sprintf("%.0f %%", snap.cpu), pal.value},
		{"内存", formatMemPair(snap.memUsed, snap.memTotal), memColor},
		{"本次已用", formatBytes(snap.sessionUp + snap.sessionDown), pal.value},
	}
}

func (r *renderer) tipCardSize(rows []tipRow) (int, int) {
	labelW, valueW := 0, 0
	for _, row := range rows {
		labelW = max(labelW, r.measure(row.label))
		valueW = max(valueW, r.measureBold(row.value))
	}
	lineH := max(r.measureHeight("内存"), r.fontPx)
	pad := r.px(12)
	gap := r.px(22)
	rowGap := r.px(6)
	w := pad*2 + labelW + gap + valueW
	h := pad*2 + len(rows)*lineH + (len(rows)-1)*rowGap
	return w, h
}

func (r *renderer) paintCard(origin, cardW, cardH int, rows []tipRow, pal palette) {
	bg := color{252, 252, 252}
	border := color{198, 206, 214}
	if !pal.light {
		bg = color{44, 46, 48}
		border = color{78, 82, 88}
	}
	radius := r.px(8)
	r.fillRound(origin, origin+r.px(3), cardW, cardH, radius, color{0, 0, 0}, 42)
	r.fillRound(origin, origin, cardW, cardH, radius, border, 255)
	inset := r.px(1)
	r.fillRound(origin+inset, origin+inset, cardW-inset*2, cardH-inset*2, max(1, radius-inset), bg, 255)

	labelW := 0
	for _, row := range rows {
		labelW = max(labelW, r.measure(row.label))
	}
	pad := r.px(12)
	gap := r.px(22)
	rowGap := r.px(6)
	lineH := max(r.measureHeight("内存"), r.fontPx)
	valueRight := origin + pad + labelW + gap + maxValueWidth(r, rows)
	y := origin + pad
	for _, row := range rows {
		r.stamp(row.label, pal.label, origin+pad, y, r.measure(row.label), lineH, false)
		vw := r.measureBold(row.value)
		r.stamp(row.value, row.color, valueRight-vw, y, vw, lineH, true)
		y += lineH + rowGap
	}
}

func maxValueWidth(r *renderer, rows []tipRow) int {
	w := 0
	for _, row := range rows {
		w = max(w, r.measureBold(row.value))
	}
	return w
}

func (r *renderer) fillRound(x, y, w, h, rad int, c color, alpha int) {
	if r.outBits == 0 || w <= 0 || h <= 0 || alpha <= 0 {
		return
	}
	if rad < 1 {
		rad = 1
	}
	out := unsafe.Slice((*byte)(unsafe.Pointer(r.outBits)), r.w*r.h*4)
	for py := y; py < y+h; py++ {
		if py < 0 || py >= r.h {
			continue
		}
		for px := x; px < x+w; px++ {
			if px < 0 || px >= r.w {
				continue
			}
			cov := roundCoverage(px, py, x, y, w, h, rad)
			if cov <= 0 {
				continue
			}
			blendPixel(out, (py*r.w+px)*4, c, int(cov*float64(alpha)+0.5))
		}
	}
}

func roundCoverage(px, py, x, y, w, h, rad int) float64 {
	cx := float64(px) + 0.5
	cy := float64(py) + 0.5
	left := float64(x + rad)
	right := float64(x + w - rad)
	top := float64(y + rad)
	bottom := float64(y + h - rad)
	nx := cx
	if nx < left {
		nx = left
	} else if nx > right {
		nx = right
	}
	ny := cy
	if ny < top {
		ny = top
	} else if ny > bottom {
		ny = bottom
	}
	d := math.Hypot(cx-nx, cy-ny)
	edge := float64(rad)
	if d <= edge-0.6 {
		return 1
	}
	if d >= edge+0.6 {
		return 0
	}
	return (edge + 0.6 - d) / 1.2
}
