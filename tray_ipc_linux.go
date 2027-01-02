//go:build linux

package main

import (
	"bufio"
	"log"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"

	inzoneapp "github.com/Arkanista/OpenINZONE/internal/app"
	"github.com/godbus/dbus/v5"
)

func windowSocketPath() string {
	return filepath.Join(filepath.Dir(inzoneapp.SocketPath()), "openinzone-window.sock")
}

func startWindowControlServer(onShow func()) func() {
	sockPath := windowSocketPath()
	_ = os.MkdirAll(filepath.Dir(sockPath), 0o700)
	_ = os.Remove(sockPath)
	ln, err := net.Listen("unix", sockPath)
	if err != nil {
		log.Printf("openinzone window IPC socket failed: %v", err)
		return func() {}
	}
	_ = os.Chmod(sockPath, 0o600)

	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func(conn net.Conn) {
				defer conn.Close()
				_ = conn.SetDeadline(time.Now().Add(2 * time.Second))
				scanner := bufio.NewScanner(conn)
				if !scanner.Scan() {
					return
				}
				if strings.TrimSpace(scanner.Text()) == "SHOW" && onShow != nil {
					onShow()
				}
			}(c)
		}
	}()

	return func() {
		_ = ln.Close()
		_ = os.Remove(sockPath)
	}
}

func (t *linuxTray) startIPC() {
	sockPath := inzoneapp.SocketPath()
	_ = os.MkdirAll(filepath.Dir(sockPath), 0o700)
	_ = os.Remove(sockPath)
	ln, err := net.Listen("unix", sockPath)
	if err != nil {
		log.Printf("openinzone IPC socket failed: %v", err)
		return
	}
	_ = os.Chmod(sockPath, 0o600)
	t.ipcLn = ln

	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go t.handleIPCConn(c)
		}
	}()
}

func (t *linuxTray) handleIPCConn(c net.Conn) {
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(2 * time.Second))
	scanner := bufio.NewScanner(c)
	if !scanner.Scan() {
		return
	}
	cmd := strings.TrimSpace(scanner.Text())
	switch {
	case cmd == "SHOW":
		if t.onShow != nil {
			go t.onShow()
		}
		t.TriggerRefresh()
	case cmd == "REFRESH":
		t.TriggerRefresh()
	case cmd == "QUIT":
		if t.onQuit != nil {
			go t.onQuit()
		}
	case strings.HasPrefix(cmd, "SET_ANC:"):
		modeStr := strings.TrimPrefix(cmd, "SET_ANC:")
		if t.service != nil {
			_, _ = t.service.SetAmbientByName(modeStr)
		}
		t.TriggerRefresh()
	}
}

func (t *linuxTray) watchSleepResume() {
	sysConn, err := dbus.ConnectSystemBus()
	if err != nil {
		return
	}
	defer func() { _ = sysConn.Close() }()

	if err := sysConn.AddMatchSignal(
		dbus.WithMatchObjectPath("/org/freedesktop/login1"),
		dbus.WithMatchInterface("org.freedesktop.login1.Manager"),
		dbus.WithMatchMember("PrepareForSleep"),
	); err != nil {
		return
	}

	sc := make(chan *dbus.Signal, 4)
	sysConn.Signal(sc)
	for {
		select {
		case sig := <-sc:
			if sig == nil {
				return
			}
			if len(sig.Body) >= 1 {
				if goingToSleep, ok := sig.Body[0].(bool); ok && !goingToSleep {
					select {
					case <-time.After(1500 * time.Millisecond):
						t.registerWatcher()
						t.TriggerRefresh()
					case <-t.stopCh:
						return
					}
				}
			}
		case <-t.stopCh:
			return
		}
	}
}
