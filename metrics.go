package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/mem"
	"github.com/shirou/gopsutil/v4/net"
)

type snapshot struct {
	up, down               float64
	cpu, mem               float64
	memUsed, memTotal      uint64
	sessionUp, sessionDown uint64
	hasRate                bool
}

type nicBytes struct {
	sent, recv uint64
}

var (
	prevNIC     map[string]nicBytes
	prevAt      time.Time
	sessionUp   uint64
	sessionDown uint64
)

func primeMetrics() {
	_, _ = cpu.Percent(0, false)
	_, _, _ = readRates()
}

func readSnapshot() snapshot {
	used, total, pct := readMem()
	s := snapshot{mem: pct, memUsed: used, memTotal: total}
	if p, err := cpu.Percent(0, false); err == nil && len(p) > 0 {
		s.cpu = clampPct(p[0])
	}
	s.mem = clampPct(s.mem)
	up, down, ok := readRates()
	s.up, s.down, s.hasRate = up, down, ok
	s.sessionUp, s.sessionDown = sessionUp, sessionDown
	return s
}

func readMem() (used, total uint64, pct float64) {
	vm, err := mem.VirtualMemory()
	if err != nil {
		return 0, 0, 0
	}
	return vm.Used, vm.Total, vm.UsedPercent
}

func readRates() (up, down float64, ok bool) {
	counters, err := net.IOCounters(true)
	now := time.Now()
	if err != nil {
		return 0, 0, false
	}
	cur := make(map[string]nicBytes, len(counters))
	var sent, recv uint64
	for _, c := range counters {
		if skipNIC(c.Name) {
			continue
		}
		cur[c.Name] = nicBytes{c.BytesSent, c.BytesRecv}
		prev, exists := prevNIC[c.Name]
		if !exists {
			continue
		}
		if c.BytesSent >= prev.sent {
			sent += c.BytesSent - prev.sent
		}
		if c.BytesRecv >= prev.recv {
			recv += c.BytesRecv - prev.recv
		}
	}
	dt := now.Sub(prevAt).Seconds()
	hadPrev := prevNIC != nil && dt >= 0.2
	prevNIC = cur
	prevAt = now
	if !hadPrev {
		return 0, 0, false
	}
	sessionUp += sent
	sessionDown += recv
	return float64(sent) / dt, float64(recv) / dt, true
}

func formatBytes(n uint64) string {
	f := float64(n)
	const (
		kb = 1024.0
		mb = 1024 * kb
		gb = 1024 * mb
	)
	switch {
	case f >= gb:
		return fmt.Sprintf("%.2f GB", f/gb)
	case f >= mb:
		return fmt.Sprintf("%.1f MB", f/mb)
	case f >= kb:
		return fmt.Sprintf("%.0f KB", f/kb)
	default:
		return fmt.Sprintf("%d B", n)
	}
}

func formatMemPair(used, total uint64) string {
	if total == 0 {
		return "—"
	}
	if total >= 1<<30 {
		gb := float64(uint64(1) << 30)
		return fmt.Sprintf("%.1f / %.1f GB", float64(used)/gb, float64(total)/gb)
	}
	mb := float64(uint64(1) << 20)
	return fmt.Sprintf("%.0f / %.0f MB", float64(used)/mb, float64(total)/mb)
}

func skipNIC(name string) bool {
	n := strings.ToLower(name)
	if n == "lo" {
		return true
	}
	for _, part := range []string{
		"loopback",
		"isatap",
		"teredo",
		"6to4",
		"vethernet",
		"vswitch",
		"hyper-v",
		"virtual",
		"本地连接*",
		"local area connection*",
		"vmware",
		"virtualbox",
		"vbox",
		"docker",
		"wsl",
		"bluetooth",
		"蓝牙",
		"vpn",
		"tap-",
		"tun",
		"npcap",
		"wan miniport",
		"wi-fi direct",
		"kernel debug",
	} {
		if strings.Contains(n, part) {
			return true
		}
	}
	return false
}

func clampPct(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}
