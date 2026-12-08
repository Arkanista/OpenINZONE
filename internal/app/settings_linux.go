//go:build linux

package app

import (
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/godbus/dbus/v5"
)

const (
	autostartFileName       = "openinzone.desktop"
	legacyAutostartFileName = "linzone-hub.desktop"
	notifyBusName           = "org.freedesktop.Notifications"
	notifyBusPath           = "/org/freedesktop/Notifications"
	notifyBusIface          = "org.freedesktop.Notifications"
	githubAuthorURL         = "https://github.com/Arkanista"
	githubRepoURL           = "https://github.com/Arkanista/OpenINZONE"
)

func autostartDirPath() (string, error) {
	if xdg := strings.TrimSpace(os.Getenv("XDG_CONFIG_HOME")); xdg != "" {
		return filepath.Join(xdg, "autostart"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "autostart"), nil
}

func autostartFilePath() (string, error) {
	dir, err := autostartDirPath()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, autostartFileName), nil
}

func resolveAutostartExec() string {
	if _, err := exec.LookPath("openinzone"); err == nil {
		return "openinzone --tray"
	}
	if exe, err := os.Executable(); err == nil && exe != "" {
		return fmt.Sprintf("%q --tray", exe)
	}
	return "openinzone --tray"
}

func buildAutostartDesktop() string {
	return fmt.Sprintf(`[Desktop Entry]
Type=Application
Name=OpenINZONE
GenericName=Sony INZONE Controller
Comment=Linux controller for Sony INZONE devices
Exec=%s
Icon=openinzone
Terminal=false
Categories=Settings;HardwareSettings;
StartupWMClass=OpenINZONE
X-GNOME-Autostart-enabled=true
`, resolveAutostartExec())
}

func isAutostartEnabled() bool {
	path, err := autostartFilePath()
	if err != nil {
		return false
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	for _, line := range strings.Split(string(raw), "\n") {
		trimmed := strings.ToLower(strings.TrimSpace(line))
		if trimmed == "hidden=true" || trimmed == "x-gnome-autostart-enabled=false" {
			return false
		}
	}
	return true
}

func setAutostartEnabled(enabled bool) error {
	path, err := autostartFilePath()
	if err != nil {
		return err
	}
	// Clean up any legacy LINZONE Hub autostart entry to avoid double launches.
	_ = os.Remove(filepath.Join(filepath.Dir(path), legacyAutostartFileName))

	if enabled {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		return os.WriteFile(path, []byte(buildAutostartDesktop()), 0o644)
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// SendDesktopNotification sends a Freedesktop notification, setting Critical urgency
// when DND bypass is enabled so alerts still surface during Do Not Disturb mode.
func (s *Service) SendDesktopNotification(title string, body string) error {
	settingsMu.Lock()
	cfg, err := loadSettingsUnlocked()
	settingsMu.Unlock()

	bypassDnd := true
	if err == nil {
		bypassDnd = cfg.BypassDndNotifications
	}

	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return fmt.Errorf("connect session bus: %w", err)
	}
	defer conn.Close()

	urgency := byte(1)
	timeoutMs := int32(7000)
	if bypassDnd {
		urgency = byte(2)
		timeoutMs = 10000
	}

	hints := map[string]dbus.Variant{
		"urgency":       dbus.MakeVariant(urgency),
		"desktop-entry": dbus.MakeVariant("openinzone"),
		"category":      dbus.MakeVariant("device"),
	}

	obj := conn.Object(notifyBusName, dbus.ObjectPath(notifyBusPath))
	call := obj.Call(
		notifyBusIface+".Notify",
		0,
		"OpenINZONE",
		uint32(0),
		"openinzone",
		title,
		body,
		[]string{},
		hints,
		timeoutMs,
	)
	if call.Err != nil {
		return fmt.Errorf("send desktop notification: %w", call.Err)
	}
	return nil
}

// OpenExternalURL opens a validated https URL in the desktop default browser.
func (s *Service) OpenExternalURL(rawURL string) error {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" {
		return fmt.Errorf("unsupported external URL: %q", rawURL)
	}
	return exec.Command("xdg-open", parsed.String()).Start()
}
