//go:build linux

package main

import (
	"bytes"
	"fmt"
	"image"
	_ "image/png"
	"log"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	inzoneapp "github.com/Arkanista/OpenINZONE/internal/app"
	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/introspect"
	"github.com/godbus/dbus/v5/prop"
)

const (
	sniItemPath      = dbus.ObjectPath("/StatusNotifierItem")
	sniMenuPath      = dbus.ObjectPath("/StatusNotifierMenu")
	sniItemIface     = "org.kde.StatusNotifierItem"
	sniMenuIface     = "com.canonical.dbusmenu"
	sniWatcherName   = "org.kde.StatusNotifierWatcher"
	sniWatcherPath   = dbus.ObjectPath("/StatusNotifierWatcher")
	trayPollInterval = 25 * time.Second
	repoGitHubURL    = "https://github.com/Arkanista/OpenINZONE"
)

type sniPX struct {
	W   int32
	H   int32
	Pix []byte
}

type sniToolTip struct {
	V0 string
	V1 []sniPX
	V2 string
	V3 string
}

type linuxTray struct {
	service  *inzoneapp.Service
	onShow   func()
	onToggle func()
	onQuit   func()
	strings  trayStrings

	conn      *dbus.Conn
	props     *prop.Properties
	menuProps *prop.Properties
	iconPix   []sniPX
	ipcLn     net.Listener

	mu          sync.RWMutex
	title       string
	tooltip     sniToolTip
	statusLabel string
	menuRev     uint32

	refreshCh chan struct{}
	stopOnce  sync.Once
	stopCh    chan struct{}
	stopped   atomic.Bool
}

// runTrayHost runs a lightweight pure-Go tray & IPC host without initializing
// GTK4 or WebKitGTK. The GUI window is spawned on demand (--window-only) so
// closing it to the tray reclaims 100% of WebKitGTK/GPU memory back to the OS.
func runTrayHost(startInTray bool, service *inzoneapp.Service, iconPNG []byte) bool {
	debug.SetGCPercent(25)
	debug.SetMemoryLimit(32 << 20)

	exePath, err := os.Executable()
	if err != nil {
		log.Printf("os.Executable failed, falling back to direct GUI: %v", err)
		return false
	}

	var (
		guiMu  sync.Mutex
		guiCmd *exec.Cmd
		tray   *linuxTray
	)

	showGUI := func() {
		guiMu.Lock()
		if guiCmd != nil {
			guiMu.Unlock()
			notifyRunningInstance(windowSocketPath(), "SHOW\n")
			return
		}
		cmd := exec.Command(exePath, "--window-only")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Start(); err != nil {
			guiMu.Unlock()
			log.Printf("failed to launch GUI window: %v", err)
			return
		}
		guiCmd = cmd
		guiMu.Unlock()

		go func() {
			_ = cmd.Wait()
			guiMu.Lock()
			if guiCmd == cmd {
				guiCmd = nil
			}
			guiMu.Unlock()
			if tray != nil {
				tray.TriggerRefresh()
			}
		}()
	}

	closeGUI := func() {
		guiMu.Lock()
		cmd := guiCmd
		guiMu.Unlock()
		if cmd != nil && cmd.Process != nil {
			_ = cmd.Process.Signal(syscall.SIGTERM)
		}
	}

	toggleGUI := func() {
		guiMu.Lock()
		running := guiCmd != nil
		guiMu.Unlock()
		if running {
			closeGUI()
			return
		}
		showGUI()
	}

	doneCh := make(chan struct{})
	var quitOnce sync.Once
	quitHost := func() {
		quitOnce.Do(func() {
			closeGUI()
			close(doneCh)
		})
	}

	tray = startTray(service, iconPNG, showGUI, toggleGUI, quitHost)
	defer func() {
		tray.Stop()
		service.ClearStatusSnapshot()
	}()

	sigCh := make(chan os.Signal, 2)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigCh)
	go func() {
		select {
		case <-sigCh:
			quitHost()
		case <-doneCh:
		}
	}()

	if !startInTray {
		showGUI()
	}

	<-doneCh
	return true
}

