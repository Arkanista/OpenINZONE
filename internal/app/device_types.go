package app

import "strings"

type DeviceSummary struct {
	Index        int    `json:"index"`
	Path         string `json:"path"`
	Model        string `json:"model"`
	Product      string `json:"product"`
	Manufacturer string `json:"manufacturer"`
	Serial       string `json:"serial"`
	VendorID     uint16 `json:"vendorId"`
	ProductID    uint16 `json:"productId"`
	UsagePage    uint16 `json:"usagePage"`
	Usage        uint16 `json:"usage"`
	Interface    int    `json:"interface"`
	Kind         string `json:"kind"`
	IsBuds       bool   `json:"isBuds"`
}

type BatteryState struct {
	Headset *BatteryCell `json:"headset,omitempty"`
	Left    *BatteryCell `json:"left,omitempty"`
	Right   *BatteryCell `json:"right,omitempty"`
	Case    *BatteryCell `json:"case,omitempty"`
}

type BatteryCell struct {
	Percent int `json:"percent"`
	Status  int `json:"status"`
}

type VolumeState struct {
	Mute    int `json:"mute"`
	Raw     int `json:"raw"`
	Percent int `json:"percent"`
}

type AmbientState struct {
	Mode           int  `json:"mode"`
	AmbientRaw     int  `json:"ambientRaw"`
	AmbientPercent int  `json:"ambientPercent"`
	VoiceFocus     bool `json:"voiceFocus"`
}

type MouseState struct {
	CurrentProfile int                `json:"currentProfile"`
	DPI            int                `json:"dpi"`
	ReportRateHz   int                `json:"reportRateHz"`
	LODLevel       int                `json:"lodLevel"`
	SensorSnap     bool               `json:"sensorSnap"`
	MotionSync     bool               `json:"motionSync"`
	LEDBrightness  int                `json:"ledBrightness"`
	LEDRed         int                `json:"ledRed"`
	LEDGreen       int                `json:"ledGreen"`
	LEDBlue        int                `json:"ledBlue"`
	RFStatus       int                `json:"rfStatus"`
	Buttons        []MouseButtonState `json:"buttons"`
}

type MouseButtonState struct {
	ButtonIndex int `json:"buttonIndex"`
	TypeDef     int `json:"typeDef"`
	KeyType     int `json:"keyType"`
	KeyCode1    int `json:"keyCode1"`
	KeyCode2    int `json:"keyCode2"`
}

type SimpleState struct {
	EventID int   `json:"eventId"`
	Value   *int  `json:"value,omitempty"`
	Raw     []int `json:"raw"`
}

type DeviceState struct {
	Device          DeviceSummary `json:"device"`
	ModelID         *int          `json:"modelId,omitempty"`
	Color           *int          `json:"color,omitempty"`
	SerialNumber    *int          `json:"serialNumber,omitempty"`
	Status          *int          `json:"status,omitempty"`
	FirmwareRaw     string        `json:"firmwareRaw,omitempty"`
	ModelRaw        string        `json:"modelRaw,omitempty"`
	Battery         BatteryState  `json:"battery"`
	HeadphoneVolume *VolumeState  `json:"headphoneVolume,omitempty"`
	MicVolume       *VolumeState  `json:"micVolume,omitempty"`
	MicAttached     *bool         `json:"micAttached,omitempty"`
	Ambient         *AmbientState `json:"ambient,omitempty"`
	Mouse           *MouseState   `json:"mouse,omitempty"`
	GameChatMix     *SimpleState  `json:"gameChatMix,omitempty"`
	Sidetone        *VolumeState  `json:"sidetone,omitempty"`
	Surround        *SimpleState  `json:"surround,omitempty"`
	BTStatus        *SimpleState  `json:"btStatus,omitempty"`
	BTSoundQuality  *SimpleState  `json:"btSoundQuality,omitempty"`
	BTStartupMode   *SimpleState  `json:"btStartupMode,omitempty"`
	AutoPowerOff    *SimpleState  `json:"autoPowerOff,omitempty"`
	NCStartupMode   *SimpleState  `json:"ncStartupMode,omitempty"`
	ConnectionMode  *SimpleState  `json:"connectionMode,omitempty"`
	Assignable      *SimpleState  `json:"assignable,omitempty"`
	Warnings        []string      `json:"warnings"`
}

type FeatureStatus struct {
	Name        string `json:"name"`
	Status      string `json:"status"`
	Description string `json:"description"`
}

// BatterySnapshot describes battery levels for the tray icon tooltip and menu.
type BatterySnapshot struct {
	Connected bool
	Model     string
	IsBuds    bool
	Battery   BatteryState
	Cached    bool
}

func (s *Service) FeatureMatrix() []FeatureStatus {
	return []FeatureStatus{
		{"Device detection", "ready", "Sony VID/PID HID detection for supported headset and Buds IDs."},
		{"Battery", "ready", "Headset battery and Buds left/right/case battery when the device exposes the known HCI events."},
		{"Headphone volume", "ready", "Mapped to HCI event 33 for headsets and Buds."},
		{"Microphone volume", "ready", "Mapped to HCI event 36 for headsets and Buds."},
		{"Sidetone", "partial", "Mapped for standard headset HCI event 35; Buds payload is not confirmed."},
		{"Game / Chat mix", "partial", "Mapped for standard headset HCI event 34; Buds payload is not confirmed."},
		{"Noise canceling / Ambient", "ready", "Mapped to HCI event 65 with mode, ambient level and voice focus."},
		{"Bluetooth controls", "partial", "Sound quality, startup mode, connection mode and auto power off are mapped to documented HCI events."},
		{"Touch / button assignment", "partial", "Assignable settings event is exposed as slot/action writes; exact model layouts may need capture tuning."},
		{"Profiles / 10-band EQ", "ready", "Local profile CRUD/import/export stores EQ and control presets; device EQ writes remain profile-level until command IDs are verified."},
		{"HRTF / 360 Spatial", "partial", "Surround toggle is mapped; personalization/APO calibration stays out of scope on Linux."},
	}
}

func (d DeviceSummary) DisplayName() string {
	parts := []string{d.Model}
	if d.Product != "" && d.Product != d.Model {
		parts = append(parts, d.Product)
	}
	return strings.Join(parts, " / ")
}
