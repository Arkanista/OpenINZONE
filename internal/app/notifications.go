package app

import (
	"fmt"
	"sync"
	"time"
)

const batteryAlertHysteresis = 3

var batteryAlertThresholds = [...]int{50, 25, 10}

type batteryTrack struct {
	hasLast   bool
	lastLevel int
	notified  map[int]bool
}

type batteryAlert struct {
	title string
	body  string
}

type batteryNotifier struct {
	mu        sync.Mutex
	lastCheck time.Time
	tracks    map[string]*batteryTrack
	sendFn    func(title, body string) error
}

func newBatteryNotifier(sendFn func(title, body string) error) *batteryNotifier {
	return &batteryNotifier{
		tracks: make(map[string]*batteryTrack),
		sendFn: sendFn,
	}
}

func batteryThresholdFor(percent int) (int, bool) {
	// Return lowest breached threshold on first observation.
	if percent <= 10 {
		return 10, true
	}
	if percent <= 25 {
		return 25, true
	}
	if percent <= 50 {
		return 50, true
	}
	return 0, false
}

func formatBatteryAlert(lang string, model string, side string, percent int) batteryAlert {
	sideLabel := side
	switch lang {
	case "pl":
		switch side {
		case "left":
			sideLabel = "Lewa słuchawka"
		case "right":
			sideLabel = "Prawa słuchawka"
		default:
			sideLabel = "Słuchawki"
		}
		return batteryAlert{
			title: fmt.Sprintf("Niski poziom baterii: %s", model),
			body:  fmt.Sprintf("%s: %d%% baterii pozostało", sideLabel, percent),
		}
	case "zh-TW":
		switch side {
		case "left":
			sideLabel = "左耳"
		case "right":
			sideLabel = "右耳"
		default:
			sideLabel = "耳機"
		}
		return batteryAlert{
			title: fmt.Sprintf("耳機電量偏低：%s", model),
			body:  fmt.Sprintf("%s：電量剩餘 %d%%", sideLabel, percent),
		}
	default:
		switch side {
		case "left":
			sideLabel = "Left earbud"
		case "right":
			sideLabel = "Right earbud"
		default:
			sideLabel = "Headset"
		}
		return batteryAlert{
			title: fmt.Sprintf("Low headset battery: %s", model),
			body:  fmt.Sprintf("%s: %d%% battery remaining", sideLabel, percent),
		}
	}
}

func (n *batteryNotifier) evaluateCell(deviceKey string, model string, side string, cell *BatteryCell, lang string) []batteryAlert {
	if cell == nil || cell.Percent < 0 || cell.Percent > 100 {
		return nil
	}
	key := fmt.Sprintf("%s:%s", deviceKey, side)
	tr, ok := n.tracks[key]
	if !ok {
		tr = &batteryTrack{notified: make(map[int]bool)}
		n.tracks[key] = tr
	}

	pct := cell.Percent
	for _, th := range batteryAlertThresholds {
		if pct >= th+batteryAlertHysteresis {
			delete(tr.notified, th)
		}
	}

	if cell.Status == 1 {
		tr.hasLast = true
		tr.lastLevel = pct
		return nil
	}

	var alerts []batteryAlert
	if !tr.hasLast {
		if th, ok := batteryThresholdFor(pct); ok {
			for _, t := range batteryAlertThresholds {
				if t >= th {
					tr.notified[t] = true
				}
			}
			alerts = append(alerts, formatBatteryAlert(lang, model, side, pct))
		}
	} else {
		// When a reading skips multiple thresholds (e.g. 55% -> 25%), emit once for the lowest crossed threshold.
		lowestCrossed := -1
		for _, th := range batteryAlertThresholds {
			if tr.lastLevel > th && pct <= th && !tr.notified[th] {
				tr.notified[th] = true
				lowestCrossed = th
			}
		}
		if lowestCrossed >= 0 {
			alerts = append(alerts, formatBatteryAlert(lang, model, side, pct))
		}
	}

	tr.hasLast = true
	tr.lastLevel = pct
	return alerts
}

func (n *batteryNotifier) processSnapshot(snap BatterySnapshot, cfg AppSettings, now time.Time) {
	if !cfg.BatteryNotifications || !snap.Connected || n.sendFn == nil {
		return
	}

	n.mu.Lock()
	interval := time.Duration(cfg.BatteryPollIntervalSeconds) * time.Second
	if interval <= 0 {
		interval = time.Duration(DefaultBatteryPollSeconds) * time.Second
	}
	if !n.lastCheck.IsZero() && now.Sub(n.lastCheck) < interval {
		n.mu.Unlock()
		return
	}
	n.lastCheck = now

	model := snap.Model
	if model == "" {
		model = "Sony INZONE"
	}

	var alerts []batteryAlert
	if snap.IsBuds {
		alerts = append(alerts, n.evaluateCell(model, model, "left", snap.Battery.Left, cfg.Language)...)
		alerts = append(alerts, n.evaluateCell(model, model, "right", snap.Battery.Right, cfg.Language)...)
	} else {
		alerts = append(alerts, n.evaluateCell(model, model, "headset", snap.Battery.Headset, cfg.Language)...)
	}
	n.mu.Unlock()

	for _, alert := range alerts {
		_ = n.sendFn(alert.title, alert.body)
	}
}

// MaybeNotifyBattery evaluates threshold crossings from a battery snapshot and sends
// Freedesktop alerts respecting BatteryNotifications and BypassDndNotifications settings.
func (s *Service) MaybeNotifyBattery(snap BatterySnapshot) {
	settingsMu.Lock()
	cfg, err := loadSettingsUnlocked()
	settingsMu.Unlock()
	if err != nil {
		cfg = defaultAppSettings()
	}
	s.ensureNotifier().processSnapshot(snap, cfg, time.Now())
}
