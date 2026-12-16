package main

import "golang.org/x/sys/windows"

func syscallCallback(fn any) uintptr {
	return windows.NewCallback(fn)
}

func wndProc(hwnd, msg, wparam, lparam uintptr) uintptr {
	if current != nil && hwnd == current.hwnd {
		switch msg {
		case wmMouseActivate:
			return maNoActivate
		case wmEraseBkgnd, wmLButtonDown, wmLButtonUp, wmRButtonDown:
			return 0
		case wmTimer:
			if wparam == 2 {
				current.pollHover()
			} else {
				current.tick()
			}
			return 0
		case wmRButtonUp, wmContext:
			current.popup()
			return 0
		case wmTray:
			current.onTray(lparam)
			return 0
		case wmClose, wmDestroy:
			removeMouseHook()
			current.removeTray()
			procPostQuitMessage.Call(0)
			return 0
		}
		if current.trayCreatedMsg != 0 && msg == uintptr(current.trayCreatedMsg) {
			current.trayAdded = false
			current.addTray()
			return 0
		}
	}
	if current != nil && hwnd == current.settings {
		return current.settingsProc(hwnd, msg, wparam, lparam)
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, msg, wparam, lparam)
	return r
}
