package main

import (
	"fmt"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	nimAdd     = 0
	nimModify  = 1
	nimDelete  = 2
	nifMessage = 0x1
	nifIcon    = 0x2
	nifTip     = 0x4
	trayIconID = 1
)

func (o *overlay) installTray() {
	name := utf16("TaskbarCreated")
	msg, _, _ := procRegisterWindowMessageW.Call(uintptr(unsafe.Pointer(name)))
	runtime.KeepAlive(name)
	o.trayCreatedMsg = uint32(msg)
	o.addTray()
}

func (o *overlay) addTray() {
	if o.trayIcon == 0 {
		icon, owned := makeTrayIcon()
		o.trayIcon = icon
		o.trayOwned = owned
	}
	if o.trayIcon == 0 {
		messageBox("无法创建托盘图标")
		return
	}
	nid := o.trayNotification()
	cmd := uintptr(nimAdd)
	if o.trayAdded {
		cmd = nimModify
	}
	procSetLastError.Call(0)
	ok, _, err := procShellNotifyIconW.Call(cmd, uintptr(unsafe.Pointer(&nid)))
	runtime.KeepAlive(&nid)
	if ok == 0 {
		messageBox(fmt.Sprintf("托盘图标失败: %v", err))
		return
	}
	o.trayAdded = true
}

func (o *overlay) removeTray() {
	if o.trayAdded && o.hwnd != 0 {
		nid := o.trayNotification()
		procShellNotifyIconW.Call(nimDelete, uintptr(unsafe.Pointer(&nid)))
		runtime.KeepAlive(&nid)
		o.trayAdded = false
	}
	if o.trayOwned && o.trayIcon != 0 {
		procDestroyIcon.Call(o.trayIcon)
		o.trayIcon = 0
		o.trayOwned = false
	}
}

func (o *overlay) trayNotification() notifyIconData {
	var nid notifyIconData
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.HWnd = o.hwnd
	nid.UID = trayIconID
	nid.UFlags = nifMessage | nifIcon | nifTip
	nid.UCallbackMessage = wmTray
	nid.HIcon = o.trayIcon
	copy(nid.SzTip[:], windows.StringToUTF16("任务栏监控"))
	return nid
}

func (o *overlay) onTray(mouse uintptr) {
	switch mouse {
	case wmLButtonUp, wmRButtonUp:
		o.trayMenu()
	}
}

func (o *overlay) trayMenu() {
	menu := o.buildMenu(true)
	if menu == 0 {
		return
	}
	defer procDestroyMenu.Call(menu)
	o.runMenu(menu, true)
}

func (o *overlay) buildMenu(full bool) uintptr {
	menu, _, _ := procCreatePopupMenu.Call()
	if menu == 0 {
		return 0
	}
	label := "暂时隐藏"
	if o.hidden {
		label = "显示"
	}
	appendMenuItem(menu, idToggleHide, label, false)
	if full {
		appendMenuItem(menu, idToggleStartup, "开机启动", startupEnabled())
		appendSchemeMenu(menu)
	}
	appendMenuItem(menu, idOpenSettings, "设置", false)
	procAppendMenuW.Call(menu, mfSeparator, 0, 0)
	appendMenuItem(menu, idExit, "退出", false)
	return menu
}

func appendSchemeMenu(parent uintptr) {
	sub, _, _ := procCreatePopupMenu.Call()
	if sub == 0 {
		return
	}
	appendMenuItem(sub, idSchemeQuiet, "简洁", scheme() == schemeQuiet)
	appendMenuItem(sub, idSchemeTinted, "着色", scheme() == schemeTinted)
	p := utf16("配色")
	procAppendMenuW.Call(parent, mfPopup, sub, uintptr(unsafe.Pointer(p)))
	runtime.KeepAlive(p)
}

func (o *overlay) runMenu(menu uintptr, fromTray bool) {
	var pt point
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	flags := uintptr(tpmReturnCmd | tpmRightButton | tpmBottomAlign)
	if fromTray {
		flags |= tpmRightAlign
	}
	o.menuOpen = true
	procSetForegroundWindow.Call(o.hwnd)
	cmd, _, _ := procTrackPopupMenu.Call(menu, flags, uintptr(pt.X), uintptr(pt.Y), 0, o.hwnd, 0)
	o.menuOpen = false
	procPostMessageW.Call(o.hwnd, 0, 0, 0)
	o.command(cmd)
}

