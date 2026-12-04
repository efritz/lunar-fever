package rendering

import (
	"image"
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"
)

// twoSamplersShader draws the sum of the sprite's texture and the texture on unit 1.
const twoSamplersShader = `#version 410

uniform sampler2D u_texture;
uniform sampler2D u_second;

in vec2 vTexCoord;
in vec4 vColor;

out vec4 fragColor;

void main() {
    fragColor = vec4(texture(u_texture, vTexCoord).rgb + texture(u_second, vTexCoord).rgb, 1.0);
}
`

func TestAShaderReadsATextureOnAnotherUnit(t *testing.T) {
	withGL(t, func(scene *glScene) {
		shader, err := NewShader(vertexShaderSource, twoSamplersShader)
		if !assert.NoError(t, err) {
			return
		}
		defer shader.Delete()

		// Red on the left and blue on the right, and the other way round, so that the sum is
		// purple on both sides if each is read with the coordinates of the sprite.
		first := redAndBlue()
		mirrored := image.NewRGBA(image.Rect(0, 0, 2, 1))
		mirrored.Set(0, 0, color.RGBA{B: 255, A: 255})
		mirrored.Set(1, 0, color.RGBA{R: 255, A: 255})
		second := uploadTexture(mirrored)

		BindTexture(1, second)
		shader.SetInt("u_second", 1)

		scene.batch.Begin()
		scene.batch.SetShader(shader)
		scene.batch.Draw(first, 0, 0, glWidth, glHeight)
		scene.batch.End()

		assert.Equal(t, [4]uint8{255, 0, 255, 255}, scene.pixel(8, 8))
		assert.Equal(t, [4]uint8{255, 0, 255, 255}, scene.pixel(glWidth-8, 8))
	})
}

func TestAFloatTextureHoldsTheValuesItWasGiven(t *testing.T) {
	withGL(t, func(scene *glScene) {
		shader, err := NewShader(vertexShaderSource, `#version 410
uniform sampler2D u_texture;
in vec2 vTexCoord;
in vec4 vColor;
out vec4 fragColor;
void main() { fragColor = vec4(texture(u_texture, vTexCoord).rg * 0.25, 0.0, 1.0); }
`)
		if !assert.NoError(t, err) {
			return
		}
		defer shader.Delete()

		field := NewFloatTexture(2, 1)
		defer field.Delete()
		field.Texture().SetFilter(FilterNearest)

		// Values past one are kept, and so are values below zero. The shader quarters them.
		assert.NoError(t, field.Update([]float32{2, 0.5, 4, -1}))
		assert.Error(t, field.Update([]float32{1, 2, 3}), "a wrong count is refused and not read")

		scene.batch.Begin()
		scene.batch.SetShader(shader)
		scene.batch.Draw(field.Texture(), 0, 0, glWidth, glHeight)
		scene.batch.End()

		left, right := scene.pixel(8, 8), scene.pixel(glWidth-8, 8)
		assert.InDelta(t, 128, left[0], 2, "2 quartered is a half")
		assert.InDelta(t, 32, left[1], 2, "and 0.5 an eighth")
		assert.InDelta(t, 255, right[0], 2, "4 quartered is one")
		assert.InDelta(t, 0, right[1], 2, "and -1 is nothing once it is drawn")
	})
}

func TestAFloatTextureIsAllZeroUntilItIsGivenValues(t *testing.T) {
	withGL(t, func(scene *glScene) {
		field := NewFloatTexture(4, 4)
		defer field.Delete()

		assert.Equal(t, 4, field.Width())
		assert.Equal(t, 4, field.Height())

		scene.batch.Begin()
		scene.batch.Draw(field.Texture(), 0, 0, glWidth, glHeight)
		scene.batch.End()

		assert.Equal(t, [4]uint8{0, 0, 0, 255}, scene.pixel(8, 8), "no red and green, and the alpha channel that a two value texture reads as one")
	})
}
