package effects

import (
	"image/color"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering/gltest"
	"github.com/stretchr/testify/assert"
)

const size = gltest.Width

func TestMain(m *testing.M) {
	gltest.Main(m)
}

// scene is a drawing context of the size of the test window, with the shader that the
// composite is drawn with.
type scene struct {
	t         *testing.T
	batch     *rendering.SpriteBatch
	targets   *rendering.TargetStack
	composite *rendering.Shader
}

// withGL calls fn on the main thread with a context to draw in, or skips the test where
// there is none. Inside it fail with assert.
func withGL(t *testing.T, fn func(s *scene)) {
	t.Helper()

	gltest.Run(t, func() {
		defaultShader, err := rendering.NewDefaultShader()
		if !assert.NoError(t, err) {
			return
		}
		defer defaultShader.Delete()

		composite, err := rendering.NewSpriteShader(compositeSource)
		if !assert.NoError(t, err) {
			return
		}
		defer composite.Delete()

		batch := rendering.NewSpriteBatch(defaultShader, size, size)
		fn(&scene{t: t, batch: batch, targets: rendering.NewTargetStack(batch, size, size), composite: composite})
	})
}

// pixel returns the color at a pixel of the window, counted from its top left corner.
func pixel(x, y int) color.RGBA {
	img := rendering.ReadPixels(size, size)
	i := img.PixOffset(x, y)

	return color.RGBA{R: img.Pix[i], G: img.Pix[i+1], B: img.Pix[i+2], A: img.Pix[i+3]}
}

var (
	red  = rendering.Color{R: 1, G: 0, B: 0, A: 1}
	blue = rendering.Color{R: 0, G: 0, B: 1, A: 1}
)

// newTarget returns a target of the size of the window, or a half of it, in the format.
func (s *scene) newTarget(divisor int, format rendering.TargetFormat) *rendering.Target {
	target, err := rendering.NewTarget(size/divisor, size/divisor, format)
	if !assert.NoError(s.t, err) {
		panic(err)
	}

	return target
}

// drawSceneOf draws a picture into a target that the composite is then drawn from: the left
// half red and the right blue, or the top half red and the bottom blue.
func (s *scene) drawSceneOf(target *rendering.Target, topAndBottom bool) {
	s.targets.Push(target)
	rendering.Clear(rendering.Color{})
	s.batch.Begin()
	if topAndBottom {
		s.batch.FillRect(0, 0, size, size/2, red)
		s.batch.FillRect(0, size/2, size, size/2, blue)
	} else {
		s.batch.FillRect(0, 0, size/2, size, red)
		s.batch.FillRect(size/2, 0, size/2, size, blue)
	}
	s.batch.End()
	s.targets.Pop()
}

// fillDistortion fills a distortion target with the same displacement everywhere.
func (s *scene) fillDistortion(target *rendering.Target, displacement math.Vector) {
	s.targets.Push(target)
	rendering.Clear(rendering.Color{R: displacement.X, G: displacement.Y, B: 0, A: 1})
	s.targets.Pop()
}

func (s *scene) composeWith(scene, distortion *rendering.Target, zoom float32) {
	drawComposite(s.batch, s.composite, scene.Texture(), distortion.Texture(), math.Vector{X: size, Y: size}, zoom)
}

func TestTheCompositeOfNothingIsTheSceneItself(t *testing.T) {
	withGL(t, func(s *scene) {
		picture := s.newTarget(1, rendering.TargetRGBA8)
		defer picture.Delete()
		distortion := s.newTarget(2, rendering.TargetRGBA16F)
		defer distortion.Delete()

		s.drawSceneOf(picture, false)
		s.targets.Push(distortion)
		rendering.Clear(rendering.Color{})
		s.targets.Pop()

		// What the pass draws is the picture, to the byte, where nothing was drawn into the
		// buffer: that is every frame of a game in which nothing is breached.
		s.batch.Begin()
		s.batch.SetBlendMode(rendering.BlendOpaque)
		s.batch.DrawFullscreen(picture.Texture())
		s.batch.End()
		direct := rendering.ReadPixels(size, size)

		rendering.Clear(rendering.Color{})
		s.composeWith(picture, distortion, 1)
		through := rendering.ReadPixels(size, size)

		assert.Equal(t, direct.Pix, through.Pix)
		assert.Equal(t, color.RGBA{R: 255, A: 255}, pixel(4, 4), "and it is a picture and not nothing")
	})
}

func TestTheCompositeMovesWhatIsUnderEachPixelByTheDistortion(t *testing.T) {
	for _, tc := range []struct {
		name         string
		topAndBottom bool
		displacement math.Vector
		zoom         float32
		x, y         int
		expected     color.RGBA
	}{
		// A pixel shows what is a displacement away from it: 8 units to the right of x=26 is
		// the blue half, and of x=22 the red. Down the window is the way y grows.
		{"right, across the edge", false, math.Vector{X: 8}, 1, 26, 8, color.RGBA{B: 255, A: 255}},
		{"right, short of the edge", false, math.Vector{X: 8}, 1, 22, 8, color.RGBA{R: 255, A: 255}},
		{"left, across the edge", false, math.Vector{X: -8}, 1, 38, 8, color.RGBA{R: 255, A: 255}},
		{"down, across the edge", true, math.Vector{Y: 8}, 1, 8, 26, color.RGBA{B: 255, A: 255}},
		{"down, short of the edge", true, math.Vector{Y: 8}, 1, 8, 22, color.RGBA{R: 255, A: 255}},
		{"up, across the edge", true, math.Vector{Y: -8}, 1, 8, 38, color.RGBA{R: 255, A: 255}},

		// The world is drawn at half the size, so 8 units of it are 4 of the window
		{"zoomed out", false, math.Vector{X: 8}, 0.5, 26, 8, color.RGBA{R: 255, A: 255}},
		{"zoomed out, nearer", false, math.Vector{X: 8}, 0.5, 29, 8, color.RGBA{B: 255, A: 255}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			withGL(t, func(s *scene) {
				picture := s.newTarget(1, rendering.TargetRGBA8)
				defer picture.Delete()
				distortion := s.newTarget(2, rendering.TargetRGBA16F)
				defer distortion.Delete()

				s.drawSceneOf(picture, tc.topAndBottom)
				s.fillDistortion(distortion, tc.displacement)

				s.composeWith(picture, distortion, tc.zoom)
				assert.Equal(t, tc.expected, pixel(tc.x, tc.y))
			})
		})
	}
}

