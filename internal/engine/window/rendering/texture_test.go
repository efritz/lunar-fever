package rendering

import (
	"image"
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"
)

// redAndBlue is a texture of two pixels, side by side.
func redAndBlue() Texture {
	img := image.NewRGBA(image.Rect(0, 0, 2, 1))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	img.Set(1, 0, color.RGBA{B: 255, A: 255})

	return uploadTexture(img)
}

func TestATextureIsSampledToTheNearestPixelUntilItIsToldOtherwise(t *testing.T) {
	withGL(t, func(scene *glScene) {
		texture := redAndBlue()

		scene.batch.Begin()
		scene.batch.Draw(texture, 0, 0, glWidth, glHeight)
		scene.batch.End()

		assert.Equal(t, [4]uint8{255, 0, 0, 255}, scene.pixel(glWidth/2-1, 8))
		assert.Equal(t, [4]uint8{0, 0, 255, 255}, scene.pixel(glWidth/2+1, 8))
	})
}

func TestALinearTextureBlendsItsNeighbors(t *testing.T) {
	withGL(t, func(scene *glScene) {
		texture := redAndBlue()
		texture.SetFilter(FilterLinear)

		scene.batch.Begin()
		scene.batch.Draw(texture, 0, 0, glWidth, glHeight)
		scene.batch.End()

		middle := scene.pixel(glWidth/2, 8)
		assert.InDelta(t, 128, middle[0], 20)
		assert.InDelta(t, 128, middle[2], 20)
	})
}

func TestAClampedTextureRepeatsItsEdgePixel(t *testing.T) {
	// Drawn over twice its own width: tiled it is red, blue, red, blue, and clamped it is
	// red and then blue for the rest.
	past := func(texture Texture) Texture {
		texture.U2 = 2
		return texture
	}

	withGL(t, func(scene *glScene) {
		repeated := redAndBlue()
		scene.batch.Begin()
		scene.batch.Draw(past(repeated), 0, 0, glWidth, glHeight)
		scene.batch.End()
		assert.Equal(t, [4]uint8{255, 0, 0, 255}, scene.pixel(glWidth*5/8, 8), "tiled: the second red")

		clamped := redAndBlue()
		clamped.SetWrap(WrapClamp)
		scene.batch.Begin()
		scene.batch.Draw(past(clamped), 0, 0, glWidth, glHeight)
		scene.batch.End()
		assert.Equal(t, [4]uint8{0, 0, 255, 255}, scene.pixel(glWidth*5/8, 8), "clamped: the edge again")
	})
}
