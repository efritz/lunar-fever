package effects

import (
	"image/color"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering/gltest"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/air"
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

// composeWith draws the composite of a scene and a distortion, with no wind, at a zoom.
func (s *scene) composeWith(scene, distortion *rendering.Target, zoom float32) {
	s.compose(compositeInputs{scene: scene.Texture(), distortion: distortion.Texture(), zoom: zoom})
}

// compose draws the composite of the window, looking at the part of the world that starts at
// its top left corner, over a map the size of the window unless the inputs say otherwise.
func (s *scene) compose(in compositeInputs) {
	if in.flow.ID == 0 {
		empty := rendering.NewFloatTexture(1, 1)
		defer empty.Delete()
		in.flow = empty.Texture()
	}

	if in.mapSize == (math.Vector{}) {
		in.mapSize = math.Vector{X: size, Y: size}
	}

	if in.view == (math.Rect{}) {
		in.view = math.Rect{Max: math.Vector{X: size, Y: size}}
	}

	in.screen = math.Vector{X: size, Y: size}
	drawComposite(s.batch, s.composite, in)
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

func TestAChargeGivesOneRingWhereItLayAndNotAnotherForTheWallItBreaches(t *testing.T) {
	waves := &Shockwaves{}

	// A charge against the wall on the east edge of (1, 5), which it breaches
	charge := math.Vector{X: 6*64 - 12, Y: 64 + 40}
	breach := world.WallBreachedEvent{EdgeRef: maps.EdgeRef{Row: 1, Col: 5, Edge: maps.EastEdge}}
	waves.onChargeDetonated(world.ChargeDetonatedEvent{Position: charge})
	waves.onWallBreached(breach)
	if assert.Len(t, waves.waves, 1) {
		assert.Equal(t, charge, waves.waves[0].center)
	}

	// A wall breached by anything else has its own
	waves.age(10)
	waves.onWallBreached(breach)
	assert.Len(t, waves.waves, 2)
}

// stripes draws a picture of red and blue columns, two pixels wide, into a target, so that
// any movement of it shows.
func (s *scene) drawStripes(target *rendering.Target) {
	s.targets.Push(target)
	rendering.Clear(rendering.Color{})
	s.batch.Begin()
	for x := 0; x < size; x += 2 {
		color := red
		if x%4 == 2 {
			color = blue
		}
		s.batch.FillRect(float32(x), 0, 2, size, color)
	}
	s.batch.End()
	s.targets.Pop()
}

// flowOf returns a field of 8 by 8 tiles over a map the size of the window, which has the
// given flow on the tiles from column and row 2 to 5, and none elsewhere.
func flowOf(t *testing.T, flow math.Vector) *rendering.FloatTexture {
	field := rendering.NewFloatTexture(8, 8)
	values := make([]float32, 8*8*2)
	for row := 2; row <= 5; row++ {
		for col := 2; col <= 5; col++ {
			values[(row*8+col)*2], values[(row*8+col)*2+1] = flow.X, flow.Y
		}
	}

	assert.NoError(t, field.Update(values))
	return field
}

func TestWindMovesThePictureWhereTheAirGoesAndNowhereElse(t *testing.T) {
	withGL(t, func(s *scene) {
		picture := s.newTarget(1, rendering.TargetRGBA8)
		defer picture.Delete()
		distortion := s.newTarget(2, rendering.TargetRGBA16F)
		defer distortion.Delete()
		s.drawStripes(picture)
		s.targets.Push(distortion)
		rendering.Clear(rendering.Color{})
		s.targets.Pop()

		s.composeWith(picture, distortion, 1)
		still := rendering.ReadPixels(size, size)

		flow := flowOf(t, math.Vector{X: 2})
		defer flow.Delete()

		rendering.Clear(rendering.Color{})
		s.compose(compositeInputs{scene: picture.Texture(), distortion: distortion.Texture(), flow: flow.Texture(), zoom: 1, timeSec: 0.3})
		windy := rendering.ReadPixels(size, size)

		differs := func(x0, y0, x1, y1 int) int {
			n := 0
			for y := y0; y < y1; y++ {
				for x := x0; x < x1; x++ {
					i := still.PixOffset(x, y)
					if string(still.Pix[i:i+4]) != string(windy.Pix[i:i+4]) {
						n++
					}
				}
			}

			return n
		}

		// The air goes on tiles of 8 units from 16 to 48. A pixel shows what is at most 9 units
		// from it, and the field is blended from the tiles round it, so the picture is moved
		// from 6 to 58 and nowhere near the edge.
		assert.Greater(t, differs(16, 16, 48, 48), 200, "the picture is moved where the air goes")
		assert.Zero(t, differs(0, 0, size, 5), "and not above it")
		assert.Zero(t, differs(0, size-5, size, size), "or below")
		assert.Zero(t, differs(0, 0, 5, size), "or to the left")
		assert.Zero(t, differs(size-5, 0, size, size), "or to the right")
	})
}

func TestWindGoesOnInTime(t *testing.T) {
	withGL(t, func(s *scene) {
		picture := s.newTarget(1, rendering.TargetRGBA8)
		defer picture.Delete()
		distortion := s.newTarget(2, rendering.TargetRGBA16F)
		defer distortion.Delete()
		s.drawStripes(picture)

		flow := flowOf(t, math.Vector{X: 2})
		defer flow.Delete()

		at := func(timeSec float32) []uint8 {
			rendering.Clear(rendering.Color{})
			s.compose(compositeInputs{scene: picture.Texture(), distortion: distortion.Texture(), flow: flow.Texture(), zoom: 1, timeSec: timeSec})
			return rendering.ReadPixels(size, size).Pix
		}

		assert.Equal(t, at(0.3), at(0.3), "the same time is the same picture")
		assert.NotEqual(t, at(0.3), at(0.6), "and a later time is not")
	})
}

func TestWindNeedsAirToGo(t *testing.T) {
	withGL(t, func(s *scene) {
		picture := s.newTarget(1, rendering.TargetRGBA8)
		defer picture.Delete()
		distortion := s.newTarget(2, rendering.TargetRGBA16F)
		defer distortion.Delete()
		s.drawStripes(picture)

		still := func(timeSec float32) []uint8 {
			rendering.Clear(rendering.Color{})
			s.compose(compositeInputs{scene: picture.Texture(), distortion: distortion.Texture(), zoom: 1, timeSec: timeSec})
			return rendering.ReadPixels(size, size).Pix
		}

		// An empty field, whenever it is: the scene to the byte
		s.targets.Push(distortion)
		rendering.Clear(rendering.Color{})
		s.targets.Pop()

		s.batch.Begin()
		s.batch.SetBlendMode(rendering.BlendOpaque)
		s.batch.DrawFullscreen(picture.Texture())
		s.batch.End()
		direct := rendering.ReadPixels(size, size).Pix

		assert.Equal(t, direct, still(0))
		assert.Equal(t, direct, still(12.34))
	})
}

func TestTheFlowGridIsTheForceOnEachTileAndIsZeroedOnceWhenTheBurstsEnd(t *testing.T) {
	grid := newFlowGrid(3, 2)

	// Force to the right on the tile at row 1, column 0, and none elsewhere
	force := func(p math.Vector) math.Vector {
		if maps.TileAt(p) == (maps.Tile{Row: 1, Col: 0}) {
			return math.Vector{X: 1.5}
		}

		return math.Vector{}
	}

	assert.False(t, grid.fill(force, nil, 16), "nothing to say of a base nothing has breached")

	bursts := []*air.Burst{{Tile: maps.Tile{Row: 1, Col: 0}, Side: maps.NorthSide}}
	assert.True(t, grid.fill(force, bursts, 16))
	assert.InDeltaSlice(t, []float32{
		0, -1.5 * pastHoleShare, 0, 0, 0, 0, // row 0: the tile across the hole, above the tile it leaves
		1.5, 0, 0, 0, 0, 0, // row 1: the force, on the tile that is emptied
	}, grid.values, 0.0001)

	assert.True(t, grid.fill(force, nil, 2000), "the end of the bursts is said once")
	assert.Equal(t, make([]float32, 12), grid.values)
	assert.False(t, grid.fill(force, nil, 16))
}

func TestTheTileAcrossAHoleGetsAShareOfTheForceAtIt(t *testing.T) {
	grid := newFlowGrid(3, 2)

	force := func(p math.Vector) math.Vector {
		if maps.TileAt(p) == (maps.Tile{Row: 1, Col: 1}) {
			return math.Vector{X: 2}
		}

		return math.Vector{}
	}

	// The air leaves the tile at row 1, column 1 through its east side, to column 2
	grid.fill(force, []*air.Burst{{Tile: maps.Tile{Row: 1, Col: 1}, Side: maps.EastSide}}, 16)
	across := (1*3 + 2) * 2
	assert.InDelta(t, 2*pastHoleShare, grid.values[across], 0.0001)
	assert.Zero(t, grid.values[across+1])

	// Out of the map there is nothing to show it on
	grid.fill(force, []*air.Burst{{Tile: maps.Tile{Row: 1, Col: 1}, Side: maps.SouthSide}}, 16)
	assert.Equal(t, 2.0, float64(grid.values[(1*3+1)*2]), "and nothing is written past the end")

	// A tile that has force of its own is left as it is
	force = func(p math.Vector) math.Vector { return math.Vector{X: 1, Y: 1} }
	grid.fill(force, []*air.Burst{{Tile: maps.Tile{Row: 0, Col: 0}, Side: maps.EastSide}}, 16)
	assert.Equal(t, float32(1), grid.values[(0*3+1)*2])
	assert.Equal(t, float32(1), grid.values[(0*3+1)*2+1])
}

func TestTheFlowFieldIsQuietUntilABurstWritesToItAndOnceTheEndIsDrawn(t *testing.T) {
	field := &FlowField{grid: newFlowGrid(3, 2)}
	force := func(math.Vector) math.Vector { return math.Vector{X: 1} }
	assert.True(t, field.Quiet())

	field.grid.fill(force, []*air.Burst{{Tile: maps.Tile{Row: 1, Col: 0}, Side: maps.NorthSide}}, 16)
	assert.False(t, field.Quiet())

	// The frame after the last burst is drawn with the field it still holds, which it zeroes
	field.grid.fill(force, nil, 2000)
	assert.True(t, field.Quiet())
}

func TestShockwavesAreActiveWhileARingGoesOut(t *testing.T) {
	waves := &Shockwaves{}
	assert.False(t, waves.Active())

	waves.Spawn(math.Vector{})
	assert.True(t, waves.Active())

	waves.age(shockwaveMs)
	assert.False(t, waves.Active())
}

func TestTheAirPastAHoleGoesOutAndFadesToNothing(t *testing.T) {
	const width = pastHoleReach + 4
	grid := newFlowGrid(width, 1)

	// Force toward the hole, at column 1, on the tile that has it; the hole is on its east side
	force := func(p math.Vector) math.Vector {
		if maps.TileAt(p) == (maps.Tile{Row: 0, Col: 1}) {
			return math.Vector{X: 2}
		}

		return math.Vector{}
	}

	grid.fill(force, []*air.Burst{{Tile: maps.Tile{Row: 0, Col: 1}, Side: maps.EastSide}}, 16)

	// It goes the way of the force, from the high pressure through the hole, and never back
	previous := grid.values[1*2]
	assert.Equal(t, float32(2), previous)
	for col := 2; col <= 1+pastHoleReach; col++ {
		x := grid.values[col*2]
		assert.Greater(t, x, float32(0), "column %d goes out", col)
		assert.Less(t, x, previous, "column %d is fainter than the one before", col)
		previous = x
	}

	// and the tile after the last is still, so that it ends in nothing
	assert.Zero(t, grid.values[(2+pastHoleReach)*2])
	assert.Less(t, previous, 2*pastHoleShare/pastHoleReach+0.0001)
}

func TestTheWindEasesToNothingOverTheDecayWhenTheBurstsEnd(t *testing.T) {
	grid := newFlowGrid(3, 2)
	force := func(p math.Vector) math.Vector {
		if maps.TileAt(p) == (maps.Tile{Row: 1, Col: 0}) {
			return math.Vector{X: 2}
		}

		return math.Vector{}
	}

	// A burst that goes on is at full strength with no lag
	bursts := []*air.Burst{{Tile: maps.Tile{Row: 1, Col: 0}, Side: maps.NorthSide}}
	grid.fill(force, bursts, 16)
	assert.InDelta(t, 2, grid.values[(1*3+0)*2], 0.0001)
	grid.fill(force, bursts, 16)
	assert.InDelta(t, 2, grid.values[(1*3+0)*2], 0.0001)

	// The connection is cut: the wind falls in a straight line, and is nonzero until the end
	const stepMs = 100
	steps := int(windDecaySec * 1000 / stepMs)
	previous := float32(2)
	for i := 1; i < steps; i++ {
		assert.True(t, grid.fill(force, nil, stepMs))
		got := grid.values[(1*3+0)*2]
		assert.Greater(t, got, float32(0), "step %d", i)
		assert.Less(t, got, previous, "step %d", i)
		assert.InDelta(t, 2*(1-float32(i)/float32(steps)), got, 0.001)
		previous = got
	}

	assert.True(t, grid.fill(force, nil, stepMs))
	assert.Equal(t, make([]float32, 12), grid.values)
	assert.False(t, grid.fill(force, nil, stepMs))
}
