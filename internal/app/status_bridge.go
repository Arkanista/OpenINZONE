package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	AppVersion          = "0.1.0"
	FlatpakAppID        = "io.github.Arkanista.OpenINZONE"
	StatusSchemaVersion = 1
	StatusFilename      = "openinzone-status.json"
	SocketFilename      = "openinzone.sock"
)

type PlasmoidBattery struct {
	Headset         *int    `json:"headset"`
	Left            *int    `json:"left"`
	Right           *int    `json:"right"`
	Case            *int    `json:"case"`
	HeadsetCharging bool    `json:"headset_charging"`
	LeftCharging    bool    `json:"left_charging"`
	RightCharging   bool    `json:"right_charging"`
	CaseCharging    bool    `json:"case_charging"`
	UpdatedAt       float64 `json:"updated_at"`
}

type PlasmoidAudio struct {
	Available    bool   `json:"available"`
	CardName     string `json:"card_name,omitempty"`
	OutputVolume int    `json:"output_volume"`
	OutputMax    int    `json:"output_max"`
	OutputMuted  bool   `json:"output_muted"`
	MicVolume    int    `json:"mic_volume"`
	MicMuted     bool   `json:"mic_muted"`
}

type PlasmoidStatus struct {
	Schema           int             `json:"schema"`
	Version          string          `json:"version"`
	Source           string          `json:"source"`
	AppRunning       bool            `json:"app_running"`
	Demo             bool            `json:"demo"`
	PID              int             `json:"pid"`
	TS               float64         `json:"ts"`
	StatusCode       string          `json:"status_code"`
	Connected        bool            `json:"connected"`
	EarbudsConnected bool            `json:"earbuds_connected"`
	IsBuds           bool            `json:"is_buds"`
	PermissionDenied bool            `json:"permission_denied"`
	DeviceName       string          `json:"device_name,omitempty"`
	USBPID           string          `json:"usb_pid,omitempty"`
	HidrawPath       string          `json:"hidraw_path,omitempty"`
	Firmware         string          `json:"firmware,omitempty"`
	ANCMode          string          `json:"anc_mode"`
	AmbientLevel     int             `json:"ambient_level"`
	VoiceFocus       bool            `json:"voice_focus"`
	Battery          PlasmoidBattery `json:"battery"`
	Audio            PlasmoidAudio   `json:"audio"`
}

type cachedDeviceMeta struct {
	deviceName       string
	usbPID           string
	hidrawPath       string
	firmware         string
	isBuds           bool
	hasAmbient       bool
	ancMode          int
	ambientLevel     int
	voiceFocus       bool
	hasOutputVol     bool
	outputVol        int
	outputMuted      bool
	hasMicVol        bool
	micVol           int
	micMuted         bool
	permissionDenied bool
}

var (
	bridgeMu sync.RWMutex
	bridge   = cachedDeviceMeta{ancMode: -1, ambientLevel: 50}
)

// AmbientModeString maps Sony INZONE ambient mode IDs to canonical names.
func AmbientModeString(mode int) string {
	switch mode {
	case 0:
		return "off"
	case 1:
		return "anc"
	case 2:
		return "ambient"
	case 3:
		return "custom"
	default:
		return "unknown"
	}
}

// ParseAmbientModeString parses canonical ANC/Ambient mode names into Sony mode bytes.
func ParseAmbientModeString(raw string) (int, string, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "1", "anc", "noise_canceling", "nc":
		return 1, "anc", true
	case "2", "ambient", "ambient_aware":
		return 2, "ambient", true
	case "3", "custom", "talk_thru", "talkthru":
		return 3, "custom", true
	case "0", "off":
		return 0, "off", true
	default:
		return -1, "unknown", false
	}
}

func RuntimeDir() string {
	if xdg := strings.TrimSpace(os.Getenv("XDG_RUNTIME_DIR")); xdg != "" {
		return xdg
	}
	return filepath.Join(os.TempDir(), fmt.Sprintf("openinzone-%d", os.Getuid()))
}

func StatusSnapshotPath() string {
	return filepath.Join(RuntimeDir(), StatusFilename)
}

func SocketPath() string {
	return filepath.Join(RuntimeDir(), SocketFilename)
}

