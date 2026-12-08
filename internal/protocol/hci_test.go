package protocol

import (
	"testing"
)

func TestBuildHciGetAndChecksum(t *testing.T) {
	pkt := BuildHciGet(EvtBatteryInfo, nil)
	if len(pkt) != 12 {
		t.Fatalf("expected 12-byte packet without param, got %d", len(pkt))
	}
	if pkt[0] != HciCmdPacketType || pkt[1] != 0x00 || pkt[2] != 0xFC {
		t.Fatalf("unexpected HCI header: %x", pkt[:3])
	}
	if pkt[3] != 8 {
		t.Fatalf("expected ParamLen=8, got %d", pkt[3])
	}
	if pkt[4] != 0x96 || pkt[5] != 0xC3 {
		t.Fatalf("expected SonyKeyID 0xC396 LE, got %02x %02x", pkt[4], pkt[5])
	}
	if pkt[6] != byte((AddrRX<<4)|AddrPC) || pkt[7] != EvtBatteryInfo || pkt[8] != FlagGET {
		t.Fatalf("unexpected routing/event fields: addr=%02x evt=%d type=%02x", pkt[6], pkt[7], pkt[8])
	}

	var sum int
	for _, b := range pkt[4 : len(pkt)-1] {
		sum += int(b)
	}
	if pkt[len(pkt)-1] != byte(sum&0xFF) {
		t.Fatalf("checksum mismatch: got 0x%02x, want 0x%02x", pkt[len(pkt)-1], byte(sum&0xFF))
	}

	withParam := BuildHciGetWithAddress(EvtAmbSetting, byte((AddrTX<<4)|AddrPC), 0x1234, []byte{0x01, 0x20})
	if len(withParam) != 14 || withParam[3] != 10 {
		t.Fatalf("unexpected parameterized packet len=%d paramLen=%d", len(withParam), withParam[3])
	}
	if withParam[9] != 0x34 || withParam[10] != 0x12 {
		t.Fatalf("expected little-endian TxID 0x1234, got %02x %02x", withParam[9], withParam[10])
	}
}

func TestParseHciEventAndPayloads(t *testing.T) {
	// Event: ParamLen = 8 + 6 = 14 (0x0E)
	raw := []byte{
		HciEvtPacketType, 0xFF, 0x0E, 0x00,
		0x96, 0xC3, // SonyKeyID
		0x14,       // Address
		EvtModelInfo,
		FlagRET,
		0x05, 0x00, // TxID = 5
		0x04, 0x01, 0x34, 0x12, 0x02, 0x01, // 6-byte ModelInfo
		0xAA, // Checksum
	}
	ev, err := ParseHciEvent(raw)
	if err != nil {
		t.Fatalf("ParseHciEvent: %v", err)
	}
	if ev.SonyKeyID != SonyKeyID || ev.EventID != EvtModelInfo || ev.EventType != FlagRET || ev.TxID != 5 {
		t.Fatalf("unexpected parsed event: %+v", ev)
	}
	model, err := ParseModelInfo(ev.Param)
	if err != nil {
		t.Fatalf("ParseModelInfo: %v", err)
	}
	if model.ModelID != 0x04 || model.Destination != 0x01 || model.Serial != 0x1234 || model.Color != 0x02 || model.Status != 0x01 {
		t.Fatalf("unexpected model info: %+v", model)
	}

	if _, err := ParseHciEvent([]byte{HciEvtPacketType, 0xFF, 0x08}); err == nil {
		t.Fatal("expected error for short event")
	}
	if _, err := ParseHciEvent([]byte{0x02, 0xFF, 8, 0, 0, 0, 0, 0, 0, 0, 0, 0}); err == nil {
		t.Fatal("expected error for invalid packet type")
	}
}

func TestParseBatteryInfo(t *testing.T) {
	normal, err := ParseBatteryInfo([]byte{0x01, 74})
	if err != nil {
		t.Fatalf("ParseBatteryInfo normal: %v", err)
	}
	if normal.Status != 1 || normal.Percent != 74 {
		t.Fatalf("unexpected battery info: %+v", normal)
	}

	scaled, err := ParseBatteryInfo([]byte{0x00, 150})
	if err != nil {
		t.Fatalf("ParseBatteryInfo scaled: %v", err)
	}
	if scaled.Percent != 75 {
		t.Fatalf("expected 0..200 scale 150 -> 75%%, got %d%%", scaled.Percent)
	}

	capped, err := ParseBatteryInfo([]byte{0x00, 255})
	if err != nil {
		t.Fatalf("ParseBatteryInfo capped: %v", err)
	}
	if capped.Percent != 100 {
		t.Fatalf("expected capped 100%%, got %d%%", capped.Percent)
	}

	if _, err := ParseBatteryInfo([]byte{0x00}); err == nil {
		t.Fatal("expected error for short battery payload")
	}
}
