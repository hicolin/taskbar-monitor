package main

import "testing"

func TestSkipNIC(t *testing.T) {
	keep := []string{"WLAN", "以太网", "Ethernet", "Wi-Fi", "本地连接"}
	skip := []string{
		"Loopback Pseudo-Interface 1",
		"lo",
		"isatap.{GUID}",
		"vEthernet (FSE HostVnic)",
		"vEthernet (WSL)",
		"vSwitch (FSE Switch)",
		"Hyper-V Virtual Ethernet Adapter",
		"本地连接* 1",
		"Local Area Connection* 2",
		"蓝牙网络连接",
		"Bluetooth Device (Personal Area Network)",
		"VMware Network Adapter VMnet8",
	}
	for _, name := range keep {
		if skipNIC(name) {
			t.Errorf("kept adapter skipped: %s", name)
		}
	}
	for _, name := range skip {
		if !skipNIC(name) {
			t.Errorf("virtual adapter kept: %s", name)
		}
	}
}
