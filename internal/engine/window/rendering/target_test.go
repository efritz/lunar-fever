package rendering

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

var (
	redColor   = Color{R: 1, G: 0, B: 0, A: 1}
	greenColor = Color{R: 0, G: 1, B: 0, A: 1}
	blueColor  = Color{R: 0, G: 0, B: 1, A: 1}
)

func TestTargetsChangeBetweenBeginAndEndOfTheBatchNotWithin(t *testing.T) {
	batch := NewSpriteBatch(nil, 64, 64)
	stack := NewTargetStack(batch, 64, 64)

	batch.drawing = true
	assert.Panics(t, func() { stack.Push(&Target{}) })
	assert.Panics(t, func() { stack.Pop() })
}

func TestAnEmptyStackHasNothingToPop(t *testing.T) {
	stack := NewTargetStack(NewSpriteBatch(nil, 64, 64), 64, 64)

	assert.Nil(t, stack.Current())
	assert.PanicsWithValue(t, "no target to pop", func() { stack.Pop() })
}

func TestWhatIsDrawnIntoATargetIsDrawnFromItTheRightWayUp(t *testing.T) {
	withGL(t, func(scene *glScene) {
		// Half the size of the window in pixels, to show that the viewport follows the target
		target, err := NewTarget(glWidth/2, glHeight/2, TargetRGBA8)
		if !assert.NoError(t, err) {
			return
		}
		defer target.Delete()

		scene.targets.Push(target)
		assert.Same(t, target, scene.targets.Current())
		Clear(blueColor)

		scene.batch.Begin()
		scene.batch.FillRect(0, 0, glWidth/2, glHeight/2, redColor) // its top left quarter
		scene.batch.End()
		scene.targets.Pop()

		assert.Nil(t, scene.targets.Current())
		assert.Equal(t, [4]uint8{0, 0, 0, 0}, scene.pixel(8, 8), "the window has been left alone")

		scene.batch.Begin()
		scene.batch.Draw(target.Texture(), 0, 0, glWidth, glHeight)
		scene.batch.End()

		assert.Equal(t, [4]uint8{255, 0, 0, 255}, scene.pixel(8, 8), "top left")
		assert.Equal(t, [4]uint8{0, 0, 255, 255}, scene.pixel(glWidth-8, 8), "top right")
		assert.Equal(t, [4]uint8{0, 0, 255, 255}, scene.pixel(8, glHeight-8), "bottom left")
	})
}

func TestTargetsNest(t *testing.T) {
	withGL(t, func(scene *glScene) {
		outer, err := NewTarget(glWidth, glHeight, TargetRGBA8)
		if !assert.NoError(t, err) {
			return
		}
		defer outer.Delete()

		inner, err := NewTarget(glWidth/2, glHeight/2, TargetRGBA8)
		if !assert.NoError(t, err) {
			return
		}
		defer inner.Delete()

		scene.targets.Push(outer)
		Clear(redColor)

		scene.targets.Push(inner)
		Clear(greenColor)
		assert.Equal(t, [4]uint8{0, 255, 0, 255}, scene.pixelOfCurrent(inner.Width(), inner.Height(), 2, 2))

		scene.targets.Pop()
		assert.Same(t, outer, scene.targets.Current())
		assert.Equal(t, [4]uint8{255, 0, 0, 255}, scene.pixelOfCurrent(outer.Width(), outer.Height(), 2, 2), "back in the outer one, as it was")

		scene.targets.Pop()
		assert.Nil(t, scene.targets.Current())

		scene.batch.Begin()
		scene.batch.FillRect(0, 0, glWidth, glHeight, blueColor)
		scene.batch.End()
		assert.Equal(t, [4]uint8{0, 0, 255, 255}, scene.pixel(2, 2), "and the window is the window")
	})
}

