package main

import (
	"fmt"
	"runtime"
)

func main() {
	runtime.LockOSThread()
	defer func() {
		if rec := recover(); rec != nil {
			messageBox(fmt.Sprint(rec))
		}
	}()
	enableDPI()
	if alreadyRunning() {
		return
	}
	loadConfig()
	repairStartupPath()
	primeMetrics()
	ov, err := newOverlay()
	if err != nil {
		messageBox(err.Error())
		return
	}
	ov.loop()
}