func (o *overlay) command(cmd uintptr) {
	switch cmd {
	case idExit:
		o.quit()
	case idToggleHide:
		o.toggleHidden()
	case idToggleStartup:
		setStartup(!startupEnabled())
		o.syncSettings()
	case idOpenSettings:
		o.openSettings()
	case idSchemeQuiet, idSchemeTinted:
		if cmd == idSchemeTinted {
			setScheme(schemeTinted)
		} else {
			setScheme(schemeQuiet)
		}
		o.syncSettings()
		if !o.hidden {
			o.tick()
		}
	}
}

func (o *overlay) quit() {
	if o.settings != 0 {
		procDestroyWindow.Call(o.settings)
	}
	procDestroyWindow.Call(o.hwnd)
}

func (o *overlay) toggleHidden() {
	o.hidden = !o.hidden
	o.hot = false
	o.hoverTicks = 0
	o.awayTicks = 0
	o.dismissed = false
	o.hideTip()
	if o.hidden {
		procShowWindow.Call(o.hwnd, swHide)
		return
	}
	o.tick()
}

func appendMenuItem(menu, id uintptr, text string, checked bool) {
	flags := uintptr(mfString)
	if checked {
		flags |= mfChecked
	}
	p := utf16(text)
	procAppendMenuW.Call(menu, flags, id, uintptr(unsafe.Pointer(p)))
	runtime.KeepAlive(p)
}

func makeTrayIcon() (uintptr, bool) {
	size, _, _ := procGetSystemMetrics.Call(smCxSmIcon)
	if size < 16 {
		size = 16
	}
	if size > 64 {
		size = 64
	}
	screen, _, _ := procGetDC.Call(0)
	if screen == 0 {
		return loadSharedIcon(), false
	}
	defer procReleaseDC.Call(0, screen)
	hdr := bitmapInfoHeader{
		Size:        40,
		Width:       int32(size),
		Height:      int32(size),
		Planes:      1,
		BitCount:    32,
		Compression: biRGB,
	}
	var bits uintptr
	bmp, _, _ := procCreateDIBSection.Call(screen, uintptr(unsafe.Pointer(&hdr)), dibRGBColors, uintptr(unsafe.Pointer(&bits)), 0, 0)
	runtime.KeepAlive(&hdr)
	if bmp == 0 || bits == 0 {
		return loadSharedIcon(), false
	}
	pix := unsafe.Slice((*byte)(unsafe.Pointer(bits)), int(size*size*4))
	paintTrayIcon(pix, int(size))
	stride := ((int(size) + 15) / 16) * 2
	maskBits := make([]byte, stride*int(size))
	mask, _, _ := procCreateBitmap.Call(size, size, 1, 1, uintptr(unsafe.Pointer(&maskBits[0])))
	runtime.KeepAlive(&maskBits[0])
	if mask == 0 {
		procDeleteObject.Call(bmp)
		return loadSharedIcon(), false
	}
	info := iconInfo{FIcon: 1, HbmMask: mask, HbmColor: bmp}
	icon, _, _ := procCreateIconIndirect.Call(uintptr(unsafe.Pointer(&info)))
	runtime.KeepAlive(&info)
	procDeleteObject.Call(bmp)
	procDeleteObject.Call(mask)
	if icon == 0 {
		return loadSharedIcon(), false
	}
	return icon, true
}

func loadSharedIcon() uintptr {
	icon, _, _ := procLoadIconW.Call(0, 32512)
	return icon
}

func paintTrayIcon(buf []byte, size int) {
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
	colors := [3]color{{28, 104, 164}, {72, 86, 102}, {24, 116, 82}}
	for i, h := range heights {
		if h < 2 {
			h = 2
		}
		fillIconRect(buf, size, x0+i*(barW+gap), base-h, barW, h, colors[i])
	}
}

func fillIconRect(buf []byte, size, x, y, w, h int, c color) {
	for py := y; py < y+h; py++ {
		for px := x; px < x+w; px++ {
			if px < 0 || py < 0 || px >= size || py >= size {
				continue
			}
			yy := size - 1 - py
			blendPixel(buf, (yy*size+px)*4, c, 255)
		}
	}
}