func updateBridgeFromDeviceState(st *DeviceState) {
	if st == nil {
		return
	}
	bridgeMu.Lock()
	defer bridgeMu.Unlock()

	bridge.deviceName = st.Device.Model
	bridge.usbPID = fmt.Sprintf("%04x", st.Device.ProductID)
	bridge.hidrawPath = st.Device.Path
	bridge.isBuds = st.Device.IsBuds
	if st.FirmwareRaw != "" {
		bridge.firmware = st.FirmwareRaw
	}
	bridge.permissionDenied = false
	for _, w := range st.Warnings {
		lw := strings.ToLower(w)
		if strings.Contains(lw, "permission") || strings.Contains(lw, "denied") || strings.Contains(lw, "hidraw") {
			bridge.permissionDenied = true
			break
		}
	}
	if st.Ambient != nil {
		bridge.hasAmbient = true
		bridge.ancMode = st.Ambient.Mode
		bridge.ambientLevel = st.Ambient.AmbientPercent
		bridge.voiceFocus = st.Ambient.VoiceFocus
	}
	if st.HeadphoneVolume != nil {
		bridge.hasOutputVol = true
		bridge.outputVol = st.HeadphoneVolume.Percent
		bridge.outputMuted = st.HeadphoneVolume.Mute != 0
	}
	if st.MicVolume != nil {
		bridge.hasMicVol = true
		bridge.micVol = st.MicVolume.Percent
		bridge.micMuted = st.MicVolume.Mute != 0
	}
}

func updateBridgeAmbient(mode int, level int, voiceFocus bool) {
	bridgeMu.Lock()
	defer bridgeMu.Unlock()
	bridge.hasAmbient = true
	bridge.ancMode = mode
	bridge.ambientLevel = level
	bridge.voiceFocus = voiceFocus
}

func currentAmbientDefaults() (int, bool) {
	bridgeMu.RLock()
	defer bridgeMu.RUnlock()
	if !bridge.hasAmbient {
		return 50, false
	}
	return bridge.ambientLevel, bridge.voiceFocus
}

func hasBridgeAmbient() bool {
	bridgeMu.RLock()
	defer bridgeMu.RUnlock()
	return bridge.hasAmbient
}

func cellPercentAndCharging(c *BatteryCell) (*int, bool) {
	if c == nil || c.Percent < 0 || c.Percent > 100 {
		return nil, false
	}
	v := c.Percent
	return &v, c.Status == 1
}

// BuildPlasmoidStatus constructs a schema-1 JSON payload from a battery snapshot and cached device metadata.
func (s *Service) BuildPlasmoidStatus(snap BatterySnapshot, source string, appRunning bool) PlasmoidStatus {
	now := float64(time.Now().UnixNano()) / 1e9

	bridgeMu.RLock()
	meta := bridge
	bridgeMu.RUnlock()

	if !snap.Connected {
		statusCode := "disconnected"
		if meta.permissionDenied {
			statusCode = "permission_denied"
		}
		return PlasmoidStatus{
			Schema:           StatusSchemaVersion,
			Version:          AppVersion,
			Source:           source,
			AppRunning:       appRunning,
			PID:              os.Getpid(),
			TS:               now,
			StatusCode:       statusCode,
			PermissionDenied: meta.permissionDenied,
			ANCMode:          "unknown",
			AmbientLevel:     meta.ambientLevel,
		}
	}

	left, leftChg := cellPercentAndCharging(snap.Battery.Left)
	right, rightChg := cellPercentAndCharging(snap.Battery.Right)
	caseVal, caseChg := cellPercentAndCharging(snap.Battery.Case)
	headsetVal, headsetChg := cellPercentAndCharging(snap.Battery.Headset)

	earbudsConnected := !snap.IsBuds && headsetVal != nil || snap.IsBuds && (left != nil || right != nil)
	statusCode := "hid_open"
	if meta.permissionDenied {
		statusCode = "permission_denied"
	} else if earbudsConnected {
		statusCode = "connected"
	} else if snap.IsBuds && caseVal != nil {
		statusCode = "in_case"
	} else if snap.Connected {
		statusCode = "connected"
	}

	ancStr := "unknown"
	if meta.hasAmbient {
		ancStr = AmbientModeString(meta.ancMode)
	}

	volMax := 100
	if snap.IsBuds {
		volMax = 30
	}

	return PlasmoidStatus{
		Schema:           StatusSchemaVersion,
		Version:          AppVersion,
		Source:           source,
		AppRunning:       appRunning,
		PID:              os.Getpid(),
		TS:               now,
		StatusCode:       statusCode,
		Connected:        true,
		EarbudsConnected: earbudsConnected,
		IsBuds:           snap.IsBuds,
		PermissionDenied: meta.permissionDenied,
		DeviceName:       snap.Model,
		USBPID:           meta.usbPID,
		HidrawPath:       meta.hidrawPath,
		Firmware:         meta.firmware,
		ANCMode:          ancStr,
		AmbientLevel:     meta.ambientLevel,
		VoiceFocus:       meta.voiceFocus,
		Battery: PlasmoidBattery{
			Headset:         headsetVal,
			Left:            left,
			Right:           right,
			Case:            caseVal,
			HeadsetCharging: headsetChg,
			LeftCharging:    leftChg,
			RightCharging:   rightChg,
			CaseCharging:    caseChg,
			UpdatedAt:       now,
		},
		Audio: PlasmoidAudio{
			Available:    meta.hasOutputVol || meta.hasMicVol,
			CardName:     snap.Model,
			OutputVolume: meta.outputVol,
			OutputMax:    volMax,
			OutputMuted:  meta.outputMuted,
			MicVolume:    meta.micVol,
			MicMuted:     meta.micMuted,
		},
	}
}

