package main

import (
	"fmt"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

var settingsClassReady bool

func ensureSettingsClass() error {
	if settingsClassReady {
		return nil
	}
	cursor, _, _ := procLoadCursorW.Call(0, idcArrow)
	icon := loadAppIcon(0)
	class := utf16("TaskbarMonitorSettings")
	wc := wndClassEx{
		CbSize:        uint32(unsafe.Sizeof(wndClassEx{})),
		Style:         csHRedraw | csVRedraw,
		LpfnWndProc:   wndProcPtr,
		HInstance:     moduleHandle(),
		HIcon:         icon,
		HCursor:       cursor,
		HbrBackground: colorWindow + 1,
		LpszClassName: class,
		HIconSm:       icon,
	}
	atom, _, err := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	runtime.KeepAlive(&wc)
	runtime.KeepAlive(class)
	if atom == 0 {
		return fmt.Errorf("注册设置窗口失败: %v", err)
	}
	settingsClassReady = true
	return nil
}

func (o *overlay) openSettings() {
	if o.settings != 0 {
		procShowWindow.Call(o.settings, swShow)
		procSetForegroundWindow.Call(o.settings)
		return
	}
	if err := ensureSettingsClass(); err != nil {
		messageBox(err.Error())
		return
	}
	dpi := windowDPI(o.hwnd)
	clientW, clientH := settingsClientSize(dpi)
	frame := rect{Right: clientW, Bottom: clientH}
	style := uintptr(wsCaption | wsSysMenu | wsClipChildren)
	procAdjustWindowRectExForDpi.Call(uintptr(unsafe.Pointer(&frame)), style, 0, 0, uintptr(dpi))
	runtime.KeepAlive(&frame)
	width := frame.Right - frame.Left
	height := frame.Bottom - frame.Top
	x, y := centerOnMonitor(o.hwnd, width, height)
	title := utf16("设置")
	class := utf16("TaskbarMonitorSettings")
	hwnd, _, err := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(class)),
		uintptr(unsafe.Pointer(title)),
		style,
		uintptr(x), uintptr(y), uintptr(width), uintptr(height),
		0, 0, moduleHandle(), 0,
	)
	runtime.KeepAlive(title)
	runtime.KeepAlive(class)
	if hwnd == 0 {
		messageBox(fmt.Sprintf("打开设置失败: %v", err))
		return
	}
	o.settings = hwnd
	if o.trayIcon != 0 {
		procSendMessageW.Call(hwnd, wmSetIcon, iconSmall, o.trayIcon)
		procSendMessageW.Call(hwnd, wmSetIcon, iconBig, o.trayIcon)
	}
	o.applySettingsLayout(dpi)
	procShowWindow.Call(hwnd, swShow)
	procSetForegroundWindow.Call(hwnd)
}

func (o *overlay) settingsProc(hwnd, msg, wparam, lparam uintptr) uintptr {
	switch msg {
	case wmCommand:
		if wparam>>16 != 0 {
			return 0
		}
		o.onSettingsCommand(wparam & 0xFFFF)
		return 0
	case wmClose:
		procDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		o.dropSettingsFonts()
		if hwnd == o.settings {
			o.settings = 0
		}
		return 0
	case wmKeyDown:
		if wparam == vkEscape {
			procDestroyWindow.Call(hwnd)
			return 0
		}
	case wmDpiChanged:
		if lparam != 0 {
			r := (*rect)(unsafe.Pointer(lparam))
			procSetWindowPos.Call(hwnd, 0, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right-r.Left), uintptr(r.Bottom-r.Top), swpNoZOrder|swpNoActivate)
		}
		o.applySettingsLayout(uint32(wparam & 0xFFFF))
		procInvalidateRect.Call(hwnd, 0, 1)
		return 0
	case wmCtlColorStatic, wmCtlColorBtn:
		procSetBkMode.Call(wparam, transparent)
		if o.isSettingsHint(lparam) {
			procSetTextColor.Call(wparam, colorRef(104, 116, 128))
		} else {
			procSetTextColor.Call(wparam, colorRef(32, 40, 48))
		}
		brush, _, _ := procGetSysColorBrush.Call(colorWindow)
		return brush
	}
	ret, _, _ := procDefWindowProcW.Call(hwnd, msg, wparam, lparam)
	return ret
}

