package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestStatusBridgeModesAndSnapshot(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_RUNTIME_DIR", tmp)

	cases := map[string]struct {
		mode int
		name string
	}{
		"anc":           {1, "anc"},
		"ambient":       {2, "ambient"},
		"ambient_aware": {2, "ambient"},
		"custom":        {3, "custom"},
		"talk_thru":     {3, "custom"},
		"off":           {0, "off"},
	}
	for input, want := range cases {
		gotMode, gotName, ok := ParseAmbientModeString(input)
		if !ok || gotMode != want.mode || gotName != want.name {
			t.Fatalf("ParseAmbientModeString(%q) = (%d, %q, %v), want (%d, %q, true)", input, gotMode, gotName, ok, want.mode, want.name)
		}
	}

	svc := NewService()
	updateBridgeFromDeviceState(&DeviceState{
		Device: DeviceSummary{
			Model:     "INZONE Buds",
			ProductID: 0x0ec2,
			Path:      "/dev/hidraw9",
			IsBuds:    true,
		},
		FirmwareRaw:     "0102",
		Ambient:         &AmbientState{Mode: 1, AmbientPercent: 60, VoiceFocus: true},
		HeadphoneVolume: &VolumeState{Mute: 0, Percent: 22},
		MicVolume:       &VolumeState{Mute: 1, Percent: 80},
	})

	snap := BatterySnapshot{
		Connected: true,
		Model:     "INZONE Buds",
		IsBuds:    true,
		Battery: BatteryState{
			Left:  &BatteryCell{Percent: 28, Status: 0},
			Right: &BatteryCell{Percent: 25, Status: 1},
			Case:  &BatteryCell{Percent: 95, Status: 0},
		},
	}

	if err := svc.WriteStatusSnapshot(snap, "app", true); err != nil {
		t.Fatalf("WriteStatusSnapshot: %v", err)
	}

	outPath := filepath.Join(tmp, StatusFilename)
	raw, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("read snapshot: %v", err)
	}
	var decoded PlasmoidStatus
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("unmarshal snapshot: %v", err)
	}
	if decoded.Schema != StatusSchemaVersion || decoded.ANCMode != "anc" || !decoded.EarbudsConnected || decoded.StatusCode != "connected" {
		t.Fatalf("unexpected decoded status: %+v", decoded)
	}
	if decoded.Battery.Left == nil || *decoded.Battery.Left != 28 || !decoded.Battery.RightCharging || *decoded.Battery.Case != 95 {
		t.Fatalf("unexpected battery fields: %+v", decoded.Battery)
	}
	if !decoded.Audio.Available || decoded.Audio.OutputVolume != 22 || !decoded.Audio.MicMuted {
		t.Fatalf("unexpected audio fields: %+v", decoded.Audio)
	}

	svc.ClearStatusSnapshot()
	if _, err := os.Stat(outPath); !os.IsNotExist(err) {
		t.Fatalf("expected snapshot removed on ClearStatusSnapshot, got err=%v", err)
	}

	// Verify standby status when USB dongle is plugged in but earbuds are inside closed case.
	inCaseSnap := BatterySnapshot{
		Connected: true,
		Model:     "INZONE Buds",
		IsBuds:    true,
		Battery:   BatteryState{},
	}
	inCaseStatus := svc.BuildPlasmoidStatus(inCaseSnap, "app", true)
	if inCaseStatus.EarbudsConnected || inCaseStatus.StatusCode != "in_case" {
		t.Fatalf("expected standby in_case status when earbuds silent in case, got %+v", inCaseStatus)
	}
}
