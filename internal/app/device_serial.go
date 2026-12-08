package app

import (
	"fmt"

	"github.com/Arkanista/OpenINZONE/internal/protocol"
	"github.com/Arkanista/OpenINZONE/internal/usb"
)

func readLegacySerialHeadsetState(base usb.DeviceInfo) (*protocol.HeadsetModelInfo, *protocol.BatteryInfo, []byte, *DeviceState, error) {
	ports, err := protocol.FindSonySerialPorts(base.VendorID, base.ProductID)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	var lastErr error
	for _, port := range ports {
		serial, err := protocol.OpenSerialHeadset(port.Path)
		if err != nil {
			lastErr = fmt.Errorf("open %s serial port %s: %w", base.Model, port.Path, err)
			continue
		}
		model, batt, fw, err := protocol.GetSerialHeadsetInfo(serial)
		if err != nil {
			lastErr = fmt.Errorf("%s serial query on %s: %w", base.Model, port.Path, err)
		}
		if model == nil && batt == nil && len(fw) == 0 {
			_ = serial.Close()
			continue
		}
		state := &DeviceState{Warnings: []string{}}
		state.HeadphoneVolume = getSerialVolume(serial, protocol.EvtHeadphoneVolume, &state.Warnings)
		state.MicVolume = getSerialVolume(serial, protocol.EvtMicVolume, &state.Warnings)
		state.Ambient = getSerialAmbient(serial, &state.Warnings)
		state.GameChatMix = getSerialSimpleState(serial, protocol.EvtGameChatMix, &state.Warnings)
		state.Sidetone = getSerialSidetone(serial, &state.Warnings)
		state.Surround = getSerialSimpleState(serial, protocol.EvtSurroundSetting, &state.Warnings)
		state.BTStatus = getSerialSimpleState(serial, protocol.EvtBTStatus, &state.Warnings)
		state.BTSoundQuality = getSerialSimpleState(serial, protocol.EvtBTSoundQuality, &state.Warnings)
		state.BTStartupMode = getSerialSimpleState(serial, protocol.EvtBTStartupMode, &state.Warnings)
		state.AutoPowerOff = getSerialSimpleState(serial, protocol.EvtAutoPowerOff, &state.Warnings)
		state.NCStartupMode = getSerialSimpleState(serial, protocol.EvtNCStartupMode, &state.Warnings)
		state.ConnectionMode = getSerialSimpleState(serial, protocol.EvtConnectionDest, &state.Warnings)
		state.Assignable = getSerialSimpleState(serial, protocol.EvtAssignableParam, &state.Warnings)
		_ = serial.Close()
		return model, batt, fw, state, nil
	}
	if lastErr != nil {
		return nil, nil, nil, nil, lastErr
	}
	return nil, nil, nil, nil, fmt.Errorf("no serial response from %s", base.Model)
}

func legacyDeviceByIndex(index int) (usb.DeviceInfo, bool, error) {
	base, err := deviceByIndex(index)
	if err != nil {
		return usb.DeviceInfo{}, false, err
	}
	return base, usb.IsLegacySerialHeadset(base.ProductID), nil
}

func withLegacySerialSet(base usb.DeviceInfo, eventID byte, param []byte) error {
	deviceIOMu.Lock()
	defer deviceIOMu.Unlock()

	ports, err := protocol.FindSonySerialPorts(base.VendorID, base.ProductID)
	if err != nil {
		return err
	}
	var lastErr error
	for _, port := range ports {
		serial, err := protocol.OpenSerialHeadset(port.Path)
		if err != nil {
			lastErr = fmt.Errorf("open %s serial port %s: %w", base.Model, port.Path, err)
			continue
		}
		err = protocol.SendSerialHciSet(serial, eventID, param)
		_ = serial.Close()
		if err == nil {
			return nil
		}
		lastErr = fmt.Errorf("%s serial set event %d on %s: %w", base.Model, eventID, port.Path, err)
	}
	if lastErr != nil {
		return lastErr
	}
	return fmt.Errorf("no serial tty found for VID:PID %04x:%04x", base.VendorID, base.ProductID)
}

func getSerialVolume(serial *protocol.SerialHeadset, eventID byte, warnings *[]string) *VolumeState {
	pkt, err := protocol.QuerySerialHciEvent(serial, eventID)
	if err != nil {
		appendProbeWarning(warnings, fmt.Sprintf("serial event %d", eventID), err)
		return nil
	}
	if len(pkt.Param) < 3 {
		appendProbeWarning(warnings, fmt.Sprintf("serial event %d", eventID), fmt.Errorf("volume payload too short"))
		return nil
	}
	return &VolumeState{Mute: int(pkt.Param[0]), Raw: int(pkt.Param[1]), Percent: devicePercent(pkt.Param[2])}
}

func getSerialAmbient(serial *protocol.SerialHeadset, warnings *[]string) *AmbientState {
	pkt, err := protocol.QuerySerialHciEvent(serial, protocol.EvtAmbSetting)
	if err != nil {
		appendProbeWarning(warnings, "serial ambient", err)
		return nil
	}
	if len(pkt.Param) < 4 {
		appendProbeWarning(warnings, "serial ambient", fmt.Errorf("payload too short"))
		return nil
	}
	return &AmbientState{Mode: int(pkt.Param[0]), AmbientRaw: int(pkt.Param[1]), AmbientPercent: devicePercent(pkt.Param[2]), VoiceFocus: pkt.Param[3] != 0}
}

func getSerialSidetone(serial *protocol.SerialHeadset, warnings *[]string) *VolumeState {
	pkt, err := protocol.QuerySerialHciEvent(serial, protocol.EvtSidetoneVolume)
	if err != nil {
		appendProbeWarning(warnings, "serial sidetone", err)
		return nil
	}
	if len(pkt.Param) < 2 {
		appendProbeWarning(warnings, "serial sidetone", fmt.Errorf("payload too short"))
		return nil
	}
	return &VolumeState{Raw: int(pkt.Param[0]), Percent: devicePercent(pkt.Param[1])}
}

func getSerialSimpleState(serial *protocol.SerialHeadset, eventID byte, warnings *[]string) *SimpleState {
	pkt, err := protocol.QuerySerialHciEvent(serial, eventID)
	if err != nil {
		appendProbeWarning(warnings, fmt.Sprintf("serial event %d", eventID), err)
		return nil
	}
	raw := make([]int, len(pkt.Param))
	for i, b := range pkt.Param {
		raw[i] = int(b)
	}
	var value *int
	if len(raw) > 0 {
		value = intPtr(raw[0])
	}
	return &SimpleState{EventID: int(eventID), Value: value, Raw: raw}
}
