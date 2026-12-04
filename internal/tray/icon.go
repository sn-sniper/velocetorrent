package tray

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"sync"

	"velocetorrent/assets"
)

var (
	trayIconOnce  sync.Once
	trayIconBytes []byte
)

// TrayIconPNG returns a crisp 64x64 RGBA PNG derived from the embedded VeloceTorrent emblem
// suitable for Windows Shell_NotifyIconW, Linux D-Bus StatusNotifierItem, and macOS NSStatusBar.
func TrayIconPNG() []byte {
	trayIconOnce.Do(func() {
		resized, err := downscalePNG(assets.IconPNG, 64)
		if err != nil || len(resized) == 0 {
			trayIconBytes = assets.IconPNG
			return
		}
		trayIconBytes = resized
	})
	return trayIconBytes
}

// downscalePNG performs area box-average downscaling of a square PNG into targetSize x targetSize.
func downscalePNG(srcBytes []byte, targetSize int) ([]byte, error) {
	src, err := png.Decode(bytes.NewReader(srcBytes))
	if err != nil {
		return nil, err
	}
	b := src.Bounds()
	srcW := b.Dx()
	srcH := b.Dy()
	if srcW <= targetSize && srcH <= targetSize {
		return srcBytes, nil
	}

	dst := image.NewNRGBA(image.Rect(0, 0, targetSize, targetSize))
	for y := 0; y < targetSize; y++ {
		sy0 := b.Min.Y + (y*srcH)/targetSize
		sy1 := b.Min.Y + ((y+1)*srcH)/targetSize
		if sy1 <= sy0 {
			sy1 = sy0 + 1
		}
		for x := 0; x < targetSize; x++ {
			sx0 := b.Min.X + (x*srcW)/targetSize
			sx1 := b.Min.X + ((x+1)*srcW)/targetSize
			if sx1 <= sx0 {
				sx1 = sx0 + 1
			}

			var rSum, gSum, bSum, aSum uint64
			var count uint64
			for sy := sy0; sy < sy1 && sy < b.Max.Y; sy++ {
				for sx := sx0; sx < sx1 && sx < b.Max.X; sx++ {
					cr, cg, cb, ca := src.At(sx, sy).RGBA()
					rSum += uint64(cr >> 8)
					gSum += uint64(cg >> 8)
					bSum += uint64(cb >> 8)
					aSum += uint64(ca >> 8)
					count++
				}
			}
			if count == 0 {
				continue
			}
			dst.SetNRGBA(x, y, color.NRGBA{
				R: uint8(rSum / count),
				G: uint8(gSum / count),
				B: uint8(bSum / count),
				A: uint8(aSum / count),
			})
		}
	}

	var out bytes.Buffer
	if err := png.Encode(&out, dst); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
