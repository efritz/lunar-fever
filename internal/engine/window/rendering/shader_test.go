package rendering

import (
	"strings"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/stretchr/testify/assert"
)

// tintFragmentShader draws the sprite's own color through a tint of the caller's.
const tintFragmentShader = `#version 410

uniform sampler2D u_texture;
uniform vec4 u_tint;
uniform float u_strength;

in vec2 vTexCoord;
in vec4 vColor;

out vec4 fragColor;

void main() {
    fragColor = mix(vColor, u_tint, u_strength) * texture(u_texture, vTexCoord);
}
`

func TestSpriteBatchShaderAndBlendAreOnlyForBetweenBeginAndEnd(t *testing.T) {
	sb := NewSpriteBatch(nil, 64, 64)

	assert.Panics(t, func() { sb.SetShader(nil) })
	assert.Panics(t, func() { sb.SetBlendMode(BlendAdditive) })
}

func TestSpriteBatchEndPutsTheDefaultsBack(t *testing.T) {
	withGL(t, func(scene *glScene) {
		other, err := NewShader(vertexShaderSource, tintFragmentShader)
		if !assert.NoError(t, err) {
			return
		}
		defer other.Delete()

		scene.batch.Begin()
		scene.batch.SetShader(other)
		scene.batch.SetBlendMode(BlendOpaque)
		assert.Same(t, other, scene.batch.shader)
		scene.batch.End()

		assert.Same(t, scene.batch.defaultShader, scene.batch.shader)
		assert.Equal(t, BlendAlpha, scene.batch.blend)
	})
}

func TestAShaderTakesTheUniformsOfTheCallerAndTheBatch(t *testing.T) {
	withGL(t, func(scene *glScene) {
		shader, err := NewShader(vertexShaderSource, tintFragmentShader)
		if !assert.NoError(t, err) {
			return
		}
		defer shader.Delete()

		assert.True(t, shader.HasUniform("u_tint"))
		assert.True(t, shader.HasUniform(uProjView))
		assert.False(t, shader.HasUniform("u_missing"))

		// Set while the shader is not the one in use
		shader.SetColor("u_tint", Color{R: 0, G: 1, B: 0, A: 1})
		shader.SetFloat("u_strength", 1)
		shader.SetFloat("u_missing", 3)
		shader.SetInt("u_missing", 3)
		shader.SetVec2("u_missing", math.Vector{X: 1, Y: 2})

		scene.batch.Begin()
		scene.batch.SetShader(shader)
		scene.batch.FillRect(0, 0, 32, 32, Color{R: 1, G: 0, B: 0, A: 1})
		scene.batch.SetShader(nil)
		scene.batch.FillRect(32, 0, 32, 32, Color{R: 1, G: 0, B: 0, A: 1})
		scene.batch.End()

		assert.Equal(t, [4]uint8{0, 255, 0, 255}, scene.pixel(8, 8), "drawn with the shader")
		assert.Equal(t, [4]uint8{255, 0, 0, 255}, scene.pixel(40, 8), "and then with the default")
	})
}

func TestAShaderChangeIsUndoneByEnd(t *testing.T) {
	withGL(t, func(scene *glScene) {
		shader, err := NewShader(vertexShaderSource, tintFragmentShader)
		if !assert.NoError(t, err) {
			return
		}
		defer shader.Delete()

		shader.SetColor("u_tint", Color{R: 0, G: 0, B: 1, A: 1})
		shader.SetFloat("u_strength", 1)

		scene.batch.Begin()
		scene.batch.SetShader(shader)
		scene.batch.End()

		scene.batch.Begin()
		scene.batch.FillRect(0, 0, 32, 32, Color{R: 1, G: 0, B: 0, A: 1})
		scene.batch.End()

		assert.Equal(t, [4]uint8{255, 0, 0, 255}, scene.pixel(8, 8))
	})
}

func TestAShaderThatDoesNotCompileSaysWhy(t *testing.T) {
	withGL(t, func(scene *glScene) {
		shader, err := NewShader(vertexShaderSource, "#version 410\nvoid main() { nonsense }\n")
		assert.Nil(t, shader)
		if assert.Error(t, err) {
			assert.Contains(t, err.Error(), "fragment shader")
			assert.Contains(t, err.Error(), "syntax error")
			assert.NotContains(t, err.Error(), "\x00")
		}

		shader, err = NewShader("#version 410\nvoid main() { nonsense }\n", fragmentShaderSource)
		assert.Nil(t, shader)
		if assert.Error(t, err) {
			assert.Contains(t, err.Error(), "vertex shader")
		}
	})
}

func TestBlendModes(t *testing.T) {
	half := Color{R: 0, G: 1, B: 0, A: 0.5}
	red := Color{R: 1, G: 0, B: 0, A: 1}

	for _, tc := range []struct {
		name     string
		mode     BlendMode
		expected [4]uint8
	}{
		// A half of green over red is half of each. The blend function is applied to alpha
		// too, which leaves 0.5*0.5 + 0.5.
		{"alpha lays a sprite over what is under it", BlendAlpha, [4]uint8{128, 128, 0, 191}},
		{"additive adds a sprite to it", BlendAdditive, [4]uint8{255, 128, 0, 255}},
		{"opaque replaces it", BlendOpaque, [4]uint8{0, 255, 0, 128}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			withGL(t, func(scene *glScene) {
				scene.batch.Begin()
				scene.batch.FillRect(0, 0, 32, 32, red)
				scene.batch.SetBlendMode(tc.mode)
				scene.batch.FillRect(0, 0, 32, 32, half)
				scene.batch.End()

				got := scene.pixel(8, 8)
				for i := range got {
					assert.InDelta(t, tc.expected[i], got[i], 2, "channel %d of %v", i, got)
				}
			})
		})
	}
}

func TestABlendModeIsUndoneByEnd(t *testing.T) {
	withGL(t, func(scene *glScene) {
		scene.batch.Begin()
		scene.batch.SetBlendMode(BlendOpaque)
		scene.batch.End()

		scene.batch.Begin()
		scene.batch.FillRect(0, 0, 32, 32, Color{R: 1, G: 0, B: 0, A: 1})
		scene.batch.FillRect(0, 0, 32, 32, Color{R: 0, G: 1, B: 0, A: 0.5})
		scene.batch.End()

		got := scene.pixel(8, 8)
		assert.InDelta(t, 128, got[0], 2, "alpha again: half of each")
	})
}

// gl.Strs puts no terminator after a source, and a compile that reads one that is not there
// fails now and then, on whatever the memory after the source holds. Many compiles of a long
// source are the way to meet it, which is why this is not a single one.
func TestAShaderCompilesEveryTimeWhateverFollowsItsSourceInMemory(t *testing.T) {
	long := tintFragmentShader + "\n// " + strings.Repeat("padding ", 400) + "\n"

	withGL(t, func(scene *glScene) {
		for i := 0; i < 300; i++ {
			shader, err := NewShader(vertexShaderSource, long+strings.Repeat("\n", i%7))
			if !assert.NoError(t, err, "compile %d", i) {
				return
			}

			shader.Delete()
		}
	})
}