func (o *overlay) onSettingsCommand(id uintptr) {
	switch id {
	case idSchemeQuiet:
		setScheme(schemeQuiet)
	case idSchemeTinted:
		setScheme(schemeTinted)
	case idStartupCheck:
		setStartup(controlChecked(o.settings, idStartupCheck))
		return
	case idSettingsClose:
		procDestroyWindow.Call(o.settings)
		return
	default:
		return
	}
	if !o.hidden {
		o.tick()
	}
}

func (o *overlay) syncSettings() {
	if o.settings == 0 {
		return
	}
	id := uintptr(idSchemeQuiet)
	if scheme() == schemeTinted {
		id = idSchemeTinted
	}
	procCheckRadioButton.Call(o.settings, idSchemeQuiet, idSchemeTinted, id)
	h, _, _ := procGetDlgItem.Call(o.settings, idStartupCheck)
	state := uintptr(bstUnchecked)
	if startupEnabled() {
		state = bstChecked
	}
	procSendMessageW.Call(h, bmSetCheck, state, 0)
}

func (o *overlay) applySettingsLayout(dpi uint32) {
	if o.settings == 0 {
		return
	}
	o.ensureControl(idHeading, "STATIC", "配色", wsChild|wsVisible|ssNoPrefix)
	o.ensureControl(idSchemeQuiet, "BUTTON", "简洁", wsChild|wsVisible|wsTabStop|wsGroup|bsAutoRadio)
	o.ensureControl(idQuietHint, "STATIC", "三角着色，数字用深灰", wsChild|wsVisible|ssNoPrefix)
	o.ensureControl(idSchemeTinted, "BUTTON", "着色", wsChild|wsVisible|wsTabStop|bsAutoRadio)
	o.ensureControl(idTintedHint, "STATIC", "上传绿色，下载蓝色", wsChild|wsVisible|ssNoPrefix)
	o.ensureControl(idStartupCheck, "BUTTON", "开机时启动", wsChild|wsVisible|wsTabStop|wsGroup|bsAutoCheck)
	o.ensureControl(idSettingsClose, "BUTTON", "关闭", wsChild|wsVisible|wsTabStop|bsDefPush)

	o.replaceSettingsFont(dpi)
	left := dip(dpi, 24)
	indent := left + dip(dpi, 22)
	rowH := dip(dpi, 22)
	hintH := dip(dpi, 18)
	radioPad := dip(dpi, 26)
	y := dip(dpi, 18)
	moveControl(o.settings, idHeading, left, y, dip(dpi, 80), dip(dpi, 22))
	y += dip(dpi, 32)
	moveControl(o.settings, idSchemeQuiet, left, y, radioPad+uiTextWidth(o.settingsFont, "简洁"), rowH)
	y += rowH
	moveControl(o.settings, idQuietHint, indent, y, dip(dpi, 220), hintH)
	y += hintH + dip(dpi, 10)
	moveControl(o.settings, idSchemeTinted, left, y, radioPad+uiTextWidth(o.settingsFont, "着色"), rowH)
	y += rowH
	moveControl(o.settings, idTintedHint, indent, y, dip(dpi, 220), hintH)
	y += hintH + dip(dpi, 16)
	moveControl(o.settings, idStartupCheck, left, y, radioPad+uiTextWidth(o.settingsFont, "开机时启动"), rowH)
	var rc rect
	procGetClientRect.Call(o.settings, uintptr(unsafe.Pointer(&rc)))
	btnW := dip(dpi, 88)
	btnH := dip(dpi, 32)
	moveControl(o.settings, idSettingsClose, rc.Right-dip(dpi, 24)-btnW, rc.Bottom-dip(dpi, 20)-btnH, btnW, btnH)
	o.syncSettings()
}

func settingsClientSize(dpi uint32) (int32, int32) {
	return dip(dpi, 320), dip(dpi, 252)
}

func (o *overlay) isSettingsHint(hwnd uintptr) bool {
	for _, id := range []uintptr{idQuietHint, idTintedHint} {
		h, _, _ := procGetDlgItem.Call(o.settings, id)
		if h != 0 && h == hwnd {
			return true
		}
	}
	return false
}

func (o *overlay) ensureControl(id uintptr, className, text string, style uintptr) {
	if h, _, _ := procGetDlgItem.Call(o.settings, id); h != 0 {
		return
	}
	class := utf16(className)
	label := utf16(text)
	procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(class)),
		uintptr(unsafe.Pointer(label)),
		style,
		0, 0, 10, 10,
		o.settings, id, moduleHandle(), 0,
	)
	runtime.KeepAlive(class)
	runtime.KeepAlive(label)
}