func startTray(service *inzoneapp.Service, iconPNG []byte, onShow func(), onToggle func(), onQuit func()) *linuxTray {
	strs := detectTrayStrings()
	t := &linuxTray{
		service:     service,
		onShow:      onShow,
		onToggle:    onToggle,
		onQuit:      onQuit,
		strings:     strs,
		title:       "OpenINZONE",
		statusLabel: strs.readingStatus,
		tooltip: sniToolTip{
			V1: []sniPX{},
			V2: "OpenINZONE",
			V3: strs.readingTooltip,
		},
		menuRev:   1,
		refreshCh: make(chan struct{}, 1),
		stopCh:    make(chan struct{}),
	}

	if px, err := pngBytesToSNI(iconPNG); err == nil {
		t.iconPix = []sniPX{px}
	} else {
		t.iconPix = []sniPX{}
	}

	if err := t.initDBus(); err != nil {
		log.Printf("tray init failed: %v", err)
		return t
	}

	t.startIPC()
	go t.pollLoop()
	return t
}

func (t *linuxTray) Stop() {
	t.stopOnce.Do(func() {
		t.stopped.Store(true)
		close(t.stopCh)
		if t.ipcLn != nil {
			_ = t.ipcLn.Close()
		}
		if t.conn != nil {
			_ = t.conn.Close()
		}
		if t.service != nil {
			t.service.ClearStatusSnapshot()
		}
	})
}

func (t *linuxTray) TriggerRefresh() {
	select {
	case t.refreshCh <- struct{}{}:
	default:
	}
}

