package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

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
	v := startupValue()
	if v == "" {
		return false
	}
	exe, err := currentExePath()
	if err != nil {
		return true
	}
	return sameExePath(v, exe)
}

func setStartup(on bool) {
	if err := writeStartup(on); err != nil {
		messageBox(err.Error())
	}
}

func repairStartupPath() {
	if startupValue() == "" {
		return
	}
	exe, err := currentExePath()
	if err != nil {
		return
	}
	if sameExePath(startupValue(), exe) {
		return
	}
	_ = writeStartup(true)
}

func startupValue() string {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer k.Close()
	v, _, err := k.GetStringValue(runValueName)
	if err != nil {
		return ""
	}
	return v
}

func writeStartup(on bool) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, runKey, registry.SET_VALUE)
	if err != nil {
		return errStartupWrite
	}
	defer k.Close()
	if !on {
		_ = k.DeleteValue(runValueName)
		return nil
	}
	exe, err := currentExePath()
	if err != nil {
		return errStartupPath
	}
	if err := k.SetStringValue(runValueName, `"`+exe+`"`); err != nil {
		return errStartupWrite
	}
	return nil
}

func currentExePath() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return normalizeExePath(exe), nil
}

func sameExePath(a, b string) bool {
	return strings.EqualFold(normalizeExePath(a), normalizeExePath(b))
}

func normalizeExePath(path string) string {
	path = strings.TrimSpace(path)
	path = strings.Trim(path, `"`)
	if path == "" {
		return ""
	}
	if abs, err := filepath.Abs(path); err == nil {
		path = abs
	}
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		path = resolved
	}
	return filepath.Clean(path)
}

var (
	errStartupWrite = startupError("无法修改开机启动")
	errStartupPath  = startupError("无法取得程序路径")
)

type startupError string

func (e startupError) Error() string { return string(e) }
