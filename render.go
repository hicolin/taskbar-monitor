package main

import (
	"fmt"
	"math"
	"runtime"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

type renderer struct {
	dc         uintptr
	maskDC     uintptr
	maskBmp    uintptr
	maskBits   uintptr
	outDC      uintptr
	outBmp     uintptr
	outBits    uintptr
	font       uintptr
	fontBold   uintptr
	iconFont   uintptr
	theme      uintptr
	themeTried bool
	w, h       int
	dpi        uint32
	fontPx     int
}

func newRenderer() *renderer {
	dc, _, _ := procGetDC.Call(0)
	maskDC, _, _ := procCreateCompatibleDC.Call(dc)
	outDC, _, _ := procCreateCompatibleDC.Call(dc)
	procSetBkMode.Call(maskDC, transparent)
	procSetTextColor.Call(maskDC, colorWhite)
	return &renderer{dc: dc, maskDC: maskDC, outDC: outDC}
}

func (r *renderer) present(hwnd uintptr, tb taskbarInfo, snap snapshot, pal palette) error {
	height := int(tb.bounds.Bottom - tb.bounds.Top)
	span := int(tb.bounds.Right - tb.bounds.Left)
	if !tb.horizontal {
		height, span = span, height
	}
	if height < 24 {
		return nil
	}
	if err := r.ensureFont(height, tb.dpi); err != nil {
		return err
	}
	// A bitmap has to be selected before measuring, or the width flickers and
	// the previous frame stays painted on the taskbar.
	if r.maskBits == 0 || r.h != height {
		if err := r.ensureBitmaps(720, height); err != nil {
			return err
		}
	}
	width := r.contentWidth()
	if width > span {
		width = span
	}
	if width < 1 {
		return nil
	}
	if err := r.ensureBitmaps(width, height); err != nil {
		return err
	}
	r.draw(snap, pal)
	x, y := place(tb, width, height)
	sz := size{int32(width), int32(height)}
	src := point{}
	blend := blendFunction{SourceConstantAlpha: 255, AlphaFormat: acSrcAlpha}
	var dstPtr uintptr
	parent, _, _ := procGetParent.Call(hwnd)
	if parent == 0 {
		dst := point{x, y}
		dstPtr = uintptr(unsafe.Pointer(&dst))
		runtime.KeepAlive(&dst)
	} else {
		seatChild(hwnd, parent, x, y, int32(width), int32(height))
	}
	ret, _, err := procUpdateLayeredWindow.Call(
		hwnd,
		0,
		dstPtr,
		uintptr(unsafe.Pointer(&sz)),
		r.outDC,
		uintptr(unsafe.Pointer(&src)),
		0,
		uintptr(unsafe.Pointer(&blend)),
		ulwAlpha,
	)
	runtime.KeepAlive(&sz)
	runtime.KeepAlive(&src)
	runtime.KeepAlive(&blend)
	if ret == 0 {
		return fmt.Errorf("更新窗口失败: %v", err)
	}
	return nil
}

func seatChild(hwnd, parent uintptr, screenX, screenY, width, height int32) {
	pt := point{screenX, screenY}
	procScreenToClient.Call(parent, uintptr(unsafe.Pointer(&pt)))
	runtime.KeepAlive(&pt)
	var cur rect
	procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&cur)))
	runtime.KeepAlive(&cur)
	same := cur.Left == screenX && cur.Top == screenY && cur.Right-cur.Left == width && cur.Bottom-cur.Top == height
	above, _, _ := procGetWindow.Call(hwnd, gwHwndPrev)
	visible, _, _ := procIsWindowVisible.Call(hwnd)
	if same && above == 0 && visible != 0 {
		return
	}
	flags := uintptr(swpNoActivate | swpNoRedraw)
	if visible == 0 {
		flags |= swpShowWindow
	}
	procSetWindowPos.Call(hwnd, hwndTop, uintptr(pt.X), uintptr(pt.Y), uintptr(width), uintptr(height), flags)
}

