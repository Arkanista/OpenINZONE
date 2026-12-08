package app

import (
	"fmt"

	"github.com/Arkanista/OpenINZONE/internal/protocol"
	"github.com/Arkanista/OpenINZONE/internal/usb"
	"github.com/sstallion/go-hid"
)

func withMouse(index int, fn func(*hid.Device) error) error {
	deviceIOMu.Lock()
	defer deviceIOMu.Unlock()

	base, err := deviceByIndex(index)
	if err != nil {
		return err
	}
	if !usb.IsMouse(base.ProductID) {
		return fmt.Errorf("%s is not a mouse device", base.Model)
	}
	dev, info, cleanup, err := openDevice(index)
	if err != nil {
		return err
	}
	defer cleanup()
	if !usb.IsMouse(info.ProductID) {
		return fmt.Errorf("%s is not a mouse device", info.Model)
	}
	return fn(dev)
}

func (s *Service) SetMouseProfile(index int, profile int) error {
	value, err := boundedByte(profile, 1, 4, "mouse profile")
	if err != nil {
		return err
	}
	return withMouse(index, func(dev *hid.Device) error {
		return protocol.SetProfileNumber(dev, value)
	})
}

func (s *Service) SetMouseDPI(index int, dpi int) error {
	if dpi < 0 || dpi > 65535 {
		return fmt.Errorf("DPI must be 0-65535")
	}
	return withMouse(index, func(dev *hid.Device) error {
		return protocol.SetDPI(dev, uint16(dpi))
	})
}

func (s *Service) SetMouseLED(index int, brightness int, red int, green int, blue int) error {
	bri, err := boundedByte(brightness, 0, 255, "LED brightness")
	if err != nil {
		return err
	}
	r, err := boundedByte(red, 0, 255, "LED red")
	if err != nil {
		return err
	}
	g, err := boundedByte(green, 0, 255, "LED green")
	if err != nil {
		return err
	}
	b, err := boundedByte(blue, 0, 255, "LED blue")
	if err != nil {
		return err
	}
	return withMouse(index, func(dev *hid.Device) error {
		return protocol.SetLEDLighting(dev, bri, r, g, b)
	})
}

func (s *Service) SetMouseLOD(index int, level int) error {
	value, err := boundedByte(level, 0, 2, "mouse LOD level")
	if err != nil {
		return err
	}
	return withMouse(index, func(dev *hid.Device) error {
		return protocol.SetLOD(dev, value)
	})
}

func (s *Service) SetMouseMotionSync(index int, enabled bool) error {
	return withMouse(index, func(dev *hid.Device) error {
		return protocol.SetMotionSync(dev, enabled)
	})
}

func (s *Service) SetMouseSensorSnap(index int, enabled bool) error {
	return withMouse(index, func(dev *hid.Device) error {
		return protocol.SetSensorSnap(dev, enabled)
	})
}

func (s *Service) SetMouseReportRate(index int, hz int) error {
	return withMouse(index, func(dev *hid.Device) error {
		return protocol.SetReportRate(dev, hz)
	})
}

func (s *Service) SetMouseButton(index int, buttonIndex int, typeDef int, keyType int, keyCode1 int, keyCode2 int) error {
	button, err := boundedByte(buttonIndex, 1, 5, "mouse button")
	if err != nil {
		return err
	}
	typeValue, err := boundedByte(typeDef, 0, 255, "mouse button type definition")
	if err != nil {
		return err
	}
	keyTypeValue, err := boundedByte(keyType, 0, 255, "mouse button key type")
	if err != nil {
		return err
	}
	key1, err := boundedByte(keyCode1, 0, 255, "mouse button key code 1")
	if err != nil {
		return err
	}
	key2, err := boundedByte(keyCode2, 0, 255, "mouse button key code 2")
	if err != nil {
		return err
	}
	return withMouse(index, func(dev *hid.Device) error {
		return protocol.SetMouseButton(dev, button, typeValue, keyTypeValue, key1, key2)
	})
}

func (s *Service) SaveMouseToProfile(index int) error {
	return withMouse(index, func(dev *hid.Device) error {
		return protocol.SaveMouseToProfile(dev)
	})
}

func (s *Service) ResetMouseToDefault(index int) error {
	return withMouse(index, func(dev *hid.Device) error {
		return protocol.ResetMouseToDefault(dev)
	})
}