func (t *linuxTray) initDBus() error {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return err
	}
	t.conn = conn

	if err := conn.Export(t, sniItemPath, sniItemIface); err != nil {
		return err
	}
	if err := conn.Export(t, sniMenuPath, sniMenuIface); err != nil {
		return err
	}

	t.mu.RLock()
	titleCopy := t.title
	tooltipCopy := t.tooltip
	menuRevCopy := t.menuRev
	t.mu.RUnlock()

	itemPropsSpec := map[string]map[string]*prop.Prop{
		sniItemIface: {
			"Category":      {Value: "ApplicationStatus", Writable: false, Emit: prop.EmitTrue},
			"Id":            {Value: "openinzone", Writable: false, Emit: prop.EmitTrue},
			"Title":         {Value: &titleCopy, Writable: true, Emit: prop.EmitTrue},
			"Status":        {Value: "Active", Writable: false, Emit: prop.EmitTrue},
			"IconName":      {Value: "", Writable: false, Emit: prop.EmitTrue},
			"IconThemePath": {Value: "", Writable: false, Emit: prop.EmitTrue},
			"IconPixmap":    {Value: t.iconPix, Writable: false, Emit: prop.EmitTrue},
			"ItemIsMenu":    {Value: false, Writable: false, Emit: prop.EmitTrue},
			"Menu":          {Value: sniMenuPath, Writable: false, Emit: prop.EmitTrue},
			"ToolTip":       {Value: &tooltipCopy, Writable: true, Emit: prop.EmitTrue},
		},
	}
	props, err := prop.Export(conn, sniItemPath, itemPropsSpec)
	if err != nil {
		return err
	}
	t.props = props

	menuPropsSpec := map[string]map[string]*prop.Prop{
		sniMenuIface: {
			"Version":       {Value: &menuRevCopy, Writable: true, Emit: prop.EmitTrue},
			"TextDirection": {Value: "ltr", Writable: false, Emit: prop.EmitTrue},
			"Status":        {Value: "normal", Writable: false, Emit: prop.EmitTrue},
			"IconThemePath": {Value: []string{}, Writable: false, Emit: prop.EmitTrue},
		},
	}
	menuProps, err := prop.Export(conn, sniMenuPath, menuPropsSpec)
	if err != nil {
		return err
	}
	t.menuProps = menuProps

	itemIntrospect := &introspect.Node{
		Name: string(sniItemPath),
		Interfaces: []introspect.Interface{
			introspect.IntrospectData,
			prop.IntrospectData,
			{
				Name: sniItemIface,
				Methods: []introspect.Method{
					{Name: "Activate", Args: []introspect.Arg{{Name: "x", Type: "i", Direction: "in"}, {Name: "y", Type: "i", Direction: "in"}}},
					{Name: "SecondaryActivate", Args: []introspect.Arg{{Name: "x", Type: "i", Direction: "in"}, {Name: "y", Type: "i", Direction: "in"}}},
					{Name: "ContextMenu", Args: []introspect.Arg{{Name: "x", Type: "i", Direction: "in"}, {Name: "y", Type: "i", Direction: "in"}}},
					{Name: "Scroll", Args: []introspect.Arg{{Name: "delta", Type: "i", Direction: "in"}, {Name: "orientation", Type: "s", Direction: "in"}}},
				},
				Signals: []introspect.Signal{
					{Name: "NewTitle"},
					{Name: "NewToolTip"},
					{Name: "NewIcon"},
					{Name: "NewStatus", Args: []introspect.Arg{{Name: "status", Type: "s"}}},
				},
				Properties: []introspect.Property{
					{Name: "Category", Type: "s", Access: "read"},
					{Name: "Id", Type: "s", Access: "read"},
					{Name: "Title", Type: "s", Access: "read"},
					{Name: "Status", Type: "s", Access: "read"},
					{Name: "IconName", Type: "s", Access: "read"},
					{Name: "IconThemePath", Type: "s", Access: "read"},
					{Name: "IconPixmap", Type: "a(iiay)", Access: "read"},
					{Name: "ItemIsMenu", Type: "b", Access: "read"},
					{Name: "Menu", Type: "o", Access: "read"},
					{Name: "ToolTip", Type: "(sa(iiay)ss)", Access: "read"},
				},
			},
		},
	}
	if err := conn.Export(introspect.NewIntrospectable(itemIntrospect), sniItemPath, "org.freedesktop.DBus.Introspectable"); err != nil {
		return err
	}

	menuIntrospect := &introspect.Node{
		Name: string(sniMenuPath),
		Interfaces: []introspect.Interface{
			introspect.IntrospectData,
			prop.IntrospectData,
			{
				Name: sniMenuIface,
				Methods: []introspect.Method{
					{Name: "GetLayout", Args: []introspect.Arg{
						{Name: "parentId", Type: "i", Direction: "in"},
						{Name: "recursionDepth", Type: "i", Direction: "in"},
						{Name: "propertyNames", Type: "as", Direction: "in"},
						{Name: "revision", Type: "u", Direction: "out"},
						{Name: "layout", Type: "(ia{sv}av)", Direction: "out"},
					}},
					{Name: "GetGroupProperties", Args: []introspect.Arg{
						{Name: "ids", Type: "ai", Direction: "in"},
						{Name: "propertyNames", Type: "as", Direction: "in"},
						{Name: "properties", Type: "a(ia{sv})", Direction: "out"},
					}},
					{Name: "GetProperty", Args: []introspect.Arg{
						{Name: "id", Type: "i", Direction: "in"},
						{Name: "name", Type: "s", Direction: "in"},
						{Name: "value", Type: "v", Direction: "out"},
					}},
					{Name: "Event", Args: []introspect.Arg{
						{Name: "id", Type: "i", Direction: "in"},
						{Name: "eventId", Type: "s", Direction: "in"},
						{Name: "data", Type: "v", Direction: "in"},
						{Name: "timestamp", Type: "u", Direction: "in"},
					}},
					{Name: "EventGroup", Args: []introspect.Arg{
						{Name: "events", Type: "a(isvu)", Direction: "in"},
						{Name: "idErrors", Type: "ai", Direction: "out"},
					}},
					{Name: "AboutToShow", Args: []introspect.Arg{
						{Name: "id", Type: "i", Direction: "in"},
						{Name: "needUpdate", Type: "b", Direction: "out"},
					}},
					{Name: "AboutToShowGroup", Args: []introspect.Arg{
						{Name: "ids", Type: "ai", Direction: "in"},
						{Name: "updatesNeeded", Type: "ai", Direction: "out"},
						{Name: "idErrors", Type: "ai", Direction: "out"},
					}},
				},
				Signals: []introspect.Signal{
					{Name: "LayoutUpdated", Args: []introspect.Arg{{Name: "revision", Type: "u"}, {Name: "parent", Type: "i"}}},
					{Name: "ItemsPropertiesUpdated", Args: []introspect.Arg{{Name: "updatedProps", Type: "a(ia{sv})"}, {Name: "removedProps", Type: "a(ias)"}}},
				},
				Properties: []introspect.Property{
					{Name: "Version", Type: "u", Access: "read"},
					{Name: "TextDirection", Type: "s", Access: "read"},
					{Name: "Status", Type: "s", Access: "read"},
					{Name: "IconThemePath", Type: "as", Access: "read"},
				},
			},
		},
	}
	if err := conn.Export(introspect.NewIntrospectable(menuIntrospect), sniMenuPath, "org.freedesktop.DBus.Introspectable"); err != nil {
		return err
	}

	busName := fmt.Sprintf("org.kde.StatusNotifierItem-%d-1", os.Getpid())
	_, _ = conn.RequestName(busName, dbus.NameFlagDoNotQueue)
	t.registerWatcher()
	go t.watchWatcher()
	go t.watchSleepResume()
	return nil
}

