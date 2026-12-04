package screenshot

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"

	"github.com/efritz/lunar-fever/internal/engine/window"
)

// Capture saves what the window shows, as it has been drawn so far this frame, to a PNG at the
// path, which is given the directories it is in.
func Capture(ctx *window.Context, path string) error {
	img := ctx.Screenshot()
	opaque(img)

	if dir := filepath.Dir(path); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}

	file, err := os.Create(path)
	if err != nil {
		return err
	}

	if err := png.Encode(file, img); err != nil {
		file.Close()
		return fmt.Errorf("%s: %w", path, err)
	}

	return file.Close()
}

// opaque makes every pixel of an image of what a window shows fully opaque. The window has an
// alpha channel that what it is drawn with leaves part way, and a viewer that honors it shows
// the picture through that: the colors are what a player sees, and the alpha is not.
func opaque(img *image.RGBA) {
	for i := 3; i < len(img.Pix); i += 4 {
		img.Pix[i] = 0xff
	}
}
