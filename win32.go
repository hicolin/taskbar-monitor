package main

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	gdi32    = windows.NewLazySystemDLL("gdi32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")
	uxtheme  = windows.NewLazySystemDLL("uxtheme.dll")
	dwmapi   = windows.NewLazySystemDLL("dwmapi.dll")

	procFindWindowW                   = user32.NewProc("FindWindowW")
	procGetWindowRect                 = user32.NewProc("GetWindowRect")
	procSetParent                     = user32.NewProc("SetParent")
	procGetParent                     = user32.NewProc("GetParent")
	procScreenToClient                = user32.NewProc("ScreenToClient")
	procGetWindow                     = user32.NewProc("GetWindow")
	procGetDpiForWindow               = user32.NewProc("GetDpiForWindow")
	procSetProcessDpiAwarenessContext = user32.NewProc("SetProcessDpiAwarenessContext")
	procRegisterClassExW              = user32.NewProc("RegisterClassExW")
	procCreateWindowExW               = user32.NewProc("CreateWindowExW")
	procDefWindowProcW                = user32.NewProc("DefWindowProcW")
	procGetMessageW                   = user32.NewProc("GetMessageW")
	procTranslateMessage              = user32.NewProc("TranslateMessage")
	procDispatchMessageW              = user32.NewProc("DispatchMessageW")
	procPostQuitMessage               = user32.NewProc("PostQuitMessage")
	procShowWindow                    = user32.NewProc("ShowWindow")
	procSetWindowPos                  = user32.NewProc("SetWindowPos")
	procSetWindowLongPtrW             = user32.NewProc("SetWindowLongPtrW")
	procLoadCursorW                   = user32.NewProc("LoadCursorW")
	procGetCursorPos                  = user32.NewProc("GetCursorPos")
	procGetAsyncKeyState              = user32.NewProc("GetAsyncKeyState")
	procGetForegroundWindow           = user32.NewProc("GetForegroundWindow")
	procGetWindowLongPtrW             = user32.NewProc("GetWindowLongPtrW")
	procGetWindowThreadProcessId      = user32.NewProc("GetWindowThreadProcessId")
	procIsWindowVisible               = user32.NewProc("IsWindowVisible")
	procGetTickCount                  = kernel32.NewProc("GetTickCount")
	procCreatePopupMenu               = user32.NewProc("CreatePopupMenu")
	procAppendMenuW                   = user32.NewProc("AppendMenuW")
	procTrackPopupMenu                = user32.NewProc("TrackPopupMenu")
	procDestroyMenu                   = user32.NewProc("DestroyMenu")
	procSetForegroundWindow           = user32.NewProc("SetForegroundWindow")
	procSetTimer                      = user32.NewProc("SetTimer")
	procDestroyWindow                 = user32.NewProc("DestroyWindow")
	procGetDC                         = user32.NewProc("GetDC")
	procReleaseDC                     = user32.NewProc("ReleaseDC")
	procUpdateLayeredWindow           = user32.NewProc("UpdateLayeredWindow")
	procMessageBoxW                   = user32.NewProc("MessageBoxW")
	procDrawTextW                     = user32.NewProc("DrawTextW")
	procRedrawWindow                  = user32.NewProc("RedrawWindow")
	procTrackMouseEvent               = user32.NewProc("TrackMouseEvent")
	procPostMessageW                  = user32.NewProc("PostMessageW")
	procSetWindowsHookExW             = user32.NewProc("SetWindowsHookExW")
	procCallNextHookEx                = user32.NewProc("CallNextHookEx")
	procUnhookWindowsHookEx           = user32.NewProc("UnhookWindowsHookEx")
	procLoadIconW                     = user32.NewProc("LoadIconW")
	procLoadImageW                    = user32.NewProc("LoadImageW")
	procDestroyIcon                   = user32.NewProc("DestroyIcon")
	procCreateIconIndirect            = user32.NewProc("CreateIconIndirect")
	procGetSystemMetrics              = user32.NewProc("GetSystemMetrics")
	procMonitorFromWindow             = user32.NewProc("MonitorFromWindow")
	procGetMonitorInfoW               = user32.NewProc("GetMonitorInfoW")
	procAdjustWindowRectExForDpi      = user32.NewProc("AdjustWindowRectExForDpi")
	procIsDialogMessageW              = user32.NewProc("IsDialogMessageW")
	procSendMessageW                  = user32.NewProc("SendMessageW")
	procGetDlgItem                    = user32.NewProc("GetDlgItem")
	procGetClientRect                 = user32.NewProc("GetClientRect")
	procGetSysColorBrush              = user32.NewProc("GetSysColorBrush")
	procCheckRadioButton              = user32.NewProc("CheckRadioButton")
	procRegisterWindowMessageW        = user32.NewProc("RegisterWindowMessageW")
	procInvalidateRect                = user32.NewProc("InvalidateRect")

	procCreateBitmap = gdi32.NewProc("CreateBitmap")

	procShellNotifyIconW = shell32.NewProc("Shell_NotifyIconW")

	procCreateCompatibleDC    = gdi32.NewProc("CreateCompatibleDC")
	procDeleteDC              = gdi32.NewProc("DeleteDC")
	procCreateDIBSection      = gdi32.NewProc("CreateDIBSection")
	procSelectObject          = gdi32.NewProc("SelectObject")
	procDeleteObject          = gdi32.NewProc("DeleteObject")
	procCreateFontIndirectW   = gdi32.NewProc("CreateFontIndirectW")
	procSetBkMode             = gdi32.NewProc("SetBkMode")
	procSetTextColor          = gdi32.NewProc("SetTextColor")
	procGetTextFaceW          = gdi32.NewProc("GetTextFaceW")
	procGetTextExtentPoint32W = gdi32.NewProc("GetTextExtentPoint32W")

	procCreateMutexW     = kernel32.NewProc("CreateMutexW")
	procCloseHandle      = kernel32.NewProc("CloseHandle")
	procGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")
	procSetLastError     = kernel32.NewProc("SetLastError")
	procGetStockObject   = gdi32.NewProc("GetStockObject")

	procSHAppBarMessage = shell32.NewProc("SHAppBarMessage")

	procOpenThemeData         = uxtheme.NewProc("OpenThemeData")
	procDrawThemeTextEx       = uxtheme.NewProc("DrawThemeTextEx")
	procDwmSetWindowAttribute = dwmapi.NewProc("DwmSetWindowAttribute")
	procDwmGetWindowAttribute = dwmapi.NewProc("DwmGetWindowAttribute")
)

