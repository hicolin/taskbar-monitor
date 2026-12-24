package main

import "testing"

func TestSameExePath(t *testing.T) {
	a := `D:\Projects\Go\taskbar-monitor\taskbar-monitor.exe`
	b := `"d:\Projects\Go\taskbar-monitor\taskbar-monitor.exe"`
	if !sameExePath(a, b) {
		t.Fatal("quoted and differently cased paths should match")
	}
	if sameExePath(a, `D:\Other\taskbar-monitor.exe`) {
		t.Fatal("different paths should not match")
	}
}
