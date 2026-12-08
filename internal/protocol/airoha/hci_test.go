package airoha

import (
	"testing"

	"github.com/Arkanista/OpenINZONE/internal/protocol"
)

func TestDecodeBudsBatteryNotification(t *testing.T) {
	// Real-style captured notification with leading outer byte 0x12 before 04 FF.
	raw := []byte{
		0x12,
		0x04, 0xFF, 0x0F, 0x00,
		0x96, 0xC3, // SonyKeyID
		0x14,       // Address
		0x04,       // BudsEventBatteryInfo
		0xA0,       // EventType
		0x01, 0x00, // TxID = 1
		0x00, 25, // Left: discharging, 25%
		0x01, 22, // Right: charging, 22%
		0x00, 95, // Case: discharging, 95%
		0x1F, // extra byte
		0xCC, // Checksum
	}

	batt, note, err := DecodeBudsBatteryNotification(raw)
	if err != nil {
		t.Fatalf("DecodeBudsBatteryNotification: %v", err)
	}
	if len(note.OuterPrefix) != 1 || note.OuterPrefix[0] != 0x12 {
		t.Fatalf("expected OuterPrefix=[0x12], got %x", note.OuterPrefix)
	}
	if note.EventID != BudsEventBatteryInfo || note.TxID != 1 {
		t.Fatalf("unexpected notification header: %+v", note)
	}
	if batt.LeftStatus != 0 || batt.LeftPercent != 25 ||
		batt.RightStatus != 1 || batt.RightPercent != 22 ||
		batt.CaseStatus != 0 || batt.CasePercent != 95 {
		t.Fatalf("unexpected decoded battery: %+v", batt)
	}

	// Wrong SonyKeyID should fail cleanly.
	badKey := append([]byte(nil), raw...)
	badKey[5] = 0x00
	if _, err := DecodeBudsNotification(badKey); err == nil {
		t.Fatal("expected error for unexpected SonyKeyID")
	}

	// Non-battery event should return DecodeBudsBatteryNotification error while returning parsed notification.
	nonBatt := append([]byte(nil), raw...)
	nonBatt[8] = BudsEventModelInfo
	if _, n2, err := DecodeBudsBatteryNotification(nonBatt); err == nil || n2 == nil || n2.EventID != BudsEventModelInfo {
		t.Fatalf("expected non-battery error with parsed note, got err=%v note=%+v", err, n2)
	}
}

func TestBuildBudsHciGetAndSet(t *testing.T) {
	getReport := BuildBudsHciGet(BudsEventBatteryInfo, 0x0007, nil)
	if len(getReport) != budsHciReportSize {
		t.Fatalf("expected 64-byte HID report, got %d", len(getReport))
	}
	if getReport[0] != budsHciReportID || getReport[1] != 12 {
		t.Fatalf("unexpected report prefix: id=%d len=%d", getReport[0], getReport[1])
	}
	payload := getReport[2 : 2+int(getReport[1])]
	if payload[0] != budsHciCmdPacket || payload[3] != 8 || payload[7] != BudsEventBatteryInfo || payload[8] != budsFlagGET {
		t.Fatalf("unexpected GET payload: %x", payload)
	}

	setReport := BuildBudsHciSet(protocol.EvtAmbSetting, 0x0002, []byte{0x01, 0x32})
	if len(setReport) != budsHciReportSize || setReport[1] != 14 {
		t.Fatalf("unexpected SET report header: len=%d inner=%d", len(setReport), setReport[1])
	}
	if setReport[2+8] != protocol.FlagSET {
		t.Fatalf("expected FlagSET (0x%02x), got 0x%02x", protocol.FlagSET, setReport[2+8])
	}
}

func TestParseBudsModelInfo(t *testing.T) {
	payload := make([]byte, 32)
	payload[0] = 0x04
	payload[1] = 0x01
	payload[2] = 0x78
	payload[3] = 0x56
	payload[4] = 0x02
	payload[5] = 0x01
	copy(payload[6:14], "DONGLE01")
	copy(payload[14:22], "LEFTSER1")
	copy(payload[22:30], "RIGHTSR2")
	payload[30] = 0x03
	payload[31] = 0x04

	m, err := ParseBudsModelInfo(payload)
	if err != nil {
		t.Fatalf("ParseBudsModelInfo: %v", err)
	}
	if m.ModelID != 4 || m.Serial != 0x5678 ||
		string(m.DongleSerial[:]) != "DONGLE01" ||
		string(m.LeftSerial[:]) != "LEFTSER1" ||
		string(m.RightSerial[:]) != "RIGHTSR2" ||
		m.LeftColorID != 3 || m.RightColorID != 4 {
		t.Fatalf("unexpected BudsModelInfo: %+v", m)
	}
	if _, err := ParseBudsModelInfo(payload[:31]); err == nil {
		t.Fatal("expected error for <32 byte Buds model payload")
	}
}