const (
	wsPopup         = 0x80000000
	wsExTopmost     = 0x00000008
	wsExToolwin     = 0x00000080
	wsExLayered     = 0x00080000
	wsExNoActive    = 0x08000000
	wsExTransparent = 0x00000020

	swHide   = 0
	swShow   = 5
	swShowNA = 8

	swpNoSize       = 0x0001
	swpNoMove       = 0x0002
	swpNoActivate   = 0x0010
	swpNoRedraw     = 0x0008
	swpFrameChanged = 0x0020
	swpShowWindow   = 0x0040
	swpHideWindow   = 0x0080

	wmWindowPosChanging = 0x0046
	wmWindowPosChanged  = 0x0047
	wmActivate          = 0x0006
	wmEraseBkgnd        = 0x0014
	wmNcActivate        = 0x0086
	wmDestroy           = 0x0002
	wmClose             = 0x0010
	wmSetIcon           = 0x0080
	wmSetFont           = 0x0030
	wmKeyDown           = 0x0100
	wmCommand           = 0x0111
	wmTimer             = 0x0113
	wmMouseActivate     = 0x0021
	wmMouseMove         = 0x0200
	wmLButtonDown       = 0x0201
	wmLButtonUp         = 0x0202
	wmRButtonDown       = 0x0204
	wmRButtonUp         = 0x0205
	whMouseLL           = 14
	maNoActivate        = 3
	vkLButton           = 1
	vkRButton           = 2
	wmContext           = 0x007B
	wmMouseHover        = 0x02A1
	wmMouseLeave        = 0x02A3
	wmCtlColorStatic    = 0x0138
	wmCtlColorBtn       = 0x0135
	wmDpiChanged        = 0x02E0
	wmTray              = 0x8001

	wsChild        = 0x40000000
	wsVisible      = 0x10000000
	wsCaption      = 0x00C00000
	wsSysMenu      = 0x00080000
	wsClipChildren = 0x02000000
	wsClipSiblings = 0x04000000
	gwHwndPrev     = 3
	wsTabStop      = 0x00010000
	wsGroup        = 0x00020000

	bsAutoRadio    = 0x0009
	bsAutoCheck    = 0x0003
	bsDefPush      = 0x0001
	bmGetCheck     = 0x00F0
	bmSetCheck     = 0x00F1
	bstUnchecked   = 0
	bstChecked     = 1
	swpNoZOrder    = 0x0004
	iconSmall      = 0
	iconBig        = 1
	colorWindow    = 5
	smCxSmIcon     = 49
	monitorNearest = 2
	vkEscape       = 0x1B

	tmeHover = 0x00000001
	tmeLeave = 0x00000002

	csHRedraw = 0x0002
	csVRedraw = 0x0001

	idcArrow = 32512

	imageIcon      = 1
	lrDefaultColor = 0
	appIconID      = 1

	hwndTop        = 0
	hwndBottom     = 1
	hwndNotTopmost = ^uintptr(1)
	hwndTopmost    = ^uintptr(0)

	dwmwaNcRenderingPolicy         = 2
	dwmwaTransitionsForcedDisabled = 3
	dwmNcRenderingDisabled         = 1
	dwmwaCloak                     = 13
	dwmwaCloaked                   = 14
	gwlStyle                       = ^uintptr(15)
	gwlExStyle                     = ^uintptr(19)
	gwlpOwner                      = ^uintptr(7)

	biRGB            = 0
	dibRGBColors     = 0
	fwNormal         = 400
	fwSemibold       = 600
	defaultCharset   = 1
	antialiased      = 4
	clearTypeNatural = 6
	dttTextColor     = 0x00000001
	dttComposited    = 0x00002000

	transparent = 1
	dtCalcRect  = 0x00000400
	dtSingle    = 0x00000020
	dtNoPrefix  = 0x00000800
	dtVCenter   = 0x00000004
	dtNoClip    = 0x00000100

	mfString        = 0
	mfChecked       = 0x0008
	mfPopup         = 0x0010
	mfSeparator     = 0x0800
	tpmReturnCmd    = 0x0100
	tpmRightButton  = 0x0002
	tpmBottomAlign  = 0x0020
	tpmRightAlign   = 0x0008
	idExit          = 100
	idToggleHide    = 101
	idToggleStartup = 102
	idOpenSettings  = 103
	idSchemeQuiet   = 201
	idSchemeTinted  = 202
	idStartupCheck  = 203
	idSettingsClose = 204
	idHeading       = 205
	idQuietHint     = 206
	idTintedHint    = 207
	ssNoPrefix      = 0x0080

	mbIconError = 0x10

	abmGetState = 4
	absAutoHide = 1

	acSrcAlpha = 1
	ulwAlpha   = 2

	colorWhite = 0x00FFFFFF
)