func TestARingMovesThePictureAwayFromItsMiddleAndOnlyNearIt(t *testing.T) {
	withGL(t, func(s *scene) {
		distortion := s.newTarget(1, rendering.TargetRGBA16F)
		defer distortion.Delete()

		shader, err := rendering.NewSpriteShader(shockwaveSource)
		if !assert.NoError(t, err) {
			return
		}
		defer shader.Delete()

		// A ring of this age is about 19 units out, and 15 wide
		waves := &Shockwaves{shader: shader, waves: []wave{{center: math.Vector{X: size / 2, Y: size / 2}, ageMs: 0.05 * shockwaveMs}}}

		s.targets.Push(distortion)
		rendering.Clear(rendering.Color{})
		view := math.Rect{Max: math.Vector{X: size, Y: size}}
		waves.draw(s.batch, view)

		values := rendering.ReadPixelsFloat(size, size)
		s.targets.Pop()

		at := func(x, y int) (dx, dy float32) {
			i := (y*size + x) * 4
			return values[i], values[i+1]
		}

		// 19 units from the middle, the displacement is out, and about as large as the ring
		dx, dy := at(size/2+19, size/2)
		assert.Greater(t, dx, float32(8), "right of the middle, out is right")
		assert.InDelta(t, 0, dy, 0.5)

		dx, dy = at(size/2-19, size/2)
		assert.Less(t, dx, float32(-8), "left of it, out is left")
		assert.InDelta(t, 0, dy, 0.5)

		dx, dy = at(size/2, size/2+19)
		assert.Greater(t, dy, float32(8), "below it, out is down the window")
		assert.InDelta(t, 0, dx, 0.5)

		_, dy = at(size/2, size/2-19)
		assert.Less(t, dy, float32(-8), "above it, out is up")

		// The middle itself is a half unit from the pixel's, and is moved a little, the way the
		// ring would push it, which is less than half what the ring itself does
		dx, dy = at(size/2, size/2)
		assert.Less(t, math.Vector{X: dx, Y: dy}.Len(), float32(6))

		// Past the ring, at the corner of the window, it has all but gone
		cornerX, cornerY := at(1, 1)
		ringX, _ := at(size/2-19, size/2)
		assert.Less(t, math.Vector{X: cornerX, Y: cornerY}.Len(), -ringX/4)
	})
}

func TestARingIsDrawnOnlyWhereItIsInView(t *testing.T) {
	withGL(t, func(s *scene) {
		distortion := s.newTarget(1, rendering.TargetRGBA16F)
		defer distortion.Delete()

		shader, err := rendering.NewSpriteShader(shockwaveSource)
		if !assert.NoError(t, err) {
			return
		}
		defer shader.Delete()

		waves := &Shockwaves{shader: shader, waves: []wave{{center: math.Vector{X: 10000, Y: 10000}, ageMs: 100}}}

		s.targets.Push(distortion)
		rendering.Clear(rendering.Color{})
		waves.draw(s.batch, math.Rect{Max: math.Vector{X: size, Y: size}})

		for _, v := range rendering.ReadPixelsFloat(size, size) {
			if v != 0 {
				assert.Fail(t, "a ring far off the screen drew into it")
				break
			}
		}
		s.targets.Pop()
	})
}

func TestARingGrowsFadesAndEnds(t *testing.T) {
	radius0, width0, strength0 := ring(0)
	radiusMid, widthMid, strengthMid := ring(0.5)
	radius1, width1, strength1 := ring(1)

	assert.Zero(t, radius0)
	assert.Less(t, radius0, radiusMid)
	assert.Less(t, radiusMid, radius1)
	assert.InDelta(t, shockwaveReach, radius1, 0.001, "it reaches as far as it is told to")

	assert.Less(t, width0, widthMid)
	assert.Less(t, widthMid, width1)

	assert.InDelta(t, shockwaveStrength, strength0, 0.001)
	assert.Less(t, strengthMid, strength0)
	assert.Zero(t, strength1, "and is gone when it gets there")

	// It is half way there after more than half of its life: it slows
	assert.Greater(t, radiusMid, radius1/2)
}

func TestShockwavesBeginAtABreachAndEndWithTheirTime(t *testing.T) {
	waves := &Shockwaves{}

	waves.Spawn(math.Vector{X: 1, Y: 2})
	waves.Spawn(math.Vector{X: 3, Y: 4})
	assert.Len(t, waves.waves, 2)

	waves.age(shockwaveMs / 2)
	assert.Len(t, waves.waves, 2)

	waves.Spawn(math.Vector{X: 5, Y: 6})
	waves.age(shockwaveMs/2 + 1)
	if assert.Len(t, waves.waves, 1, "the two that were first are over, and the third is not") {
		assert.Equal(t, math.Vector{X: 5, Y: 6}, waves.waves[0].center)
	}

	waves.age(shockwaveMs)
	assert.Empty(t, waves.waves)
}