func place(tb taskbarInfo, width, height int) (int32, int32) {
	scale := float64(tb.dpi) / 96
	if scale < 1 {
		scale = 1
	}
	margin := int32(8 * scale)
	if tb.horizontal {
		x := tb.bounds.Left + margin
		y := tb.bounds.Top + (tb.bounds.Bottom-tb.bounds.Top-int32(height))/2
		return x, y
	}
	x := tb.bounds.Left + (tb.bounds.Right-tb.bounds.Left-int32(width))/2
	y := tb.bounds.Top + margin
	return x, y
}

func (r *renderer) ensureFont(height int, dpi uint32) error {
	fontPx := int(float64(height) * 0.25)
	if fontPx < 13 {
		fontPx = 13
	}
	if fontPx > 16 {
		fontPx = 16
	}
	if r.font != 0 && r.fontBold != 0 && r.fontPx == fontPx && r.dpi == dpi {
		return nil
	}
	if err := r.makeFont(fontPx); err != nil {
		return err
	}
	r.dpi = dpi
	r.fontPx = fontPx
	return nil
}

func (r *renderer) makeFont(fontPx int) error {
	r.dropFonts()
	regular, err := createFace(fontPx, fwNormal)
	if err != nil {
		return err
	}
	bold, err := createFace(fontPx, fwSemibold)
	if err != nil {
		procDeleteObject.Call(regular)
		return err
	}
	r.font = regular
	r.fontBold = bold
	r.iconFont = createIconFace(r.maskDC, fontPx)
	procSelectObject.Call(r.maskDC, regular)
	return nil
}

func (r *renderer) dropFonts() {
	if r.font == 0 && r.fontBold == 0 {
		return
	}
	stock, _, _ := procGetStockObject.Call(13)
	procSelectObject.Call(r.maskDC, stock)
	if r.font != 0 {
		procDeleteObject.Call(r.font)
		r.font = 0
	}
	if r.fontBold != 0 {
		procDeleteObject.Call(r.fontBold)
		r.fontBold = 0
	}
	if r.iconFont != 0 {
		procDeleteObject.Call(r.iconFont)
		r.iconFont = 0
	}
}

func createIconFace(dc uintptr, fontPx int) uintptr {
	lf := logFont{
		Height:  -int32(fontPx),
		Weight:  fwNormal,
		CharSet: defaultCharset,
		Quality: clearTypeNatural,
	}
	copy(lf.FaceName[:], utf16Chars("Segoe Fluent Icons"))
	font, _, _ := procCreateFontIndirectW.Call(uintptr(unsafe.Pointer(&lf)))
	runtime.KeepAlive(&lf)
	if font == 0 {
		return 0
	}
	procSelectObject.Call(dc, font)
	if !strings.Contains(selectedFace(dc), "Fluent") {
		procDeleteObject.Call(font)
		return 0
	}
	return font
}

func selectedFace(dc uintptr) string {
	buf := make([]uint16, 64)
	n, _, _ := procGetTextFaceW.Call(dc, uintptr(len(buf)), uintptr(unsafe.Pointer(&buf[0])))
	if n == 0 {
		return ""
	}
	return windows.UTF16ToString(buf)
}

func createFace(fontPx, weight int) (uintptr, error) {
	for _, name := range []string{"Segoe UI", "Microsoft YaHei UI", "Microsoft YaHei"} {
		lf := logFont{
			Height:  -int32(fontPx),
			Weight:  int32(weight),
			CharSet: defaultCharset,
			Quality: clearTypeNatural,
		}
		copy(lf.FaceName[:], utf16Chars(name))
		font, _, _ := procCreateFontIndirectW.Call(uintptr(unsafe.Pointer(&lf)))
		runtime.KeepAlive(&lf)
		if font != 0 {
			return font, nil
		}
	}
	return 0, fmt.Errorf("创建字体失败")
}

