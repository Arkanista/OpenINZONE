package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAppSettingsAndAutostart(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmp)

	svc := NewService()
	initial, err := svc.GetAppSettings()
	if err != nil {
		t.Fatalf("GetAppSettings: %v", err)
	}
	if !initial.CloseToTray || initial.LaunchAtLogin || !initial.BatteryNotifications || !initial.BypassDndNotifications {
		t.Fatalf("unexpected defaults: %+v", initial)
	}
	if !svc.ShouldCloseToTray() {
		t.Fatalf("expected ShouldCloseToTray=true by default")
	}

	updated, err := svc.SaveAppSettings(AppSettings{
		CloseToTray:            false,
		LaunchAtLogin:          true,
		BatteryNotifications:   false,
		BypassDndNotifications: false,
	})
	if err != nil {
		t.Fatalf("SaveAppSettings enable: %v", err)
	}
	if updated.CloseToTray || !updated.LaunchAtLogin || updated.BatteryNotifications || updated.BypassDndNotifications {
		t.Fatalf("unexpected saved settings: %+v", updated)
	}
	if svc.ShouldCloseToTray() {
		t.Fatalf("expected ShouldCloseToTray=false after save")
	}

	desktopPath := filepath.Join(tmp, "autostart", "openinzone.desktop")
	raw, err := os.ReadFile(desktopPath)
	if err != nil {
		t.Fatalf("expected autostart desktop file %s: %v", desktopPath, err)
	}
	text := string(raw)
	if !strings.Contains(text, "--tray") || !strings.Contains(text, "Name=OpenINZONE") {
		t.Fatalf("unexpected autostart file contents:\n%s", text)
	}

	updated, err = svc.SaveAppSettings(AppSettings{
		CloseToTray:            true,
		LaunchAtLogin:          false,
		BatteryNotifications:   true,
		BypassDndNotifications: true,
	})
	if err != nil {
		t.Fatalf("SaveAppSettings disable: %v", err)
	}
	if updated.LaunchAtLogin {
		t.Fatalf("expected LaunchAtLogin=false")
	}
	if _, err := os.Stat(desktopPath); !os.IsNotExist(err) {
		t.Fatalf("expected autostart file removed, got err=%v", err)
	}
}
