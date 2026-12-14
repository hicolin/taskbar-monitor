package main

import (
	"encoding/json"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows/registry"
)

const (
	schemeQuiet  = "quiet"
	schemeTinted = "tinted"
	runKey       = `Software\Microsoft\Windows\CurrentVersion\Run`
	runValueName = "taskbar-monitor"
)

var currentScheme = schemeQuiet

func scheme() string {
	return currentScheme
}

func setScheme(id string) {
	if id != schemeTinted {
		id = schemeQuiet
	}
	if currentScheme == id {
		return
	}
	currentScheme = id
	saveConfig()
}

type storedConfig struct {
	Scheme string `json:"scheme"`
}

func loadConfig() {
	path, err := configPath()
	if err != nil {
		return
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var cfg storedConfig
	if json.Unmarshal(data, &cfg) != nil {
		return
	}
	if cfg.Scheme == schemeTinted {
		currentScheme = schemeTinted
	}
}

func saveConfig() {
	path, err := configPath()
	if err != nil {
		return
	}
	data, err := json.MarshalIndent(storedConfig{Scheme: currentScheme}, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(path, append(data, '\n'), 0o644)
}

func configPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir = filepath.Join(dir, "taskbar-monitor")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.json"), nil
}

func startupEnabled() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	v, _, err := k.GetStringValue(runValueName)
	return err == nil && v != ""
}

func setStartup(on bool) {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, runKey, registry.SET_VALUE)
	if err != nil {
		messageBox("无法修改开机启动")
		return
	}
	defer k.Close()
	if !on {
		_ = k.DeleteValue(runValueName)
		return
	}
	exe, err := os.Executable()
	if err != nil {
		messageBox("无法取得程序路径")
		return
	}
	if err := k.SetStringValue(runValueName, `"`+exe+`"`); err != nil {
		messageBox("无法写入开机启动")
	}
}