func (r *renderer) ensureBitmaps(width, height int) error {
	if r.maskBits != 0 && r.w == width && r.h == height {
		return nil
	}
	r.freeBitmaps()
	mask, bits, err := createDIB(r.maskDC, width, height)
	if err != nil {
		return err
	}
	out, outBits, err := createDIB(r.outDC, width, height)
	if err != nil {
		procDeleteObject.Call(mask)
		return err
	}
	procSelectObject.Call(r.maskDC, mask)
	procSelectObject.Call(r.outDC, out)
	if r.font != 0 {
		procSelectObject.Call(r.maskDC, r.font)
	}
	r.maskBmp = mask
	r.maskBits = bits
	r.outBmp = out
	r.outBits = outBits
	r.w = width
	r.h = height
	return nil
}

func (r *renderer) freeBitmaps() {
	if r.maskBmp != 0 {
		procDeleteObject.Call(r.maskBmp)
		r.maskBmp = 0
		r.maskBits = 0
	}
	if r.outBmp != 0 {
		procDeleteObject.Call(r.outBmp)
		r.outBmp = 0
		r.outBits = 0
	}
}

func createDIB(dc uintptr, width, height int) (uintptr, uintptr, error) {
	hdr := bitmapInfoHeader{
		Size:        40,
		Width:       int32(width),
		Height:      -int32(height),
		Planes:      1,
		BitCount:    32,
		Compression: biRGB,
	}
	var bits uintptr
	bmp, _, err := procCreateDIBSection.Call(dc, uintptr(unsafe.Pointer(&hdr)), dibRGBColors, uintptr(unsafe.Pointer(&bits)), 0, 0)
	runtime.KeepAlive(&hdr)
	if bmp == 0 || bits == 0 {
		return 0, 0, fmt.Errorf("创建画布失败: %v", err)
	}
	return bmp, bits, nil
}

type lineText struct {
	up                  bool
	num, unit, pct      string
	mark, numColor      color
	unitColor, pctColor color
}

func (r *renderer) contentWidth() int {
	mark := r.px(8)
	numW := r.measureBold("999.9")
	unitW := r.measure("KB/s")
	iconW := r.iconWidth()
	pctW := r.measureBold("100") + r.px(2) + r.measure("%")
	pad, numGap, unitGap, colGap, pctGap := r.gaps()
	return pad + mark + numGap + numW + unitGap + unitW + colGap + 1 + colGap + iconW + pctGap + pctW + pad
}

func (r *renderer) px(n float64) int {
	scale := float64(r.dpi) / 96
	if scale < 1 {
		scale = 1
	}
	return int(n*scale + 0.5)
}

func (r *renderer) gaps() (pad, numGap, unitGap, colGap, pctGap int) {
	return r.px(10), r.px(6), r.px(4), r.px(11), r.px(3)
}