func (t *linuxTray) registerWatcher() {
	if t.conn == nil || t.stopped.Load() {
		return
	}
	obj := t.conn.Object(sniWatcherName, sniWatcherPath)
	_ = obj.Call(sniWatcherName+".RegisterStatusNotifierItem", 0, string(sniItemPath)).Err
}

func (t *linuxTray) watchWatcher() {
	if t.conn == nil {
		return
	}
	_ = t.conn.AddMatchSignal(
		dbus.WithMatchObjectPath("/org/freedesktop/DBus"),
		dbus.WithMatchInterface("org.freedesktop.DBus"),
		dbus.WithMatchSender("org.freedesktop.DBus"),
		dbus.WithMatchMember("NameOwnerChanged"),
		dbus.WithMatchArg(0, sniWatcherName),
	)
	sc := make(chan *dbus.Signal, 8)
	t.conn.Signal(sc)
	for {
		select {
		case sig := <-sc:
			if sig == nil {
				return
			}
			if sig.Name == "org.freedesktop.DBus.NameOwnerChanged" && len(sig.Body) >= 3 {
				if newOwner, ok := sig.Body[2].(string); ok && newOwner != "" {
					t.registerWatcher()
				}
			}
		case <-t.stopCh:
			return
		}
	}
}

func (t *linuxTray) pollLoop() {
	t.refreshNow()
	ticker := time.NewTicker(trayPollInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			t.refreshNow()
		case <-t.refreshCh:
			t.refreshNow()
		case <-t.stopCh:
			return
		}
	}
}

func (t *linuxTray) refreshNow() {
	if t.stopped.Load() {
		return
	}
	snap := t.service.SyncStatusForTray()
	t.service.MaybeNotifyBattery(snap)
	title, desc, menuLine := formatTrayBattery(snap, t.strings)

	t.mu.Lock()
	changed := t.title != title || t.tooltip.V2 != title || t.tooltip.V3 != desc || t.statusLabel != menuLine
	t.title = title
	t.tooltip = sniToolTip{V1: []sniPX{}, V2: title, V3: desc}
	t.statusLabel = menuLine
	if changed {
		t.menuRev++
	}
	rev := t.menuRev
	t.mu.Unlock()

	if !changed || t.conn == nil || t.props == nil {
		return
	}

	t.props.SetMust(sniItemIface, "Title", title)
	t.props.SetMust(sniItemIface, "ToolTip", sniToolTip{V1: []sniPX{}, V2: title, V3: desc})
	_ = t.conn.Emit(sniItemPath, sniItemIface+".NewTitle")
	_ = t.conn.Emit(sniItemPath, sniItemIface+".NewToolTip")

	if t.menuProps != nil {
		t.menuProps.SetMust(sniMenuIface, "Version", rev)
		_ = t.conn.Emit(sniMenuPath, sniMenuIface+".ItemsPropertiesUpdated",
			[]dbusMenuGroupProp{{
				V0: menuIDStatus,
				V1: map[string]dbus.Variant{"label": dbus.MakeVariant(menuLine)},
			}},
			[]struct {
				V0 int32
				V1 []string
			}{},
		)
		_ = t.conn.Emit(sniMenuPath, sniMenuIface+".LayoutUpdated", rev, menuIDRoot)
	}
}

