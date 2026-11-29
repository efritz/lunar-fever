package assets

import (
	"embed"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"io"
)

//go:embed **/*
var assets embed.FS

// Source is the art embedded in the game binary, in the form the engine loads it from
// (rendering.Assets).
type Source struct{}

// LoadTexture decodes textures/<name>.png.
func (Source) LoadTexture(name string) (*image.RGBA, error) {
	return decodeAsset("textures", name, "png", func(r io.Reader) (*image.RGBA, error) {
		img, err := png.Decode(r)
		if err != nil {
			return nil, err
		}

		rgba := image.NewRGBA(img.Bounds())
		draw.Draw(rgba, rgba.Bounds(), img, image.Pt(0, 0), draw.Src)
		return rgba, nil
	})
}

// LoadFont returns the bytes of fonts/<name>.ttf.
func (Source) LoadFont(name string) ([]byte, error) {
	return decodeAsset("fonts", name, "ttf", func(r io.Reader) ([]byte, error) {
		return io.ReadAll(r)
	})
}

func decodeAsset[E any](assetType, name, assetExt string, reader func(r io.Reader) (E, error)) (val E, _ error) {
	file, err := assets.Open(fmt.Sprintf("%s/%s.%s", assetType, name, assetExt))
	if err != nil {
		return val, err
	}
	defer file.Close()

	return reader(file)
}
