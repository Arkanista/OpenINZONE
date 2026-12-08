//go:build !linux

package main

import (
	inzoneapp "github.com/Arkanista/OpenINZONE/internal/app"
	"github.com/wailsapp/wails/v3/pkg/application"
)

type noopTray struct{}

func startTray(_ *application.App, _ *application.WebviewWindow, _ *inzoneapp.Service, _ []byte, _ func()) *noopTray {
	return &noopTray{}
}

func (n *noopTray) Stop() {}
