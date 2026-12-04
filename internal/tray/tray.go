package tray

import (
	"fmt"
	"sync"
	"time"

	"github.com/gogpu/systray"
	"velocetorrent/internal/engine"
)

// Run attaches the VeloceTorrent daemon to the OS system tray / menu bar
// (Windows Shell_NotifyIconW, Linux D-Bus StatusNotifierItem, macOS NSStatusBar)
// and pumps the platform event loop until stopCh is closed or Quit Daemon is selected.
//
// Must be called from the main OS thread (after runtime.LockOSThread()).
func Run(eng *engine.Engine, tcpAddr string, stopCh <-chan struct{}, onQuit func()) error {
	st := systray.New()
	st.SetAppName("VeloceTorrent")
	icon := TrayIconPNG()
	st.SetIcon(icon)
	st.SetDarkModeIcon(icon)
	st.SetTooltip("VeloceTorrent Daemon | " + tcpAddr)

	menu := systray.NewMenu()

	headerItem := menu.Add(fmt.Sprintf("VELOCETORRENT DAEMON  //  %s", tcpAddr), nil)
	headerItem.SetDisabled(true)

	telemetryItem := menu.Add("DOWN 0 B/s  |  UP 0 B/s  |  0/0 ACTIVE", nil)
	telemetryItem.SetDisabled(true)

	menu.AddSeparator()

	menu.Add(fmt.Sprintf("Open Web UI (http://%s)", tcpAddr), func() {
		_ = OpenWebUI(tcpAddr)
	})
	menu.Add("Open Terminal UI (vt ui)", func() {
		_ = LaunchTUI(tcpAddr)
	})

	menu.AddSeparator()

	var throttleItem *systray.MenuItem
	throttleItem = menu.AddCheckbox("Background Throttle Mode", eng.Throttler().Snapshot().Profile == engine.ProfileBackground, func() {
		next := eng.Throttler().ToggleBackground()
		throttleItem.SetChecked(next.Profile == engine.ProfileBackground)
	})

	menu.Add("Pause All Transfers", func() {
		snap := eng.Snapshot(false)
		for _, t := range snap.Torrents {
			if t.Status != engine.StatusPaused && t.Status != engine.StatusStopped {
				_ = eng.PauseTorrent(t.ID)
			}
		}
	})

	menu.Add("Resume All Transfers", func() {
		snap := eng.Snapshot(false)
		for _, t := range snap.Torrents {
			if t.Status == engine.StatusPaused || t.Status == engine.StatusStopped {
				_ = eng.ResumeTorrent(t.ID)
			}
		}
	})

	menu.AddSeparator()

	var removeOnce sync.Once
	removeTray := func() {
		removeOnce.Do(func() {
			st.Remove()
		})
	}

	menu.Add("Quit Daemon (vtd)", func() {
		if onQuit != nil {
			onQuit()
		}
		removeTray()
	})

	st.SetMenu(menu)
	st.OnDoubleClick(func() {
		_ = OpenWebUI(tcpAddr)
	})
	st.Show()

	doneTicker := make(chan struct{})
	defer close(doneTicker)

	// Synchronize live throughput & active torrent counts into the tray tooltip and status line.
	go func() {
		ticker := time.NewTicker(1500 * time.Millisecond)
		defer ticker.Stop()

		lastTip := ""
		lastLine := ""
		for {
			select {
			case <-doneTicker:
				return
			case <-stopCh:
				removeTray()
				return
			case <-ticker.C:
				snap := eng.Snapshot(false)
				tip := FormatTooltip(snap)
				if tip != lastTip {
					st.SetTooltip(tip)
					lastTip = tip
				}
				line := FormatTelemetryMenuLine(snap)
				if line != lastLine {
					telemetryItem.SetLabel(line)
					lastLine = line
				}
				isBg := snap.Throttle.Profile == engine.ProfileBackground
				if throttleItem.IsChecked() != isBg {
					throttleItem.SetChecked(isBg)
				}
			}
		}
	}()

	err := st.Run()
	removeTray()
	return err
}