type rect struct {
	Left, Top, Right, Bottom int32
}

type point struct {
	X, Y int32
}

type size struct {
	CX, CY int32
}

type windowPos struct {
	Hwnd            uintptr
	HwndInsertAfter uintptr
	X, Y, Cx, Cy    int32
	Flags           uint32
}

type msg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
}

type wndClassEx struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     uintptr
	HIcon         uintptr
	HCursor       uintptr
	HbrBackground uintptr
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       uintptr
}

type logFont struct {
	Height         int32
	Width          int32
	Escapement     int32
	Orientation    int32
	Weight         int32
	Italic         byte
	Underline      byte
	StrikeOut      byte
	CharSet        byte
	OutPrecision   byte
	ClipPrecision  byte
	Quality        byte
	PitchAndFamily byte
	FaceName       [32]uint16
}

type bitmapInfoHeader struct {
	Size          uint32
	Width         int32
	Height        int32
	Planes        uint16
	BitCount      uint16
	Compression   uint32
	SizeImage     uint32
	XPelsPerMeter int32
	YPelsPerMeter int32
	ClrUsed       uint32
	ClrImportant  uint32
}

type dttOpts struct {
	Size             uint32
	Flags            uint32
	Text             uint32
	Border           uint32
	Shadow           uint32
	TextShadowType   int32
	ShadowOffsetX    int32
	ShadowOffsetY    int32
	BorderSize       int32
	FontPropId       int32
	ColorPropId      int32
	StateId          int32
	ApplyOverlay     int32
	GlowSize         int32
	DrawTextCallback uintptr
	LParam           uintptr
}

type trackMouseEvent struct {
	Size      uint32
	Flags     uint32
	Hwnd      uintptr
	HoverTime uint32
}

type blendFunction struct {
	BlendOp             byte
	BlendFlags          byte
	SourceConstantAlpha byte
	AlphaFormat         byte
}

type notifyIconData struct {
	CbSize           uint32
	HWnd             uintptr
	UID              uint32
	UFlags           uint32
	UCallbackMessage uint32
	HIcon            uintptr
	SzTip            [128]uint16
	DwState          uint32
	DwStateMask      uint32
	SzInfo           [256]uint16
	UVersion         uint32
	SzInfoTitle      [64]uint16
	DwInfoFlags      uint32
	GuidItem         windows.GUID
	HBalloonIcon     uintptr
}

type iconInfo struct {
	FIcon    int32
	XHotspot uint32
	YHotspot uint32
	HbmMask  uintptr
	HbmColor uintptr
}

type monitorInfo struct {
	CbSize    uint32
	RcMonitor rect
	RcWork    rect
	DwFlags   uint32
}

type appBarData struct {
	CbSize           uint32
	_                uint32
	HWnd             uintptr
	UCallbackMessage uint32
	UEdge            uint32
	Rc               rect
	LParam           uintptr
}

func utf16(s string) *uint16 {
	p, err := windows.UTF16PtrFromString(s)
	if err != nil {
		return nil
	}
	return p
}

func messageBox(text string) {
	procMessageBoxW.Call(0, uintptr(unsafe.Pointer(utf16(text))), uintptr(unsafe.Pointer(utf16("taskbar-monitor"))), mbIconError)
}

func alreadyRunning() bool {
	name := utf16(`Local\TaskbarMonitorOverlay`)
	procSetLastError.Call(0)
	handle, _, err := procCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(name)))
	if handle == 0 {
		return false
	}
	if err == windows.ERROR_ALREADY_EXISTS {
		procCloseHandle.Call(handle)
		return true
	}
	return false
}

func moduleHandle() uintptr {
	h, _, _ := procGetModuleHandleW.Call(0)
	return h
}

func enableDPI() {
	// DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 = -4
	procSetProcessDpiAwarenessContext.Call(^uintptr(3))
}
