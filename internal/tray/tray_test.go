package tray

import (
	"bytes"
	"image/png"
	"strings"
	"testing"

	"velocetorrent/internal/engine"
)

func TestTrayIconDownscalePNG(t *testing.T) {
	raw := TrayIconPNG()
	if len(raw) == 0 {
		t.Fatalf("expected non-empty embedded tray icon PNG")
	}
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("failed to decode tray icon PNG: %v", err)
	}
	if img.Bounds().Dx() != 64 || img.Bounds().Dy() != 64 {
		t.Fatalf("expected 64x64 tray icon, got %dx%d", img.Bounds().Dx(), img.Bounds().Dy())
	}
}

func TestTooltipAndMenuFormatting(t *testing.T) {
	snap := engine.EngineTelemetrySnapshot{
		GlobalDownBytesPs: 14 * 1024 * 1024,
		GlobalUpBytesPs:   512 * 1024,
		Torrents: []engine.TorrentTelemetrySnapshot{
			{ID: "a", Status: engine.StatusDownloading},
			{ID: "b", Status: engine.StatusPaused},
			{ID: "c", Status: engine.StatusSeeding},
		},
	}

	tip := FormatTooltip(snap)
	if len(tip) > 127 {
		t.Fatalf("Win32 NOTIFYICONDATA tooltip exceeds 127 chars: %d", len(tip))
	}
	if !strings.Contains(tip, "2/3 ACTIVE") || !strings.Contains(tip, "14.0 MB/s") {
		t.Fatalf("unexpected tooltip output: %q", tip)
	}

	line := FormatTelemetryMenuLine(snap)
	if !strings.Contains(line, "DOWN 14.0 MB/s") || !strings.Contains(line, "UP 512 KB/s") {
		t.Fatalf("unexpected telemetry menu line: %q", line)
	}

	if ShouldEnable(true) {
		t.Fatalf("expected ShouldEnable(true) to return false when --no-tray is set")
	}
}
