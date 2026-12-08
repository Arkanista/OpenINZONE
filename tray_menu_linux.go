//go:build linux

package main

import (
	"os/exec"

	"github.com/godbus/dbus/v5"
)

const (
	menuIDRoot       int32 = 0
	menuIDStatus     int32 = 1
	menuIDToggle     int32 = 2
	menuIDRefresh    int32 = 3
	menuIDSeparator1 int32 = 4
	menuIDSeparator2 int32 = 5
	menuIDQuit       int32 = 6
	menuIDGitHub     int32 = 7
)

type dbusMenuLayout struct {
	V0 int32
	V1 map[string]dbus.Variant
	V2 []dbus.Variant
}

type dbusMenuGroupProp struct {
	V0 int32
	V1 map[string]dbus.Variant
}

type dbusMenuEvent struct {
	V0 int32
	V1 string
	V2 dbus.Variant
	V3 uint32
}

func (t *linuxTray) menuItemsLocked() []dbusMenuLayout {
	return []dbusMenuLayout{
		{
			V0: menuIDStatus,
			V1: map[string]dbus.Variant{
				"label":   dbus.MakeVariant(t.statusLabel),
				"enabled": dbus.MakeVariant(false),
				"visible": dbus.MakeVariant(true),
			},
			V2: []dbus.Variant{},
		},
		{
			V0: menuIDSeparator1,
			V1: map[string]dbus.Variant{
				"type":    dbus.MakeVariant("separator"),
				"visible": dbus.MakeVariant(true),
			},
			V2: []dbus.Variant{},
		},
		{
			V0: menuIDToggle,
			V1: map[string]dbus.Variant{
				"label":   dbus.MakeVariant(t.strings.toggleWindowLabel),
				"enabled": dbus.MakeVariant(true),
				"visible": dbus.MakeVariant(true),
			},
			V2: []dbus.Variant{},
		},
		{
			V0: menuIDRefresh,
			V1: map[string]dbus.Variant{
				"label":   dbus.MakeVariant(t.strings.refreshBatteryLabel),
				"enabled": dbus.MakeVariant(true),
				"visible": dbus.MakeVariant(true),
			},
			V2: []dbus.Variant{},
		},
		{
			V0: menuIDGitHub,
			V1: map[string]dbus.Variant{
				"label":   dbus.MakeVariant(t.strings.githubRepoLabel),
				"enabled": dbus.MakeVariant(true),
				"visible": dbus.MakeVariant(true),
			},
			V2: []dbus.Variant{},
		},
		{
			V0: menuIDSeparator2,
			V1: map[string]dbus.Variant{
				"type":    dbus.MakeVariant("separator"),
				"visible": dbus.MakeVariant(true),
			},
			V2: []dbus.Variant{},
		},
		{
			V0: menuIDQuit,
			V1: map[string]dbus.Variant{
				"label":   dbus.MakeVariant(t.strings.quitLabel),
				"enabled": dbus.MakeVariant(true),
				"visible": dbus.MakeVariant(true),
			},
			V2: []dbus.Variant{},
		},
	}
}

func (t *linuxTray) GetLayout(parentID int32, _ int32, _ []string) (uint32, dbusMenuLayout, *dbus.Error) {
	t.mu.RLock()
	defer t.mu.RUnlock()

	if parentID != menuIDRoot {
		for _, item := range t.menuItemsLocked() {
			if item.V0 == parentID {
				return t.menuRev, item, nil
			}
		}
		return t.menuRev, dbusMenuLayout{V0: parentID, V1: map[string]dbus.Variant{}, V2: []dbus.Variant{}}, nil
	}

	items := t.menuItemsLocked()
	children := make([]dbus.Variant, 0, len(items))
	for i := range items {
		itemCopy := items[i]
		children = append(children, dbus.MakeVariant(&itemCopy))
	}
	return t.menuRev, dbusMenuLayout{
		V0: menuIDRoot,
		V1: map[string]dbus.Variant{"children-display": dbus.MakeVariant("submenu")},
		V2: children,
	}, nil
}

func (t *linuxTray) GetGroupProperties(ids []int32, _ []string) ([]dbusMenuGroupProp, *dbus.Error) {
	t.mu.RLock()
	defer t.mu.RUnlock()

	items := t.menuItemsLocked()
	byID := make(map[int32]map[string]dbus.Variant, len(items))
	for _, it := range items {
		byID[it.V0] = it.V1
	}
	out := make([]dbusMenuGroupProp, 0, len(ids))
	for _, id := range ids {
		if props, ok := byID[id]; ok {
			out = append(out, dbusMenuGroupProp{V0: id, V1: props})
		}
	}
	return out, nil
}

func (t *linuxTray) GetProperty(id int32, name string) (dbus.Variant, *dbus.Error) {
	t.mu.RLock()
	defer t.mu.RUnlock()

	for _, it := range t.menuItemsLocked() {
		if it.V0 == id {
			if v, ok := it.V1[name]; ok {
				return v, nil
			}
		}
	}
	return dbus.Variant{}, nil
}

func (t *linuxTray) AboutToShow(id int32) (bool, *dbus.Error) {
	if id == menuIDRoot {
		t.TriggerRefresh()
	}
	return false, nil
}

func (t *linuxTray) AboutToShowGroup(_ []int32) ([]int32, []int32, *dbus.Error) {
	t.TriggerRefresh()
	return nil, nil, nil
}

func (t *linuxTray) handleMenuClick(id int32) {
	switch id {
	case menuIDToggle:
		t.toggleWindow()
	case menuIDRefresh:
		t.TriggerRefresh()
	case menuIDGitHub:
		_ = exec.Command("xdg-open", repoGitHubURL).Start()
	case menuIDQuit:
		if t.onQuit != nil {
			t.onQuit()
		}
	}
}

func (t *linuxTray) Event(id int32, eventID string, _ dbus.Variant, _ uint32) *dbus.Error {
	if eventID == "clicked" {
		t.handleMenuClick(id)
	}
	return nil
}

func (t *linuxTray) EventGroup(events []dbusMenuEvent) ([]int32, *dbus.Error) {
	for _, ev := range events {
		if ev.V1 == "clicked" {
			t.handleMenuClick(ev.V0)
		}
	}
	return nil, nil
}
