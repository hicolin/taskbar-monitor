package main

import (
	"fmt"
	"unsafe"
)

type taskbarInfo struct {
	hwnd       uintptr
	bounds     rect
	dpi        uint32
	horizontal bool
	shown      bool
}

func findTaskbar() (taskbarInfo, bool) {
	hwnd, _, _ := procFindWindowW.Call(uintptr(unsafe.Pointer(utf16("Shell_TrayWnd"))), 0)
	if hwnd == 0 {
		return taskbarInfo{}, false
	}
	var r rect
	ok, _, _ := procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	if ok == 0 {
		return taskbarInfo{}, false
	}
	dpi, _, _ := procGetDpiForWindow.Call(hwnd)
	if dpi == 0 {
		dpi = 96
	}
	w := r.Right - r.Left
	h := r.Bottom - r.Top
	shown := taskbarShown(r)
	return taskbarInfo{
		hwnd:       hwnd,
		bounds:     r,
		dpi:        uint32(dpi),
		horizontal: w >= h,
		shown:      shown,
	}, true
}

func taskbarShown(r rect) bool {
	w := r.Right - r.Left
	h := r.Bottom - r.Top
	if w <= 0 || h <= 0 {
		return false
	}
	var abd appBarData
	abd.CbSize = uint32(unsafe.Sizeof(abd))
	state, _, _ := procSHAppBarMessage.Call(abmGetState, uintptr(unsafe.Pointer(&abd)))
	if state&absAutoHide != 0 {
		if w >= h {
			return h >= 20
		}
		return w >= 20
	}
	if w >= h {
		return h >= 20
	}
	return w >= 20
}

type overlay struct {
	hwnd           uintptr
	render         *renderer
	tipHwnd        uintptr
	tip            *renderer
	snap           snapshot
	cleared        bool
	hot            bool
	tipShown       bool
	tipHit         rect
	hoverTicks     int
	awayTicks      int
	menuOpen       bool
	dismissed      bool
	hidden         bool
	trayIcon       uintptr
	trayOwned      bool
	trayAdded      bool
	trayCreatedMsg uint32
	settings       uintptr
	settingsFont   uintptr
	settingsTitle  uintptr
}

func newOverlay() (*overlay, error) {
	class := utf16("TaskbarMonitorOverlay")
	cursor, _, _ := procLoadCursorW.Call(0, idcArrow)
	icon := loadAppIcon(0)
	wc := wndClassEx{
		CbSize:        uint32(unsafe.Sizeof(wndClassEx{})),
		Style:         csHRedraw | csVRedraw,
		LpfnWndProc:   wndProcPtr,
		HInstance:     moduleHandle(),
		HIcon:         icon,
		HCursor:       cursor,
		LpszClassName: class,
		HIconSm:       icon,
	}
	if atom, _, err := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc))); atom == 0 {
		return nil, fmt.Errorf("注册窗口类失败: %v", err)
	}
	hwnd, _, err := procCreateWindowExW.Call(
		wsExLayered|wsExTopmost|wsExToolwin|wsExNoActive,
		uintptr(unsafe.Pointer(class)),
		uintptr(unsafe.Pointer(utf16("taskbar-monitor"))),
		wsPopup,
		0, 0, 200, 40,
		0, 0, moduleHandle(), 0,
	)
	if hwnd == 0 {
		return nil, fmt.Errorf("创建窗口失败: %v", err)
	}
	tipHwnd, _, err := procCreateWindowExW.Call(
		wsExLayered|wsExTopmost|wsExToolwin|wsExNoActive|wsExTransparent,
		uintptr(unsafe.Pointer(class)),
		uintptr(unsafe.Pointer(utf16("taskbar-monitor-tip"))),
		wsPopup,
		0, 0, 200, 120,
		0, 0, moduleHandle(), 0,
	)
	if tipHwnd == 0 {
		return nil, fmt.Errorf("创建悬浮窗失败: %v", err)
	}
	procSetTimer.Call(hwnd, 1, 1000, 0)
	procSetTimer.Call(hwnd, 2, 100, 0)
	ov := &overlay{hwnd: hwnd, render: newRenderer(), tipHwnd: tipHwnd, tip: newRenderer()}
	current = ov
	installMouseHook()
	ov.snap = readSnapshot()
	ov.installTray()
	ov.tick()
	return ov, nil
}

