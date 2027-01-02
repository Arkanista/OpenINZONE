//go:build !linux

package main

import (
	inzoneapp "github.com/Arkanista/OpenINZONE/internal/app"
)

type noopTray struct{}

func runTrayHost(_ bool, _ *inzoneapp.Service, _ []byte) bool {
	return false
}

func startTray(_ *inzoneapp.Service, _ []byte, _ func(), _ func(), _ func()) *noopTray {
	return &noopTray{}
}

func notifyRunningInstance(_ string, _ string) {}

func startWindowControlServer(_ func()) func() {
	return func() {}
}

func (n *noopTray) Stop() {}
