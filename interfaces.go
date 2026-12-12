// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"fmt"
	"io"
	"net"
	"strings"
)

// printInterfaces lists the names --interface accepts, with the IPv4 address
// of each. Windows names adapters "Ethernet 3" or "Wi-Fi", which are hard to
// guess and need quotes on the command line when they contain spaces.
func printInterfaces(w io.Writer) {
	ifaces, err := net.Interfaces()
	if err != nil {
		fmt.Fprintf(w, "could not list network interfaces: %v\n", err)
		return
	}
	lines := make([]string, 0, len(ifaces))
	for _, iface := range ifaces {
		addrs, err := iface.Addrs()
		if err != nil {
			addrs = nil
		}
		lines = append(lines, interfaceLine(iface, addrs))
	}
	fmt.Fprintln(w, "Available interfaces (quote names that contain spaces):")
	for _, line := range lines {
		fmt.Fprintln(w, line)
	}
}

// interfaceLine formats one entry of the list: the quoted name, its IPv4
// addresses, and whether the interface is down.
func interfaceLine(iface net.Interface, addrs []net.Addr) string {
	var ips []string
	for _, a := range addrs {
		if ipNet, ok := a.(*net.IPNet); ok && ipNet.IP.To4() != nil {
			ips = append(ips, ipNet.IP.String())
		}
	}
	line := `  "` + iface.Name + `"  `
	if len(ips) == 0 {
		line += "no IPv4 address"
	} else {
		line += strings.Join(ips, ", ")
	}
	if iface.Flags&net.FlagUp == 0 {
		line += " (down)"
	}
	return line
}
