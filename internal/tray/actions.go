package tray

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"velocetorrent/internal/engine"
)

// ShouldEnable determines whether the OS system tray / menu bar indicator should be initialized.
// On headless Linux environments without a desktop or D-Bus session, it cleanly returns false.
func ShouldEnable(noTrayFlag bool) bool {
	if noTrayFlag {
		return false
	}
	if runtime.GOOS == "linux" {
		hasDisplay := os.Getenv("DISPLAY") != "" || os.Getenv("WAYLAND_DISPLAY") != ""
		hasDBus := os.Getenv("DBUS_SESSION_BUS_ADDRESS") != ""
		if !hasDisplay && !hasDBus {
			return false
		}
	}
	return true
}

// OpenWebUI opens the local VeloceTorrent Web UI in the default system browser.
func OpenWebUI(tcpAddr string) error {
	url := strings.TrimSpace(tcpAddr)
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		url = "http://" + url
	}

	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	return cmd.Start()
}

// LaunchTUI locates the sibling `vt` binary and opens an interactive terminal running `vt ui`.
func LaunchTUI(tcpAddr string) error {
	vtBin := findVTBinary()
	if vtBin == "" {
		return fmt.Errorf("vt executable not found next to vtd or in PATH")
	}

	installDir := filepath.Dir(vtBin)
	switch runtime.GOOS {
	case "windows":
		if wtBin, err := exec.LookPath("wt.exe"); err == nil {
			cmd := exec.Command(wtBin, "-d", installDir, vtBin, "ui", "--addr", tcpAddr)
			return cmd.Start()
		}
		cmd := exec.Command("cmd.exe", "/c", "start", "VeloceTorrent", vtBin, "ui", "--addr", tcpAddr)
		cmd.Dir = installDir
		return cmd.Start()

	case "darwin":
		script := fmt.Sprintf(`tell application "Terminal" to do script "%s ui --addr %s"`, vtBin, tcpAddr)
		return exec.Command("osascript", "-e", script).Start()

	default:
		terminals := []struct {
			bin  string
			args []string
		}{
			{"x-terminal-emulator", []string{"-e", vtBin, "ui", "--addr", tcpAddr}},
			{"kitty", []string{vtBin, "ui", "--addr", tcpAddr}},
			{"alacritty", []string{"-e", vtBin, "ui", "--addr", tcpAddr}},
			{"wezterm", []string{"start", "--", vtBin, "ui", "--addr", tcpAddr}},
			{"gnome-terminal", []string{"--", vtBin, "ui", "--addr", tcpAddr}},
			{"konsole", []string{"-e", vtBin, "ui", "--addr", tcpAddr}},
			{"xfce4-terminal", []string{"-e", fmt.Sprintf("%s ui --addr %s", vtBin, tcpAddr)}},
			{"xterm", []string{"-e", vtBin, "ui", "--addr", tcpAddr}},
		}
		for _, term := range terminals {
			if path, err := exec.LookPath(term.bin); err == nil {
				return exec.Command(path, term.args...).Start()
			}
		}
		return fmt.Errorf("no supported Linux terminal emulator found in PATH")
	}
}

func findVTBinary() string {
	ext := ""
	if runtime.GOOS == "windows" {
		ext = ".exe"
	}
	if exe, err := os.Executable(); err == nil {
		sibling := filepath.Join(filepath.Dir(exe), "vt"+ext)
		if st, err := os.Stat(sibling); err == nil && !st.IsDir() {
			return sibling
		}
	}
	if p, err := exec.LookPath("vt" + ext); err == nil {
		return p
	}
	return ""
}

// FormatRate formats bytes/second into a compact, fixed-precision string for tray tooltips and menu lines.
func FormatRate(bps int64) string {
	if bps <= 0 {
		return "0 B/s"
	}
	const (
		kib = 1024
		mib = 1024 * kib
		gib = 1024 * mib
	)
	switch {
	case bps >= gib:
		return fmt.Sprintf("%.2f GB/s", float64(bps)/float64(gib))
	case bps >= mib:
		return fmt.Sprintf("%.1f MB/s", float64(bps)/float64(mib))
	case bps >= kib:
		return fmt.Sprintf("%.0f KB/s", float64(bps)/float64(kib))
	default:
		return fmt.Sprintf("%d B/s", bps)
	}
}

// FormatTooltip builds a concise Win32-safe (<= 127 chars) hover tooltip showing live engine telemetry.
func FormatTooltip(snap engine.EngineTelemetrySnapshot) string {
	active := countActiveTorrents(snap.Torrents)
	tip := fmt.Sprintf("VeloceTorrent | %d/%d ACTIVE | DOWN %s | UP %s",
		active, len(snap.Torrents), FormatRate(snap.GlobalDownBytesPs), FormatRate(snap.GlobalUpBytesPs))
	if len(tip) > 120 {
		return tip[:120]
	}
	return tip
}

// FormatTelemetryMenuLine builds the live throughput readout inside the tray context menu.
func FormatTelemetryMenuLine(snap engine.EngineTelemetrySnapshot) string {
	active := countActiveTorrents(snap.Torrents)
	return fmt.Sprintf("DOWN %s  |  UP %s  |  %d/%d ACTIVE",
		FormatRate(snap.GlobalDownBytesPs), FormatRate(snap.GlobalUpBytesPs), active, len(snap.Torrents))
}

func countActiveTorrents(torrents []engine.TorrentTelemetrySnapshot) int {
	active := 0
	for _, t := range torrents {
		switch t.Status {
		case engine.StatusDownloading, engine.StatusSeeding, engine.StatusMetadata, engine.StatusPrealloc, engine.StatusVerifying:
			active++
		}
	}
	return active
}