func (o *overlay) replaceSettingsFont(dpi uint32) {
	body := createUIFont(dpi, fwNormal)
	title := createUIFont(dpi, fwSemibold)
	if body == 0 {
		return
	}
	o.dropSettingsFonts()
	o.settingsFont = body
	o.settingsTitle = title
	ids := []uintptr{idSchemeQuiet, idQuietHint, idSchemeTinted, idTintedHint, idStartupCheck, idSettingsClose}
	for _, id := range ids {
		child, _, _ := procGetDlgItem.Call(o.settings, id)
		if child != 0 {
			procSendMessageW.Call(child, wmSetFont, body, 1)
		}
	}
	if title != 0 {
		child, _, _ := procGetDlgItem.Call(o.settings, idHeading)
		if child != 0 {
			procSendMessageW.Call(child, wmSetFont, title, 1)
		}
	}
}

func (o *overlay) dropSettingsFonts() {
	if o.settingsFont != 0 {
		procDeleteObject.Call(o.settingsFont)
		o.settingsFont = 0
	}
	if o.settingsTitle != 0 {
		procDeleteObject.Call(o.settingsTitle)
		o.settingsTitle = 0
	}
}

func moveControl(parent, id uintptr, x, y, w, h int32) {
	child, _, _ := procGetDlgItem.Call(parent, id)
	if child == 0 {
		return
	}
	procSetWindowPos.Call(child, 0, uintptr(x), uintptr(y), uintptr(w), uintptr(h), swpNoZOrder|swpNoActivate)
}

func controlChecked(parent, id uintptr) bool {
	h, _, _ := procGetDlgItem.Call(parent, id)
	if h == 0 {
		return false
	}
	st, _, _ := procSendMessageW.Call(h, bmGetCheck, 0, 0)
	return st == bstChecked
}

func createUIFont(dpi uint32, weight int32) uintptr {
	height := -dip(dpi, 14)
	if height == 0 {
		height = -14
	}
	lf := logFont{
		Height:   height,
		Weight:   weight,
		CharSet:  defaultCharset,
		Quality:  clearTypeNatural,
		FaceName: faceName("Segoe UI"),
	}
	font, _, _ := procCreateFontIndirectW.Call(uintptr(unsafe.Pointer(&lf)))
	runtime.KeepAlive(&lf)
	return font
}

func faceName(name string) (buf [32]uint16) {
	copy(buf[:], windows.StringToUTF16(name))
	return buf
}

func uiTextWidth(font uintptr, text string) int32 {
	if font == 0 {
		return 80
	}
	dc, _, _ := procGetDC.Call(0)
	if dc == 0 {
		return 80
	}
	defer procReleaseDC.Call(0, dc)
	prev, _, _ := procSelectObject.Call(dc, font)
	chars := windows.StringToUTF16(text)
	var sz size
	procGetTextExtentPoint32W.Call(dc, uintptr(unsafe.Pointer(&chars[0])), uintptr(len(chars)-1), uintptr(unsafe.Pointer(&sz)))
	runtime.KeepAlive(chars)
	procSelectObject.Call(dc, prev)
	if sz.CX < 1 {
		return 80
	}
	return sz.CX
}

func colorRef(r, g, b byte) uintptr {
	return uintptr(r) | uintptr(g)<<8 | uintptr(b)<<16
}

func windowDPI(hwnd uintptr) uint32 {
	dpi, _, _ := procGetDpiForWindow.Call(hwnd)
	if dpi == 0 {
		return 96
	}
	return uint32(dpi)
}

func dip(dpi uint32, n int) int32 {
	return int32((int(dpi)*n + 48) / 96)
}

func centerOnMonitor(hwnd uintptr, width, height int32) (int32, int32) {
	hmon, _, _ := procMonitorFromWindow.Call(hwnd, monitorNearest)
	var mi monitorInfo
	mi.CbSize = uint32(unsafe.Sizeof(mi))
	if hmon != 0 {
		ok, _, _ := procGetMonitorInfoW.Call(hmon, uintptr(unsafe.Pointer(&mi)))
		runtime.KeepAlive(&mi)
		if ok != 0 {
			work := mi.RcWork
			return work.Left + (work.Right-work.Left-width)/2, work.Top + (work.Bottom-work.Top-height)/2
		}
	}
	return 80, 80
}
