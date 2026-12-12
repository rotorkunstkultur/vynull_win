// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"net"
	"strings"
	"testing"
)

func TestInterfaceLine(t *testing.T) {
	v4 := &net.IPNet{IP: net.IPv4(169, 254, 1, 2), Mask: net.CIDRMask(16, 32)}
	v6 := &net.IPNet{IP: net.ParseIP("fe80::1"), Mask: net.CIDRMask(64, 128)}

	got := interfaceLine(net.Interface{Name: "Ethernet 3", Flags: net.FlagUp}, []net.Addr{v6, v4})
	if want := `  "Ethernet 3"  169.254.1.2`; got != want {
		t.Errorf("up: got %q, want %q", got, want)
	}
	got = interfaceLine(net.Interface{Name: "Wi-Fi"}, []net.Addr{v6})
	if want := `  "Wi-Fi"  no IPv4 address (down)`; got != want {
		t.Errorf("down: got %q, want %q", got, want)
	}
}

func TestPrintInterfacesNamesEveryInterface(t *testing.T) {
	ifaces, err := net.Interfaces()
	if err != nil {
		t.Skipf("cannot list interfaces: %v", err)
	}
	var b strings.Builder
	printInterfaces(&b)
	for _, iface := range ifaces {
		if !strings.Contains(b.String(), `"`+iface.Name+`"`) {
			t.Errorf("%q missing from:\n%s", iface.Name, b.String())
		}
	}
}
