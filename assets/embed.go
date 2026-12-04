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

// Source is the art and sounds embedded in the game binary, in the form the engine loads
// them from (rendering.Assets, and audio.Assets).
type Source struct{}

// LoadTexture decodes source/game/<name>.png, a file of the art that is packed into the
// atlas (assets/source, and dev/atlaspack). The game draws from single files until the engine
// reads the atlas.
func (Source) LoadTexture(name string) (*image.RGBA, error) {
	return decodeAsset("source/game", name, "png", func(r io.Reader) (*image.RGBA, error) {
		img, err := png.Decode(r)
		if err != nil {
			return nil, err
		}

		rgba := image.NewRGBA(img.Bounds())
		draw.Draw(rgba, rgba.Bounds(), img, image.Pt(0, 0), draw.Src)
		return rgba, nil
	})
}

// LoadSound returns the bytes of sounds/<name>.wav, which the engine decodes. The sounds are
// placeholders made by dev/soundgen, and a recording of the same name replaces one.
func (Source) LoadSound(name string) ([]byte, error) {
	return decodeAsset("sounds", name, "wav", func(r io.Reader) ([]byte, error) {
		return io.ReadAll(r)
	})
}

// LoadManifest returns the manifest of the atlas, atlases/manifest.json, which dev/atlaspack
// wrote.
func (Source) LoadManifest() ([]byte, error) {
	return decodeAsset("atlases", "manifest", "json", func(r io.Reader) ([]byte, error) {
		return io.ReadAll(r)
	})
}

// LoadAtlasImage decodes an image of the atlas, atlases/<file>.
func (Source) LoadAtlasImage(file string) (*image.RGBA, error) {
	f, err := assets.Open("atlases/" + file)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	img, err := png.Decode(f)
	if err != nil {
		return nil, err
	}

	rgba := image.NewRGBA(img.Bounds())
	draw.Draw(rgba, rgba.Bounds(), img, image.Pt(0, 0), draw.Src)
	return rgba, nil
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
