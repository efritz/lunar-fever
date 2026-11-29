package rendering

import (
	"fmt"
	"image"

	"github.com/go-gl/gl/all-core/gl"
)

// TextureLoader loads the textures of a game by name, each of them once.
type TextureLoader struct {
	assets Assets
	cache  map[string]Texture
}

func NewTextureLoader(assets Assets) *TextureLoader {
	return &TextureLoader{
		assets: assets,
		cache:  map[string]Texture{},
	}
}

func (l *TextureLoader) Load(name string) Texture {
	if texture, ok := l.cache[name]; ok {
		return texture
	}

	rgba, err := l.assets.LoadTexture(name)
	if err != nil {
		panic(err)
	}

	texture := uploadTexture(rgba)
	l.cache[name] = texture
	return texture
}

// LoadFrames loads the frames of an animation that are kept one to a file, numbered from
// one: the format is given each number in turn to make the name. Each frame is the region
// of the given size at the top left of its file.
func (l *TextureLoader) LoadFrames(format string, count int, width, height float32) []Texture {
	frames := make([]Texture, 0, count)
	for i := 1; i <= count; i++ {
		frames = append(frames, l.Load(fmt.Sprintf(format, i)).Region(0, 0, width, height))
	}

	return frames
}

// White returns a texture of solid white, for drawing shapes of a single color. Tinting it
// with a color gives a shape of that color.
func (l *TextureLoader) White() Texture {
	if texture, ok := l.cache[whiteTextureName]; ok {
		return texture
	}

	// The engine makes this one itself: a single white pixel
	pixel := image.NewRGBA(image.Rect(0, 0, 1, 1))
	pixel.Pix = []uint8{0xff, 0xff, 0xff, 0xff}

	texture := uploadTexture(pixel)
	l.cache[whiteTextureName] = texture
	return texture
}

// whiteTextureName is what the white texture is cached under. No file can have this name.
const whiteTextureName = "\x00white"

var texParameters = map[uint32]int32{
	gl.TEXTURE_MIN_FILTER: gl.NEAREST,
	gl.TEXTURE_MAG_FILTER: gl.NEAREST,
}

// uploadTexture hands an image to the graphics card.
func uploadTexture(rgba *image.RGBA) Texture {
	var (
		bounds = rgba.Bounds()
		width  = bounds.Dx()
		height = bounds.Dy()
	)

	var id uint32
	gl.GenTextures(1, &id)
	gl.BindTexture(gl.TEXTURE_2D, id)

	gl.TexImage2D(
		gl.TEXTURE_2D,    // target
		0,                // level
		gl.RGBA,          // internal format
		int32(width),     // width
		int32(height),    // height
		0,                // border
		gl.RGBA,          //format
		gl.UNSIGNED_BYTE, // xtype; uint8
		gl.Ptr(rgba.Pix), // pixels
	)

	for k, v := range texParameters {
		gl.TexParameteri(gl.TEXTURE_2D, k, v)
	}

	return NewTexture(id, float32(width), float32(height))
}