func (r *renderer) draw(snap snapshot, pal palette) {
	upN, upU := formatRate(snap.up, snap.hasRate)
	dnN, dnU := formatRate(snap.down, snap.hasRate)
	memColor := pal.value
	switch {
	case snap.mem >= 90:
		memColor = pal.warnHigh
	case snap.mem >= 80:
		memColor = pal.warn
	}
	upColor, downColor := pal.value, pal.value
	if scheme() == schemeTinted {
		upColor, downColor = pal.up, pal.down
	}
	lines := [2]lineText{
		{true, upN, upU, fmt.Sprintf("%.0f", snap.cpu), pal.up, upColor, pal.unit, pal.value},
		{false, dnN, dnU, fmt.Sprintf("%.0f", snap.mem), pal.down, downColor, pal.unit, memColor},
	}

	mark := r.px(8)
	numW := r.measureBold("999.9")
	unitW := r.measure("KB/s")
	iconW := r.iconWidth()
	pctNumW := r.measureBold("100")
	pctSignW := r.measure("%")
	signGap := r.px(2)
	lineH := max(r.measureHeight("8"), r.fontPx)
	pad, numGap, unitGap, colGap, pctGap := r.gaps()
	rowGap := r.px(2)
	block := lineH*2 + rowGap
	y0 := (r.h - block) / 2
	if y0 < 0 {
		y0 = 0
	}

	markX := pad
	numRight := markX + mark + numGap + numW
	unitX := numRight + unitGap
	ruleX := unitX + unitW + colGap
	iconX := ruleX + 1 + colGap
	pctRight := iconX + iconW + pctGap + pctNumW + signGap + pctSignW

	clearAll(r.outBits, r.w*r.h*4)
	ruleH := block - r.px(6)
	if ruleH < lineH {
		ruleH = lineH
	}
	r.vline(ruleX, y0+(block-ruleH)/2, ruleH, pal.rule, 110)
	for i, ln := range lines {
		y := y0 + i*(lineH+rowGap)
		r.triangle(ln.mark, markX, y, mark, lineH, ln.up)
		r.stamp(ln.num, ln.numColor, numRight-r.measureBold(ln.num), y, r.measureBold(ln.num), lineH, true)
		r.stamp(ln.unit, ln.unitColor, unitX, y, unitW, lineH, false)
		iconColor := pal.label
		if !ln.up && snap.mem >= 80 {
			iconColor = ln.pctColor
		}
		glyph := "\uEEA0"
		if ln.up {
			glyph = "\uEEA1"
		}
		if r.iconFont != 0 {
			gw := r.measureIcon(glyph)
			r.stampIcon(glyph, iconColor, iconX+(iconW-gw)/2, y, gw, lineH)
		} else if ln.up {
			r.chip(iconColor, iconX, y, iconW, lineH)
		} else {
			r.dimm(iconColor, iconX, y, iconW, lineH)
		}
		numX := pctRight - pctSignW - signGap - r.measureBold(ln.pct)
		r.stamp(ln.pct, ln.pctColor, numX, y, r.measureBold(ln.pct), lineH, true)
		r.stamp("%", pal.unit, pctRight-pctSignW, y, pctSignW, lineH, false)
	}
}

func formatRate(bps float64, ok bool) (string, string) {
	if !ok || bps < 0 {
		bps = 0
	}
	const (
		kb = 1024.0
		mb = 1024 * kb
		gb = 1024 * mb
	)
	switch {
	case bps >= gb:
		return fmt.Sprintf("%.1f", bps/gb), "GB/s"
	case bps >= mb:
		return fmt.Sprintf("%.1f", bps/mb), "MB/s"
	default:
		return fmt.Sprintf("%.1f", bps/kb), "KB/s"
	}
}

func (r *renderer) iconWidth() int {
	if r.iconFont == 0 {
		return r.px(14)
	}
	return max(r.measureIcon("\uEEA1"), r.measureIcon("\uEEA0"))
}

func (r *renderer) measureIcon(text string) int {
	prev := r.font
	r.font = r.iconFont
	w := r.measure(text)
	r.font = prev
	return w
}

func (r *renderer) stampIcon(text string, c color, x, y, w, h int) {
	prev := r.font
	r.font = r.iconFont
	r.stamp(text, c, x, y, w, h, false)
	r.font = prev
}

func (r *renderer) measure(text string) int {
	w, _ := r.measureText(text, false)
	return w
}

func (r *renderer) measureBold(text string) int {
	w, _ := r.measureText(text, true)
	return w
}

func (r *renderer) measureHeight(text string) int {
	_, h := r.measureText(text, false)
	return h
}

func (r *renderer) measureText(text string, bold bool) (int, int) {
	r.useFont(bold)
	rc := rect{}
	p := utf16(text)
	procDrawTextW.Call(r.maskDC, uintptr(unsafe.Pointer(p)), ^uintptr(0), uintptr(unsafe.Pointer(&rc)), dtCalcRect|dtSingle|dtNoPrefix)
	runtime.KeepAlive(p)
	w := int(rc.Right - rc.Left)
	h := int(rc.Bottom - rc.Top)
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = r.fontPx
	}
	return w, h
}