func TestAFloatTargetKeepsWhatIsAboveOne(t *testing.T) {
	// 0.6 and 0.6 summed is 1.2. Drawn through a shader that halves it that is 0.6 where the
	// target kept it, and 0.5 where it was cut at one first.
	halve := func(t *testing.T) *Shader {
		shader, err := NewShader(vertexShaderSource, tintFragmentShader)
		if !assert.NoError(t, err) {
			return nil
		}

		shader.SetColor("u_tint", Color{R: 0.5, G: 0.5, B: 0.5, A: 1})
		shader.SetFloat("u_strength", 1)
		return shader
	}

	for _, tc := range []struct {
		name     string
		format   TargetFormat
		expected uint8
	}{
		{"float", TargetRGBA16F, 153},
		{"bytes", TargetRGBA8, 128},
	} {
		t.Run(tc.name, func(t *testing.T) {
			withGL(t, func(scene *glScene) {
				target, err := NewTarget(glWidth, glHeight, tc.format)
				if !assert.NoError(t, err) {
					return
				}
				defer target.Delete()

				shader := halve(t)
				if shader == nil {
					return
				}
				defer shader.Delete()

				scene.targets.Push(target)
				Clear(Color{})
				scene.batch.Begin()
				scene.batch.SetBlendMode(BlendAdditive)
				scene.batch.FillRect(0, 0, glWidth, glHeight, Color{R: 0.6, A: 1})
				scene.batch.FillRect(0, 0, glWidth, glHeight, Color{R: 0.6, A: 1})
				scene.batch.End()
				scene.targets.Pop()

				scene.batch.Begin()
				scene.batch.SetShader(shader)
				scene.batch.Draw(target.Texture(), 0, 0, glWidth, glHeight)
				scene.batch.End()

				assert.InDelta(t, tc.expected, scene.pixel(8, 8)[0], 2)
			})
		})
	}
}

// drawSomeFrame draws what a frame holds that could come out differently when it goes through a
// target: overlapping sprites that are translucent, turned, and not on whole pixels, and a
// sprite of a texture.
func drawSomeFrame(batch *SpriteBatch, texture Texture) {
	batch.Begin()
	batch.FillRect(0, 0, glWidth, glHeight, Color{R: 0.2, G: 0.3, B: 0.4, A: 1})
	batch.FillRect(5.3, 7.7, 30.2, 20.9, Color{R: 1, G: 0.5, B: 0, A: 0.6}, WithRotation(0.4))
	batch.FillRect(20.5, 12.25, 33.3, 25.1, Color{R: 0, G: 0.9, B: 0.7, A: 0.35})
	batch.Draw(texture, 3.5, 40.25, 21.5, 11.5, WithColor(Color{R: 1, G: 1, B: 1, A: 0.8}))
	batch.End()
}

func TestAFrameDrawnThroughATargetIsThePictureDrawnDirectly(t *testing.T) {
	withGL(t, func(scene *glScene) {
		texture := redAndBlue()

		drawSomeFrame(scene.batch, texture)
		direct := ReadPixels(glWidth, glHeight)

		Clear(Color{})
		target, err := NewTarget(glWidth, glHeight, TargetRGBA8)
		if !assert.NoError(t, err) {
			return
		}
		defer target.Delete()

		scene.targets.Push(target)
		Clear(Color{})
		drawSomeFrame(scene.batch, texture)
		scene.targets.Pop()

		scene.batch.Begin()
		scene.batch.SetBlendMode(BlendOpaque)
		scene.batch.DrawFullscreen(target.Texture())
		scene.batch.End()
		through := ReadPixels(glWidth, glHeight)

		assert.Equal(t, direct.Pix, through.Pix)
	})
}

func TestDrawFullscreenIgnoresTheViewMatrixAndPutsItBack(t *testing.T) {
	withGL(t, func(scene *glScene) {
		shifted := scene.batch.viewMatrix
		shifted.M03 = 20

		scene.batch.SetViewMatrix(shifted)
		scene.batch.Begin()
		scene.batch.DrawFullscreen(redAndBlue(), WithColor(White))
		assert.Equal(t, shifted, scene.batch.viewMatrix)
		scene.batch.End()

		assert.Equal(t, [4]uint8{255, 0, 0, 255}, scene.pixel(1, 8), "still at the left edge of the window")
	})
}
