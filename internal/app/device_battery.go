package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/Arkanista/OpenINZONE/internal/protocol"
	airoha "github.com/Arkanista/OpenINZONE/internal/protocol/airoha"
	"github.com/Arkanista/OpenINZONE/internal/usb"
)

// GetBatterySnapshot reads the current battery state for the first supported device.
// It queries the device directly over HID/serial and falls back to kernel power_supply sysfs nodes if needed.
func (s *Service) GetBatterySnapshot(index int) BatterySnapshot {
	deviceIOMu.Lock()
	defer deviceIOMu.Unlock()

	devs, err := inzoneDevices()
	if err != nil || len(devs) == 0 {
		return BatterySnapshot{}
	}
	if index < 0 || index >= len(devs) {
		index = 0
	}
	base := devs[index]
	info := summarizeDevice(index, base)
	snap := BatterySnapshot{
		Connected: true,
		Model:     info.Model,
		IsBuds:    info.IsBuds,
	}

	if usb.IsLegacySerialHeadset(base.ProductID) {
		if _, batt, _, _, err := readLegacySerialHeadsetState(base); err == nil && batt != nil {
			snap.Battery.Headset = batteryCell(batt.Percent, batt.Status)
			return snap
		}
	}

	if dev, _, cleanup, err := openDevice(index); err == nil {
		defer cleanup()
		if info.IsBuds {
			buds := airoha.OpenBuds(dev)
			if bi, err := buds.GetBatteryQuick(); err == nil && bi != nil {
				snap.Battery.Left = batteryCell(bi.LeftPercent, bi.LeftStatus)
				snap.Battery.Right = batteryCell(bi.RightPercent, bi.RightStatus)
				snap.Battery.Case = batteryCell(bi.CasePercent, bi.CaseStatus)
			}
			// HID interface opened cleanly; if buds did not reply they are asleep / in the case.
			return snap
		}
		if isKBM(info.ProductID) {
			if usb.IsMouse(info.ProductID) {
				if batt, err := protocol.GetMouseBatteryInfo(dev); err == nil && batt != nil {
					status := 0
					if batt.IsCharging {
						status = 1
					}
					snap.Battery.Headset = batteryCell(byte(batt.Percent), byte(status))
				}
			}
			return snap
		}
		if _, batt, _, err := readHeadsetInfo(index, dev); err == nil && batt != nil {
			snap.Battery.Headset = batteryCell(batt.Percent, batt.Status)
		}
		return snap
	}

	if sysBatt, ok := readSysfsBatteryState(base.VendorID, base.ProductID, info.IsBuds); ok {
		snap.Battery = sysBatt
		snap.Cached = true
	}
	return snap
}

func readSysfsBatteryState(vid, pid uint16, isBuds bool) (BatteryState, bool) {
	var state BatteryState
	found := false
	suffix := fmt.Sprintf("%04x_%04x", vid, pid)

	readSlot := func(slot string) *BatteryCell {
		matches, err := filepath.Glob(fmt.Sprintf("/sys/class/power_supply/inzone_battery_%s_*_%s", slot, suffix))
		if err != nil || len(matches) == 0 {
			return nil
		}
		dir := matches[0]
		capRaw, err := os.ReadFile(filepath.Join(dir, "capacity"))
		if err != nil {
			return nil
		}
		capVal, err := strconv.Atoi(strings.TrimSpace(string(capRaw)))
		if err != nil || capVal < 0 || capVal > 100 {
			return nil
		}
		statusVal := 0
		if statusRaw, err := os.ReadFile(filepath.Join(dir, "status")); err == nil {
			if strings.EqualFold(strings.TrimSpace(string(statusRaw)), "Charging") {
				statusVal = 1
			}
		}
		found = true
		return &BatteryCell{Percent: capVal, Status: statusVal}
	}

	if isBuds {
		state.Left = readSlot("left")
		state.Right = readSlot("right")
		state.Case = readSlot("case")
	} else {
		state.Headset = readSlot("headset")
	}
	return state, found
}

func batteryCell(percent byte, status byte) *BatteryCell {
	if percent > 100 {
		return nil
	}
	return &BatteryCell{Percent: int(percent), Status: int(status)}
}

func devicePercent(value byte) int {
	if value <= 100 {
		return int(value)
	}
	return int((uint16(value)*100 + 127) / 255)
}

func percentByte(v int) (byte, error) {
	if v < 0 || v > 100 {
		return 0, fmt.Errorf("percent must be 0-100")
	}
	return byte(v), nil
}

func percentRawByte(v int) byte {
	if v <= 0 {
		return 0
	}
	if v >= 100 {
		return 255
	}
	return byte((v*255 + 50) / 100)
}

func boundedByte(v int, min int, max int, name string) (byte, error) {
	if v < min || v > max {
		return 0, fmt.Errorf("%s must be %d-%d", name, min, max)
	}
	return byte(v), nil
}

func intPtr(v int) *int { return &v }
