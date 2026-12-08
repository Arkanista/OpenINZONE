//go:build linux

package main

import (
	"bufio"
	"net"
	"path/filepath"
	"testing"
	"time"

	inzoneapp "github.com/Arkanista/OpenINZONE/internal/app"
)

func TestSingleInstanceLockAndShowActivation(t *testing.T) {
	dir := t.TempDir()

	g1, ok, err := acquireSingleInstanceInDir(dir, true)
	if err != nil || !ok {
		t.Fatalf("first acquire failed: ok=%v err=%v", ok, err)
	}
	defer g1.Release()

	sockPath := filepath.Join(dir, inzoneapp.SocketFilename)
	ln, err := net.Listen("unix", sockPath)
	if err != nil {
		t.Fatalf("listen unix: %v", err)
	}
	defer ln.Close()

	received := make(chan string, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		line, _ := bufio.NewReader(conn).ReadString('\n')
		received <- line
	}()

	g2, ok2, err2 := acquireSingleInstanceInDir(dir, true)
	if err2 != nil {
		t.Fatalf("second acquire unexpected error: %v", err2)
	}
	if ok2 || g2 != nil {
		t.Fatalf("expected second acquire to fail while first lock is held")
	}

	select {
	case cmd := <-received:
		if cmd != "SHOW\n" {
			t.Fatalf("expected SHOW activation command, got %q", cmd)
		}
	case <-time.After(time.Second):
		t.Fatalf("timed out waiting for SHOW IPC notification")
	}

	g1.Release()
	g3, ok3, err3 := acquireSingleInstanceInDir(dir, true)
	if err3 != nil || !ok3 {
		t.Fatalf("re-acquire after release failed: ok=%v err=%v", ok3, err3)
	}
	g3.Release()
}
