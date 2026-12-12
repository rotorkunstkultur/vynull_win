// SPDX-License-Identifier: GPL-3.0-or-later

package nfs

import (
	"context"
	"errors"
	"io"
	"net"
	"sync/atomic"
	"testing"
	"time"
)

// flakyListener fails its first accepts.
type flakyListener struct {
	net.Listener
	failures atomic.Int32
}

func (l *flakyListener) Accept() (net.Conn, error) {
	if l.failures.Add(-1) >= 0 {
		return nil, errors.New("injected accept error")
	}
	return l.Listener.Accept()
}

func TestServeTCPSurvivesAcceptError(t *testing.T) {
	tcp, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer tcp.Close()
	ln := &flakyListener{Listener: tcp}
	ln.failures.Store(3)

	srv := NewServer(t.TempDir())
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		srv.serveTCP(ctx, ln, srv.handleNFS)
	}()
	defer func() {
		cancel()
		tcp.Close()
		<-done
	}()

	conn, err := net.Dial("tcp4", tcp.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(5 * time.Second))

	// An NFS NULL call behind its TCP record marker.
	w := newXDRWriter(64)
	for _, v := range []uint32{7, 0, 2, progNFS, 2, nfsNull, 0, 0, 0, 0} {
		w.putU32(v)
	}
	req := w.bytes()
	var marker [4]byte
	putBE32(marker[:], uint32(len(req))|0x80000000)
	if _, err := conn.Write(append(marker[:], req...)); err != nil {
		t.Fatal(err)
	}
	if _, err := io.ReadFull(conn, marker[:]); err != nil {
		t.Fatalf("no reply after accept errors: %v", err)
	}
	reply := make([]byte, be32(marker[:])&0x7FFFFFFF)
	if _, err := io.ReadFull(conn, reply); err != nil {
		t.Fatal(err)
	}
	if xid := be32(reply); xid != 7 {
		t.Fatalf("reply xid = %d, want 7", xid)
	}
}

func TestServeTCPReturnsWhenListenerClosed(t *testing.T) {
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ln.Close()

	srv := NewServer(t.TempDir())
	done := make(chan struct{})
	go func() {
		defer close(done)
		srv.serveTCP(context.Background(), ln, srv.handleNFS)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("serveTCP did not return on a closed listener")
	}
}
