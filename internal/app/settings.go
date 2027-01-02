package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

const (
	DefaultBatteryPollSeconds = 60
	MinBatteryPollSeconds     = 25
	MaxBatteryPollSeconds     = 3600
)

// AppSettings stores desktop integration and notification preferences.
type AppSettings struct {
	CloseToTray                bool   `json:"closeToTray"`
	LaunchAtLogin              bool   `json:"launchAtLogin"`
	BatteryNotifications       bool   `json:"batteryNotifications"`
	BypassDndNotifications     bool   `json:"bypassDndNotifications"`
	BatteryPollIntervalSeconds int    `json:"batteryPollIntervalSeconds"`
	Language                   string `json:"language"`
}

var settingsMu sync.Mutex

func defaultAppSettings() AppSettings {
	return AppSettings{
		CloseToTray:                true,
		LaunchAtLogin:              false,
		BatteryNotifications:       true,
		BypassDndNotifications:     true,
		BatteryPollIntervalSeconds: DefaultBatteryPollSeconds,
		Language:                   detectSystemLanguage(),
	}
}

func detectSystemLanguage() string {
	for _, env := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		v := strings.ToLower(strings.TrimSpace(os.Getenv(env)))
		if v == "" {
			continue
		}
		switch {
		case strings.HasPrefix(v, "es"):
			return "es"
		case strings.HasPrefix(v, "pt"):
			return "pt-BR"
		case strings.HasPrefix(v, "fr"):
			return "fr"
		case strings.HasPrefix(v, "de"):
			return "de"
		case strings.HasPrefix(v, "ja"):
			return "ja"
		case strings.HasPrefix(v, "pl"):
			return "pl"
		case strings.HasPrefix(v, "zh"):
			return "zh-TW"
		default:
			return "en"
		}
	}
	return "en"
}

func normalizeAppSettings(cfg AppSettings) AppSettings {
	if cfg.BatteryPollIntervalSeconds < MinBatteryPollSeconds || cfg.BatteryPollIntervalSeconds > MaxBatteryPollSeconds {
		cfg.BatteryPollIntervalSeconds = DefaultBatteryPollSeconds
	}
	switch cfg.Language {
	case "en", "es", "pt-BR", "fr", "de", "ja", "pl", "zh-TW":
	default:
		cfg.Language = detectSystemLanguage()
	}
	return cfg
}

func settingsFilePath() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		home, herr := os.UserHomeDir()
		if herr != nil {
			return "", err
		}
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(base, "openinzone", "settings.json"), nil
}

func loadSettingsUnlocked() (AppSettings, error) {
	cfg := defaultAppSettings()
	path, err := settingsFilePath()
	if err != nil {
		return cfg, err
	}
	data, err := os.ReadFile(path)
	if err == nil {
		_ = json.Unmarshal(data, &cfg)
	} else if !os.IsNotExist(err) {
		return cfg, err
	}
	cfg.LaunchAtLogin = isAutostartEnabled()
	return normalizeAppSettings(cfg), nil
}

func saveSettingsUnlocked(cfg AppSettings) error {
	path, err := settingsFilePath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	payload, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(payload, '\n'), 0o644)
}

// GetAppSettings returns persisted desktop and notification settings.
func (s *Service) GetAppSettings() (AppSettings, error) {
	settingsMu.Lock()
	defer settingsMu.Unlock()
	return loadSettingsUnlocked()
}

// SaveAppSettings persists settings and synchronizes XDG autostart state.
func (s *Service) SaveAppSettings(next AppSettings) (AppSettings, error) {
	settingsMu.Lock()
	defer settingsMu.Unlock()

	if err := setAutostartEnabled(next.LaunchAtLogin); err != nil {
		return next, err
	}
	next.LaunchAtLogin = isAutostartEnabled()
	next = normalizeAppSettings(next)
	if err := saveSettingsUnlocked(next); err != nil {
		return next, err
	}
	return next, nil
}

// ShouldCloseToTray reports whether closing the main window minimizes to tray.
func (s *Service) ShouldCloseToTray() bool {
	settingsMu.Lock()
	defer settingsMu.Unlock()
	cfg, err := loadSettingsUnlocked()
	if err != nil {
		return true
	}
	return cfg.CloseToTray
}