func formatTrayBattery(snap inzoneapp.BatterySnapshot, strs trayStrings) (title string, desc string, menuLine string) {
	if !snap.Connected {
		return strs.noDeviceTitle, strs.noDeviceDesc, strs.noDeviceMenu
	}
	formatCell := func(label string, cell *inzoneapp.BatteryCell) string {
		if cell == nil {
			return fmt.Sprintf("%s: --", label)
		}
		if cell.Status == 1 {
			return fmt.Sprintf("%s: %d%% ⚡", label, cell.Percent)
		}
		return fmt.Sprintf("%s: %d%%", label, cell.Percent)
	}

	if snap.IsBuds {
		shortLine := fmt.Sprintf("%s %s · %s %s · %s %s",
			strs.leftShort, formatCompactCell(snap.Battery.Left),
			strs.rightShort, formatCompactCell(snap.Battery.Right),
			strs.caseShort, formatCompactCell(snap.Battery.Case),
		)
		detail := fmt.Sprintf("%s  |  %s  |  %s",
			formatCell(strs.leftLabel, snap.Battery.Left),
			formatCell(strs.rightLabel, snap.Battery.Right),
			formatCell(strs.caseLabel, snap.Battery.Case),
		)
		if snap.Battery.Left == nil && snap.Battery.Right == nil && snap.Battery.Case == nil {
			detail = strs.sleepingDesc
			shortLine = strs.sleepingShort
		} else if snap.Cached {
			detail += strs.cachedNote
		}
		return fmt.Sprintf("%s — %s", snap.Model, shortLine), detail, fmt.Sprintf("%s: %s", snap.Model, shortLine)
	}

	if snap.Battery.Headset == nil {
		return fmt.Sprintf("%s — %s", snap.Model, strs.noReadShort), strs.noHeadsetReplyDesc, fmt.Sprintf("%s: %s", snap.Model, strs.noReadShort)
	}
	shortLine := formatCompactCell(snap.Battery.Headset)
	return fmt.Sprintf("%s — %s", snap.Model, shortLine), formatCell(strs.batteryLabel, snap.Battery.Headset), fmt.Sprintf("%s: %s", snap.Model, shortLine)
}

func formatCompactCell(cell *inzoneapp.BatteryCell) string {
	if cell == nil {
		return "N/A"
	}
	if cell.Status == 1 {
		return fmt.Sprintf("%d%%⚡", cell.Percent)
	}
	return fmt.Sprintf("%d%%", cell.Percent)
}

func (t *linuxTray) toggleWindow() {
	if t.onToggle != nil {
		go t.onToggle()
	}
}

func (t *linuxTray) Activate(_, _ int32) *dbus.Error {
	t.toggleWindow()
	return nil
}

func (t *linuxTray) SecondaryActivate(_, _ int32) *dbus.Error {
	t.toggleWindow()
	return nil
}

func (t *linuxTray) ContextMenu(_, _ int32) *dbus.Error {
	return nil
}

func (t *linuxTray) Scroll(_ int32, _ string) *dbus.Error {
	return nil
}

func pngBytesToSNI(data []byte) (sniPX, error) {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return sniPX{}, err
	}
	b := img.Bounds()
	w := b.Dx()
	h := b.Dy()
	buf := make([]byte, w*h*4)
	off := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, a := img.At(x, y).RGBA()
			buf[off+0] = byte(a >> 8)
			buf[off+1] = byte(r >> 8)
			buf[off+2] = byte(g >> 8)
			buf[off+3] = byte(bl >> 8)
			off += 4
		}
	}
	return sniPX{W: int32(w), H: int32(h), Pix: buf}, nil
}