func (r *renderer) drawThemed(text *uint16, rc *rect, c color) bool {
	if !r.ensureTheme() {
		return false
	}
	opts := dttOpts{
		Size:  uint32(unsafe.Sizeof(dttOpts{})),
		Flags: dttComposited | dttTextColor,
		Text:  uint32(c.r) | uint32(c.g)<<8 | uint32(c.b)<<16,
	}
	hr, _, _ := procDrawThemeTextEx.Call(
		r.theme,
		r.maskDC,
		0,
		0,
		uintptr(unsafe.Pointer(text)),
		^uintptr(0),
		dtSingle|dtNoPrefix|dtVCenter,
		uintptr(unsafe.Pointer(rc)),
		uintptr(unsafe.Pointer(&opts)),
	)
	runtime.KeepAlive(text)
	runtime.KeepAlive(rc)
	runtime.KeepAlive(&opts)
	return int32(hr) >= 0
}

func (r *renderer) ensureTheme() bool {
	if r.theme != 0 {
		return true
	}
	if r.themeTried {
		return false
	}
	r.themeTried = true
	h, _, _ := procOpenThemeData.Call(0, uintptr(unsafe.Pointer(utf16("globals"))))
	if h == 0 {
		return false
	}
	r.theme = h
	return true
}

func (r *renderer) useFont(bold bool) {
	font := r.font
	if bold && r.fontBold != 0 {
		font = r.fontBold
	}
	if font != 0 {
		procSelectObject.Call(r.maskDC, font)
	}
}

func (r *renderer) stamp(text string, c color, x, y, w, h int, bold bool) {
	if text == "" || w <= 0 || h <= 0 || r.maskBits == 0 || r.outBits == 0 {
		return
	}
	r.useFont(bold)
	clearAll(r.maskBits, r.w*r.h*4)
	if x < 0 {
		w += x
		x = 0
	}
	if y < 0 {
		h += y
		y = 0
	}
	if x >= r.w || y >= r.h {
		return
	}
	if x+w > r.w {
		w = r.w - x
	}
	if y+h > r.h {
		h = r.h - y
	}
	if w <= 0 || h <= 0 {
		return
	}
	rc := rect{Left: int32(x), Top: int32(y), Right: int32(x + w), Bottom: int32(y + h)}
	p := utf16(text)
	themed := r.drawThemed(p, &rc, c)
	if themed && !maskHasAlpha(r.maskBits, r.w, r.h, x, y, w, h) {
		clearAll(r.maskBits, r.w*r.h*4)
		themed = false
	}
	if !themed {
		procSetTextColor.Call(r.maskDC, colorWhite)
		procDrawTextW.Call(
			r.maskDC,
			uintptr(unsafe.Pointer(p)),
			^uintptr(0),
			uintptr(unsafe.Pointer(&rc)),
			dtSingle|dtNoPrefix|dtVCenter,
		)
	}
	runtime.KeepAlive(p)
	runtime.KeepAlive(&rc)

	x0, y0 := x-2, y-2
	x1, y1 := x+w+2, y+h+2
	if x0 < 0 {
		x0 = 0
	}
	if y0 < 0 {
		y0 = 0
	}
	if x1 > r.w {
		x1 = r.w
	}
	if y1 > r.h {
		y1 = r.h
	}
	mask := unsafe.Slice((*byte)(unsafe.Pointer(r.maskBits)), r.w*r.h*4)
	out := unsafe.Slice((*byte)(unsafe.Pointer(r.outBits)), r.w*r.h*4)
	for py := y0; py < y1; py++ {
		for px := x0; px < x1; px++ {
			i := (py*r.w + px) * 4
			var sb, sg, sr, sa int
			if themed {
				sb, sg, sr, sa = int(mask[i]), int(mask[i+1]), int(mask[i+2]), int(mask[i+3])
				if sa == 0 {
					continue
				}
			} else {
				cov := mask[i]
				if mask[i+1] > cov {
					cov = mask[i+1]
				}
				if mask[i+2] > cov {
					cov = mask[i+2]
				}
				if cov == 0 {
					continue
				}
				sa = int(cov)
				sr = int(c.r) * sa / 255
				sg = int(c.g) * sa / 255
				sb = int(c.b) * sa / 255
			}
			inv := 255 - sa
			out[i] = byte(sb + int(out[i])*inv/255)
			out[i+1] = byte(sg + int(out[i+1])*inv/255)
			out[i+2] = byte(sr + int(out[i+2])*inv/255)
			out[i+3] = byte(sa + int(out[i+3])*inv/255)
		}
	}
}