// WriteStatusSnapshot atomically writes the schema-1 JSON snapshot for external desktop widgets.
func (s *Service) WriteStatusSnapshot(snap BatterySnapshot, source string, appRunning bool) error {
	payload := s.BuildPlasmoidStatus(snap, source, appRunning)
	target := StatusSnapshotPath()
	dir := filepath.Dir(target)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	tmp := filepath.Join(dir, fmt.Sprintf(".%s.%d.tmp", StatusFilename, os.Getpid()))
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, target)
}

// ClearStatusSnapshot removes the live status snapshot and IPC socket on exit.
func (s *Service) ClearStatusSnapshot() {
	_ = os.Remove(StatusSnapshotPath())
	_ = os.Remove(SocketPath())
}

// SyncStatusForTray ensures device metadata (such as ANC mode) is populated at least once,
// reads the fast battery snapshot, and updates the external plasmoid JSON file.
func (s *Service) SyncStatusForTray() BatterySnapshot {
	if devs, err := inzoneDevices(); err == nil && len(devs) > 0 {
		info := summarizeDevice(0, devs[0])
		bridgeMu.Lock()
		changedDev := bridge.usbPID != fmt.Sprintf("%04x", info.ProductID) || bridge.hidrawPath != info.Path
		bridge.deviceName = info.Model
		bridge.usbPID = fmt.Sprintf("%04x", info.ProductID)
		bridge.hidrawPath = info.Path
		bridge.isBuds = info.IsBuds
		if changedDev {
			bridge.hasAmbient = false
		}
		bridgeMu.Unlock()
	}

	if !hasBridgeAmbient() {
		_, _ = s.GetDeviceState(0)
	}
	snap := s.GetBatterySnapshot(0)
	source := "app"
	if !snap.Connected {
		source = "app"
	} else if snap.Cached {
		source = "app"
	}
	_ = s.WriteStatusSnapshot(snap, source, true)
	return snap
}

// RefreshPlasmoidStatus queries full device state if metadata is missing, then updates the status snapshot.
func (s *Service) RefreshPlasmoidStatus(appRunning bool) PlasmoidStatus {
	if devs, err := inzoneDevices(); err == nil && len(devs) > 0 {
		info := summarizeDevice(0, devs[0])
		bridgeMu.Lock()
		bridge.deviceName = info.Model
		bridge.usbPID = fmt.Sprintf("%04x", info.ProductID)
		bridge.hidrawPath = info.Path
		bridge.isBuds = info.IsBuds
		bridgeMu.Unlock()
	}

	if !hasBridgeAmbient() {
		_, _ = s.GetDeviceState(0)
	}
	snap := s.GetBatterySnapshot(0)
	source := "app"
	if !appRunning {
		if snap.Cached {
			source = "sysfs"
		} else if snap.Connected {
			source = "probe"
		} else {
			source = "none"
		}
	}
	st := s.BuildPlasmoidStatus(snap, source, appRunning)
	if appRunning {
		_ = s.WriteStatusSnapshot(snap, source, true)
	}
	return st
}

// SetAmbientByName parses a mode string ("anc", "ambient", "custom", "off", or 0-3) and applies it.
func (s *Service) SetAmbientByName(modeStr string) (string, error) {
	mode, canonical, ok := ParseAmbientModeString(modeStr)
	if !ok {
		if n, err := strconv.Atoi(strings.TrimSpace(modeStr)); err == nil && n >= 0 && n <= 3 {
			mode = n
			canonical = AmbientModeString(n)
			ok = true
		}
	}
	if !ok {
		return "", fmt.Errorf("unknown ANC mode: %s", modeStr)
	}
	level, vf := currentAmbientDefaults()
	if err := s.SetAmbient(0, mode, level, vf); err != nil {
		return "", err
	}
	return canonical, nil
}
