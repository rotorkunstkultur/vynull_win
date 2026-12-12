// SPDX-License-Identifier: GPL-3.0-or-later

package nfs

import (
	"context"
	"errors"
	"net"
	"sync/atomic"
	"testing"
	"time"
)

// flakyConn fails its first reads with a non-timeout error.
type flakyConn struct {
	*net.UDPConn
	failures atomic.Int32
}

func (c *flakyConn) ReadFromUDP(b []byte) (int, *net.UDPAddr, error) {
	if c.failures.Add(-1) >= 0 {
		return 0, nil, errors.New("injected read error")
	}
	return c.UDPConn.ReadFromUDP(b)
}

func TestServeUDPSurvivesReadError(t *testing.T) {
	udp, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer udp.Close()
	conn := &flakyConn{UDPConn: udp}
	conn.failures.Store(3)

	srv := NewServer(t.TempDir())
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		srv.serveUDP(ctx, conn, srv.handleMount, false, false)
	}()
	defer func() {
		cancel()
		<-done
	}()

	c := newClient(net.IPv4(127, 0, 0, 1), 5*time.Second)
	c.mountAddr = udp.LocalAddr().(*net.UDPAddr)
	if _, err := c.mount("/C/"); err != nil {
		t.Fatalf("mount after read errors: %v", err)
	}
}

func TestServeUDPReturnsWhenConnClosed(t *testing.T) {
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	conn.Close()

	srv := NewServer(t.TempDir())
	done := make(chan struct{})
	go func() {
		defer close(done)
		srv.serveUDP(context.Background(), conn, srv.handleMount, false, false)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("serveUDP did not return on a closed connection")
	}
}