func (r *renderer) chip(c color, x, y, w, h int) {
	ox, oy, size := glyphBox(x, y, w, h)
	pad := max(2, size/5)
	body := size - pad*2
	if body < 5 {
		body = size
		pad = 0
	}
	stroke := max(1, body/5)
	r.strokeRect(ox+pad, oy+pad, body, body, stroke, c)
	pinW := max(1, pad-1)
	pinH := max(1, body/5)
	by := oy + pad
	r.fillRect(ox, by+stroke, pinW, pinH, c)
	r.fillRect(ox, by+body-stroke-pinH, pinW, pinH, c)
	r.fillRect(ox+size-pinW, by+stroke, pinW, pinH, c)
	r.fillRect(ox+size-pinW, by+body-stroke-pinH, pinW, pinH, c)
}

func (r *renderer) dimm(c color, x, y, w, h int) {
	ox, oy, size := glyphBox(x, y, w, h)
	bw := size
	bh := max(5, size*3/5)
	by := oy + (size-bh)/2
	notch := max(3, bw/3)
	foot := max(2, bh/2)
	r.fillRect(ox, by, bw, bh-foot, c)
	left := (bw - notch) / 2
	r.fillRect(ox, by+bh-foot, left, foot, c)
	r.fillRect(ox+left+notch, by+bh-foot, bw-left-notch, foot, c)
}

func glyphBox(x, y, w, h int) (ox, oy, size int) {
	size = h * 78 / 100
	if size > w {
		size = w
	}
	if size > h {
		size = h
	}
	if size < 8 {
		size = min(w, h)
	}
	ox = x + (w-size)/2
	oy = y + (h-size)/2
	return ox, oy, size
}

func (r *renderer) strokeRect(x, y, w, h, t int, c color) {
	if t > w/2 {
		t = w / 2
	}
	if t > h/2 {
		t = h / 2
	}
	r.fillRect(x, y, w, t, c)
	r.fillRect(x, y+h-t, w, t, c)
	r.fillRect(x, y, t, h, c)
	r.fillRect(x+w-t, y, t, h, c)
}

func (r *renderer) fillRect(x, y, w, h int, c color) {
	if r.outBits == 0 || w <= 0 || h <= 0 {
		return
	}
	if x < 0 {
		w += x
		x = 0
	}
	if y < 0 {
		h += y
		y = 0
	}
	if x >= r.w || y >= r.h || w <= 0 || h <= 0 {
		return
	}
	if x+w > r.w {
		w = r.w - x
	}
	if y+h > r.h {
		h = r.h - y
	}
	out := unsafe.Slice((*byte)(unsafe.Pointer(r.outBits)), r.w*r.h*4)
	for py := y; py < y+h; py++ {
		for px := x; px < x+w; px++ {
			blendPixel(out, (py*r.w+px)*4, c, 255)
		}
	}
}

func (r *renderer) triangle(c color, x, y, w, h int, up bool) {
	size := h * 34 / 100
	if size < r.px(6) {
		size = r.px(6)
	}
	if size > w {
		size = w
	}
	if size%2 == 0 {
		size++
	}
	cx := float64(x + w/2)
	top := float64(y + (h-size)/2)
	bot := top + float64(size)
	half := float64(size) / 2
	if up {
		r.fillTri(cx, top, cx-half, bot, cx+half, bot, c)
		return
	}
	r.fillTri(cx, bot, cx-half, top, cx+half, top, c)
}