func (o *overlay) loop() {
	var m msg
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(ret) <= 0 {
			return
		}
		if o.settings != 0 {
			if done, _, _ := procIsDialogMessageW.Call(o.settings, uintptr(unsafe.Pointer(&m))); done != 0 {
				continue
			}
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}

func (o *overlay) tick() {
	o.snap = readSnapshot()
	if o.hidden {
		procShowWindow.Call(o.hwnd, swHide)
		o.hideTip()
		return
	}
	tb, ok := findTaskbar()
	if !ok || !tb.shown {
		procShowWindow.Call(o.hwnd, swHide)
		o.hideTip()
		return
	}
	if !o.cleared {
		// Drop any previous frame the taskbar still has painted underneath.
		procRedrawWindow.Call(tb.hwnd, 0, 0, 0x185)
		o.cleared = true
	}
	o.embed(tb)
	if err := o.render.present(o.hwnd, tb, o.snap, systemPalette()); err != nil {
		return
	}
	if o.hot {
		o.showTip(tb)
		return
	}
	if o.tipShown {
		o.hideTip()
	}
}

func (o *overlay) embed(tb taskbarInfo) {
	if tb.hwnd == 0 {
		return
	}
	parent, _, _ := procGetParent.Call(o.hwnd)
	if parent == tb.hwnd {
		return
	}
	procSetWindowPos.Call(o.hwnd, hwndNotTopmost, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoActivate)
	style, _, _ := procGetWindowLongPtrW.Call(o.hwnd, gwlStyle)
	style &^= wsPopup
	style |= wsChild | wsVisible | wsClipSiblings
	procSetWindowLongPtrW.Call(o.hwnd, gwlStyle, style)
	ex, _, _ := procGetWindowLongPtrW.Call(o.hwnd, gwlExStyle)
	ex &^= wsExTopmost | wsExToolwin
	procSetWindowLongPtrW.Call(o.hwnd, gwlExStyle, ex)
	procSetParent.Call(o.hwnd, tb.hwnd)
	procSetWindowPos.Call(o.hwnd, hwndTop, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoActivate|swpFrameChanged)
}

func (o *overlay) pollHover() {
	if o.hidden || o.menuOpen {
		return
	}
	if mouseDown() {
		o.hoverTicks = 0
		return
	}
	if !o.cursorOver() {
		o.hoverTicks = 0
		o.awayTicks++
		if (o.hot || o.tipShown) && o.awayTicks < 2 {
			return
		}
		if o.hot || o.tipShown {
			o.hot = false
			o.hideTip()
		}
		if o.awayTicks >= 2 {
			o.dismissed = false
		}
		return
	}
	o.awayTicks = 0
	if o.dismissed {
		return
	}
	if o.hoverTicks < 3 {
		o.hoverTicks++
	}
	if o.hoverTicks < 2 || o.hot {
		return
	}
	o.hot = true
	if tb, ok := findTaskbar(); ok {
		o.showTip(tb)
	}
}

func (o *overlay) cursorOver() bool {
	var pt point
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	if contains(windowRect(o.hwnd), pt) {
		return true
	}
	return o.tipShown && contains(windowRect(o.tipHwnd), pt)
}

func (o *overlay) showTip(tb taskbarInfo) {
	if o.tip == nil || o.tipHwnd == 0 {
		return
	}
	anchor := windowRect(o.hwnd)
	hit, err := o.tip.presentTip(o.tipHwnd, tb.dpi, anchor, tb.bounds, o.snap, systemPalette())
	if err != nil {
		return
	}
	o.tipHit = hit
	procSetWindowPos.Call(o.tipHwnd, hwndTopmost, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoActivate|swpShowWindow)
	o.tipShown = true
}

func mouseDown() bool {
	left, _, _ := procGetAsyncKeyState.Call(vkLButton)
	right, _, _ := procGetAsyncKeyState.Call(vkRButton)
	return left&0x8000 != 0 || right&0x8000 != 0
}

func (o *overlay) hideTip() {
	if o.tipHwnd != 0 {
		procShowWindow.Call(o.tipHwnd, swHide)
	}
	o.tipShown = false
	o.tipHit = rect{}
}

func windowRect(hwnd uintptr) rect {
	var r rect
	procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	return r
}

func contains(r rect, pt point) bool {
	return pt.X >= r.Left && pt.X < r.Right && pt.Y >= r.Top && pt.Y < r.Bottom
}

func (o *overlay) popup() {
	o.hot = false
	o.hoverTicks = 0
	o.dismissed = true
	o.menuOpen = true
	o.hideTip()
	menu := o.buildMenu(false)
	if menu == 0 {
		o.menuOpen = false
		return
	}
	defer procDestroyMenu.Call(menu)
	o.runMenu(menu, false)
}

var (
	current      *overlay
	wndProcPtr   uintptr
	mouseHookPtr uintptr
	mouseHook    uintptr
)

func init() {
	wndProcPtr = windowsNewCallback(wndProc)
	mouseHookPtr = windowsNewCallback(mouseHookProc)
}

// Layered pixels with zero alpha never receive the click, so a right-click in
// the gaps falls through to the taskbar. Claim that area here. A right-click
// on the detail card is swallowed and opens nothing.
func installMouseHook() {
	if mouseHook != 0 {
		return
	}
	mouseHook, _, _ = procSetWindowsHookExW.Call(whMouseLL, mouseHookPtr, 0, 0)
	if mouseHook == 0 {
		mouseHook, _, _ = procSetWindowsHookExW.Call(whMouseLL, mouseHookPtr, moduleHandle(), 0)
	}
}

func removeMouseHook() {
	if mouseHook == 0 {
		return
	}
	procUnhookWindowsHookEx.Call(mouseHook)
	mouseHook = 0
}

func mouseHookProc(code, wparam, lparam uintptr) uintptr {
	if int32(code) >= 0 && (wparam == wmRButtonDown || wparam == wmRButtonUp) {
		switch rightClickTarget(lparam) {
		case hitBar:
			if wparam == wmRButtonUp {
				procPostMessageW.Call(current.hwnd, wmRButtonUp, 0, 0)
			}
			return 1
		case hitTip:
			return 1
		}
	}
	next, _, _ := procCallNextHookEx.Call(0, code, wparam, lparam)
	return next
}

const (
	hitNone = iota
	hitBar
	hitTip
)

func rightClickTarget(lparam uintptr) int {
	if current == nil || current.hidden || current.menuOpen || lparam == 0 {
		return hitNone
	}
	pt := *(*point)(unsafe.Pointer(lparam))
	if current.tipShown && contains(current.tipHit, pt) {
		return hitTip
	}
	visible, _, _ := procIsWindowVisible.Call(current.hwnd)
	if visible != 0 && contains(windowRect(current.hwnd), pt) {
		return hitBar
	}
	return hitNone
}

func windowsNewCallback(fn any) uintptr {
	return syscallCallback(fn)
}
