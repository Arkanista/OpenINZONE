//go:build linux

package main

import (
	"errors"
	"net"
	"os"
	"path/filepath"
	"syscall"
	"time"

	inzoneapp "github.com/Arkanista/OpenINZONE/internal/app"
)

type instanceGuard struct {
	file *os.File
}

func acquireSingleInstance(activateExisting bool) (*instanceGuard, bool, error) {
	return acquireSingleInstanceInDir(inzoneapp.RuntimeDir(), activateExisting)
}

func acquireSingleInstanceInDir(runtimeDir string, activateExisting bool) (*instanceGuard, bool, error) {
	if err := os.MkdirAll(runtimeDir, 0o700); err != nil {
		return nil, false, err
	}
	lockPath := filepath.Join(runtimeDir, "openinzone.lock")
	f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, false, err
	}

	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = f.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) || errors.Is(err, syscall.EAGAIN) {
			if activateExisting {
				notifyRunningInstance(filepath.Join(runtimeDir, inzoneapp.SocketFilename), "SHOW\n")
			} else {
				notifyRunningInstance(filepath.Join(runtimeDir, inzoneapp.SocketFilename), "REFRESH\n")
			}
			return nil, false, nil
		}
		return nil, false, err
	}

	return &instanceGuard{file: f}, true, nil
}

func notifyRunningInstance(sockPath string, cmd string) {
	conn, err := net.DialTimeout("unix", sockPath, 500*time.Millisecond)
	if err != nil {
		return
	}
	defer conn.Close()
	_ = conn.SetWriteDeadline(time.Now().Add(500 * time.Millisecond))
	_, _ = conn.Write([]byte(cmd))
}

func (g *instanceGuard) Release() {
	if g == nil || g.file == nil {
		return
	}
	_ = syscall.Flock(int(g.file.Fd()), syscall.LOCK_UN)
	_ = g.file.Close()
	g.file = nil
}