func (r *renderer) fillTri(x0, y0, x1, y1, x2, y2 float64, c color) {
	if r.outBits == 0 {
		return
	}
	minX := int(math.Floor(math.Min(x0, math.Min(x1, x2))))
	maxX := int(math.Ceil(math.Max(x0, math.Max(x1, x2))))
	minY := int(math.Floor(math.Min(y0, math.Min(y1, y2))))
	maxY := int(math.Ceil(math.Max(y0, math.Max(y1, y2))))
	if minX < 0 {
		minX = 0
	}
	if minY < 0 {
		minY = 0
	}
	if maxX >= r.w {
		maxX = r.w - 1
	}
	if maxY >= r.h {
		maxY = r.h - 1
	}
	out := unsafe.Slice((*byte)(unsafe.Pointer(r.outBits)), r.w*r.h*4)
	for py := minY; py <= maxY; py++ {
		for px := minX; px <= maxX; px++ {
			cov := 0
			for sy := 0; sy < 2; sy++ {
				for sx := 0; sx < 2; sx++ {
					sxn := float64(px) + (float64(sx)+0.5)/2
					syn := float64(py) + (float64(sy)+0.5)/2
					if triInside(x0, y0, x1, y1, x2, y2, sxn, syn) {
						cov++
					}
				}
			}
			if cov == 0 {
				continue
			}
			blendPixel(out, (py*r.w+px)*4, c, cov*255/4)
		}
	}
}

func triInside(x0, y0, x1, y1, x2, y2, px, py float64) bool {
	e := func(ax, ay, bx, by float64) float64 {
		return (px-ax)*(by-ay) - (py-ay)*(bx-ax)
	}
	w0 := e(x1, y1, x2, y2)
	w1 := e(x2, y2, x0, y0)
	w2 := e(x0, y0, x1, y1)
	neg := w0 < 0 || w1 < 0 || w2 < 0
	pos := w0 > 0 || w1 > 0 || w2 > 0
	return !(neg && pos)
}

func (r *renderer) vline(x, y, h int, c color, alpha int) {
	if r.outBits == 0 || h <= 0 || x < 0 || x >= r.w {
		return
	}
	if y < 0 {
		h += y
		y = 0
	}
	if y+h > r.h {
		h = r.h - y
	}
	out := unsafe.Slice((*byte)(unsafe.Pointer(r.outBits)), r.w*r.h*4)
	for i := 0; i < h; i++ {
		blendPixel(out, ((y+i)*r.w+x)*4, c, alpha)
	}
}

func blendPixel(buf []byte, i int, c color, alpha int) {
	if alpha <= 0 || i < 0 || i+3 >= len(buf) {
		return
	}
	if alpha > 255 {
		alpha = 255
	}
	sr := int(c.r) * alpha / 255
	sg := int(c.g) * alpha / 255
	sb := int(c.b) * alpha / 255
	da := int(buf[i+3])
	inv := 255 - alpha
	buf[i] = byte(sb + int(buf[i])*inv/255)
	buf[i+1] = byte(sg + int(buf[i+1])*inv/255)
	buf[i+2] = byte(sr + int(buf[i+2])*inv/255)
	buf[i+3] = byte(alpha + da*inv/255)
}

func maskHasAlpha(bits uintptr, width, height, x, y, w, h int) bool {
	if bits == 0 || width <= 0 || height <= 0 {
		return false
	}
	buf := unsafe.Slice((*byte)(unsafe.Pointer(bits)), width*height*4)
	if y < 0 {
		y = 0
	}
	if x < 0 {
		x = 0
	}
	if y+h > height {
		h = height - y
	}
	if x+w > width {
		w = width - x
	}
	for py := y; py < y+h; py++ {
		for px := x; px < x+w; px++ {
			if buf[(py*width+px)*4+3] != 0 {
				return true
			}
		}
	}
	return false
}

func clearAll(bits uintptr, n int) {
	if bits == 0 || n <= 0 {
		return
	}
	buf := unsafe.Slice((*byte)(unsafe.Pointer(bits)), n)
	for i := range buf {
		buf[i] = 0
	}
}

func utf16Chars(s string) []uint16 {
	p, err := windows.UTF16FromString(s)
	if err != nil {
		return nil
	}
	return p
}
