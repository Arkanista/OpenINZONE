package app

import (
	"testing"
	"time"
)

func TestBatteryNotifierThresholdsHysteresisAndCaseExclusion(t *testing.T) {
	var sent []batteryAlert
	n := newBatteryNotifier(func(title, body string) error {
		sent = append(sent, batteryAlert{title: title, body: body})
		return nil
	})
	cfg := AppSettings{
		BatteryNotifications:       true,
		BypassDndNotifications:     true,
		BatteryPollIntervalSeconds: 60,
		Language:                   "pl",
	}
	now := time.Now()

	// Case low (5%) must never trigger alert, healthy buds (80/82) must not trigger alert
	n.processSnapshot(BatterySnapshot{
		Connected: true,
		Model:     "INZONE Buds",
		IsBuds:    true,
		Battery: BatteryState{
			Left:  &BatteryCell{Percent: 80, Status: 0},
			Right: &BatteryCell{Percent: 82, Status: 0},
			Case:  &BatteryCell{Percent: 5, Status: 0},
		},
	}, cfg, now)
	if len(sent) != 0 {
		t.Fatalf("expected 0 alerts, got %+v", sent)
	}

	// Left crosses 50% -> fires once
	n.processSnapshot(BatterySnapshot{
		Connected: true,
		Model:     "INZONE Buds",
		IsBuds:    true,
		Battery: BatteryState{
			Left:  &BatteryCell{Percent: 50, Status: 0},
			Right: &BatteryCell{Percent: 55, Status: 0},
			Case:  &BatteryCell{Percent: 5, Status: 0},
		},
	}, cfg, now.Add(time.Minute))
	if len(sent) != 1 {
		t.Fatalf("expected 1 alert at 50%%, got %d: %+v", len(sent), sent)
	}

	// Bounce 50 -> 51 -> 50 within hysteresis (50+3=53) -> must NOT re-fire
	n.processSnapshot(BatterySnapshot{
		Connected: true, Model: "INZONE Buds", IsBuds: true,
		Battery: BatteryState{Left: &BatteryCell{Percent: 51, Status: 0}, Right: &BatteryCell{Percent: 55, Status: 0}},
	}, cfg, now.Add(2*time.Minute))
	n.processSnapshot(BatterySnapshot{
		Connected: true, Model: "INZONE Buds", IsBuds: true,
		Battery: BatteryState{Left: &BatteryCell{Percent: 50, Status: 0}, Right: &BatteryCell{Percent: 55, Status: 0}},
	}, cfg, now.Add(3*time.Minute))
	if len(sent) != 1 {
		t.Fatalf("expected hysteresis to suppress duplicate 50%% alert, got %+v", sent)
	}

	// Charging state at 25% -> must NOT fire alert
	n.processSnapshot(BatterySnapshot{
		Connected: true, Model: "INZONE Buds", IsBuds: true,
		Battery: BatteryState{Left: &BatteryCell{Percent: 25, Status: 1}, Right: &BatteryCell{Percent: 55, Status: 0}},
	}, cfg, now.Add(4*time.Minute))
	if len(sent) != 1 {
		t.Fatalf("expected charging bud not to trigger alert, got %+v", sent)
	}

	// Re-arm above 53% then discharge again through 50%, 25%, 10%
	n.processSnapshot(BatterySnapshot{
		Connected: true, Model: "INZONE Buds", IsBuds: true,
		Battery: BatteryState{Left: &BatteryCell{Percent: 54, Status: 0}, Right: &BatteryCell{Percent: 25, Status: 0}},
	}, cfg, now.Add(5*time.Minute))
	if len(sent) != 2 {
		t.Fatalf("expected right earbud 25%% alert, got %+v", sent)
	}

	// Notifications disabled -> 0 new alerts
	cfg.BatteryNotifications = false
	n.processSnapshot(BatterySnapshot{
		Connected: true, Model: "INZONE Buds", IsBuds: true,
		Battery: BatteryState{Left: &BatteryCell{Percent: 10, Status: 0}, Right: &BatteryCell{Percent: 10, Status: 0}},
	}, cfg, now.Add(6*time.Minute))
	if len(sent) != 2 {
		t.Fatalf("expected disabled alerts not to fire, got %+v", sent)
	}
}
