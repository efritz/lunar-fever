package rendering

import (
	"image"
	stdmath "math"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// These tests never let the batch flush a non-empty buffer, since that issues GL calls.
// Begin also needs GL, so drawing is entered by setting the flag directly.

func newDrawingBatch() *SpriteBatch {
	sb := NewSpriteBatch(nil, 1024, 576)
	sb.drawing = true
	return sb
}

type vertex struct {
	x, y, u, v float32
	color      Color
}

// batchVertices returns what the batch holds, with each color as the shader reads it: a byte
// as a fraction of 255.
func batchVertices(t *testing.T, sb *SpriteBatch) []vertex {
	t.Helper()
	require.Zero(t, int32(len(sb.vertices))%numVerticesPerRect)

	var vs []vertex
	for _, v := range sb.vertices {
		vs = append(vs, vertex{v.x, v.y, v.u, v.v, Color{float32(v.color&0xff) / 255, float32(v.color>>8&0xff) / 255, float32(v.color>>16&0xff) / 255, float32(v.color>>24) / 255}})
	}

	return vs
}

// quantized is a color as the batch holds it, and as a shader reads it: each part to the
// nearest of 256.
func quantized(c Color) Color {
	return Color{float32(colorByte(c.R)) / 255, float32(colorByte(c.G)) / 255, float32(colorByte(c.B)) / 255, float32(colorByte(c.A)) / 255}
}

// corners returns the quad corners, which are written in (top-left, top-right, bottom-right,
// bottom-left) order and drawn as two triangles by index (see quadIndices).
func corners(t *testing.T, vs []vertex) [4]vertex {
	t.Helper()
	require.Len(t, vs, 4)
	return [4]vertex{vs[0], vs[1], vs[2], vs[3]}
}

func assertCorner(t *testing.T, v vertex, x, y, u, vv float32) {
	t.Helper()
	assert.InDelta(t, x, v.x, 1e-4, "x")
	assert.InDelta(t, y, v.y, 1e-4, "y")
	assert.InDelta(t, u, v.u, 1e-6, "u")
	assert.InDelta(t, vv, v.v, 1e-6, "v")
}

func TestNewSpriteBatch(t *testing.T) {
	sb := NewSpriteBatch(nil, 1024, 576)
	assert.False(t, sb.drawing)
	assert.Empty(t, sb.vertices)
	assert.Equal(t, int(SpriteBatchSize*numVerticesPerRect), cap(sb.vertices))
	assert.Equal(t, math.IdentityMatrix, sb.viewMatrix)
	assert.Equal(t, math.OrthoMatrix(0, 1024, 0, 576, 1, -1), sb.projectionMatrix)
}

func TestSpriteBatchSetViewMatrixWhenNotDrawing(t *testing.T) {
	sb := NewSpriteBatch(nil, 1024, 576)
	m := math.IdentityMatrix.Translate(10, 20).Scale(2, 2, 1)
	sb.SetViewMatrix(m)
	assert.Equal(t, m, sb.viewMatrix)
}

func TestSpriteBatchCombinedMatrix(t *testing.T) {
	sb := NewSpriteBatch(nil, 1024, 576)
	assert.Equal(t, sb.projectionMatrix.Transpose(), sb.combinedMatrix(), "identity view leaves the projection")

	view := math.IdentityMatrix.Translate(5, 6)
	sb.SetViewMatrix(view)
	assert.Equal(t, sb.projectionMatrix.Transpose().Multiply(view), sb.combinedMatrix())
}

func TestSpriteBatchPanicsWhenNotDrawing(t *testing.T) {
	sb := NewSpriteBatch(nil, 1024, 576)
	tex := NewTexture(1, 16, 16)

	assert.PanicsWithValue(t, "not drawing", sb.End)
	assert.PanicsWithValue(t, "not drawing", func() { sb.Draw(tex, 0, 0, 1, 1) })
	assert.PanicsWithValue(t, "not drawing", func() { sb.DrawWithOptions(tex, 0, 0, 1, 1, DrawOptions{}) })
}

func TestSpriteBatchBeginWhileDrawingPanics(t *testing.T) {
	sb := newDrawingBatch()
	assert.PanicsWithValue(t, "already drawing", sb.Begin)
}

func TestSpriteBatchEndWithoutVertices(t *testing.T) {
	sb := newDrawingBatch()
	sb.End()
	assert.False(t, sb.drawing)
}

func TestSpriteBatchEndWithUnsetTexturePanics(t *testing.T) {
	sb := newDrawingBatch()
	sb.Draw(Texture{}, 0, 0, 1, 1)
	require.NotEmpty(t, sb.vertices)

	assert.PanicsWithValue(t, "texture is not set", sb.End)
}

func TestSpriteBatchDraw(t *testing.T) {
	tex := NewTexture(1, 64, 64)
	region := tex.Region(16, 32, 16, 16) // u 0.25..0.5, v 0.5..0.75
	tint := Color{R: 0.1, G: 0.2, B: 0.3, A: 0.4}

	type quad [4][4]float32 // per corner: x, y, u, v

	testCases := []struct {
		name    string
		texture Texture
		x, y    float32
		w, h    float32
		opts    []DrawOptionFunc
		color   Color
		want    quad
	}{
		{
			name:    "plain",
			texture: tex,
			x:       10, y: 20, w: 30, h: 40,
			color: White,
			want:  quad{{10, 20, 0, 0}, {40, 20, 1, 0}, {40, 60, 1, 1}, {10, 60, 0, 1}},
		},
		{
			name:    "region",
			texture: region,
			x:       0, y: 0, w: 16, h: 16,
			color: White,
			want:  quad{{0, 0, 0.25, 0.5}, {16, 0, 0.5, 0.5}, {16, 16, 0.5, 0.75}, {0, 16, 0.25, 0.75}},
		},
		{
			name:    "color",
			texture: tex,
			x:       0, y: 0, w: 1, h: 1,
			opts:  []DrawOptionFunc{WithColor(tint)},
			color: tint,
			want:  quad{{0, 0, 0, 0}, {1, 0, 1, 0}, {1, 1, 1, 1}, {0, 1, 0, 1}},
		},
		{
			name:    "origin without rotation or scale has no effect",
			texture: tex,
			x:       10, y: 10, w: 20, h: 20,
			opts:  []DrawOptionFunc{WithOrigin(10, 10)},
			color: White,
			want:  quad{{10, 10, 0, 0}, {30, 10, 1, 0}, {30, 30, 1, 1}, {10, 30, 0, 1}},
		},
		{
			name:    "scale about top left",
			texture: tex,
			x:       10, y: 10, w: 20, h: 10,
			opts:  []DrawOptionFunc{WithScale(2, 3)},
			color: White,
			want:  quad{{10, 10, 0, 0}, {50, 10, 1, 0}, {50, 40, 1, 1}, {10, 40, 0, 1}},
		},
		{
			name:    "scale about center",
			texture: tex,
			x:       0, y: 0, w: 20, h: 20,
			opts:  []DrawOptionFunc{WithOrigin(10, 10), WithScale(2, 2)},
			color: White,
			want:  quad{{-10, -10, 0, 0}, {30, -10, 1, 0}, {30, 30, 1, 1}, {-10, 30, 0, 1}},
		},
		{
			name:    "rotate quarter turn about center",
			texture: tex,
			x:       0, y: 0, w: 20, h: 10,
			opts:  []DrawOptionFunc{WithOrigin(10, 5), WithRotation(stdmath.Pi / 2)},
			color: White,
			// (x, y) -> (-y, x) about (10, 5)
			want: quad{{15, -5, 0, 0}, {15, 15, 1, 0}, {5, 15, 1, 1}, {5, -5, 0, 1}},
		},
		{
			name:    "rotate half turn about top left",
			texture: tex,
			x:       100, y: 100, w: 10, h: 10,
			opts:  []DrawOptionFunc{WithRotation(stdmath.Pi)},
			color: White,
			want:  quad{{100, 100, 0, 0}, {90, 100, 1, 0}, {90, 90, 1, 1}, {100, 90, 0, 1}},
		},
		{
			name:    "flip horizontal",
			texture: tex,
			x:       0, y: 0, w: 1, h: 1,
			opts:  []DrawOptionFunc{WithSpriteEffects(SpriteEffectFlipHorizontal)},
			color: White,
			want:  quad{{0, 0, 1, 0}, {1, 0, 0, 0}, {1, 1, 0, 1}, {0, 1, 1, 1}},
		},
		{
			name:    "flip vertical",
			texture: tex,
			x:       0, y: 0, w: 1, h: 1,
			opts:  []DrawOptionFunc{WithSpriteEffects(SpriteEffectFlipVertical)},
			color: White,
			want:  quad{{0, 0, 0, 1}, {1, 0, 1, 1}, {1, 1, 1, 0}, {0, 1, 0, 0}},
		},
		{
			name:    "flip both on region",
			texture: region,
			x:       0, y: 0, w: 1, h: 1,
			opts:  []DrawOptionFunc{WithSpriteEffects(SpriteEffectFlipHorizontal | SpriteEffectFlipVertical)},
			color: White,
			want:  quad{{0, 0, 0.5, 0.75}, {1, 0, 0.25, 0.75}, {1, 1, 0.25, 0.5}, {0, 1, 0.5, 0.5}},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			sb := newDrawingBatch()
			sb.Draw(tc.texture, tc.x, tc.y, tc.w, tc.h, tc.opts...)

			vs := batchVertices(t, sb)
			cs := corners(t, vs)
			for i, c := range cs {
				w := tc.want[i]
				assertCorner(t, c, w[0], w[1], w[2], w[3])
			}
			for _, v := range vs {
				assert.Equal(t, quantized(tc.color), v.color, "a color is held as four bytes")
			}
			assert.Equal(t, tc.texture.ID, sb.textureID)
		})
	}
}

func TestSpriteBatchDrawWithOptionsMatchesDraw(t *testing.T) {
	tex := NewTexture(1, 8, 8)
	opts := DrawOptions{
		Color:         Color{R: 0.5, G: 0.5, B: 0.5, A: 1},
		Rotation:      0.3,
		OriginX:       2,
		OriginY:       3,
		ScaleX:        1.5,
		ScaleY:        0.5,
		SpriteEffects: SpriteEffectFlipHorizontal,
	}

	a := newDrawingBatch()
	a.DrawWithOptions(tex, 4, 5, 6, 7, opts)

	b := newDrawingBatch()
	b.Draw(tex, 4, 5, 6, 7,
		WithColor(opts.Color),
		WithRotation(opts.Rotation),
		WithOrigin(opts.OriginX, opts.OriginY),
		WithScale(opts.ScaleX, opts.ScaleY),
		WithSpriteEffects(opts.SpriteEffects),
	)

	assert.Equal(t, a.vertices, b.vertices)
}

func TestSpriteBatchAccumulatesSameTexture(t *testing.T) {
	sb := newDrawingBatch()
	tex := NewTexture(1, 8, 8)

	for i := 0; i < 5; i++ {
		sb.Draw(tex, float32(i), 0, 1, 1)
	}

	assert.Len(t, sb.vertices, int(5*numVerticesPerRect))
	vs := batchVertices(t, sb)
	assert.InDelta(t, 4, vs[len(vs)-4].x, 1e-6, "last quad starts at x=4")
}

func TestSpriteBatchDrawLineMatchesDraw(t *testing.T) {
	tex := NewTexture(1, 8, 8)
	color := Color{R: 1, G: 0.5, B: 0.25, A: 1}
	along := math.Vector{X: 30, Y: 40}

	a := newDrawingBatch()
	a.white = &tex
	from := math.Vector{X: 4, Y: 6}
	a.DrawLine(from, from.Add(along), 2, color)

	b := newDrawingBatch()
	b.Draw(tex, 4, 5, 50, 2,
		WithRotation(float32(stdmath.Atan2(40, 30))),
		WithOrigin(0, 1),
		WithColor(color),
	)

	assert.Equal(t, a.vertices, b.vertices)
}

// A line has its two points on the middle of its width, and reaches half its thickness to
// either side of the line between them.
func TestSpriteBatchDrawLineSpansItsEndpoints(t *testing.T) {
	sb := newDrawingBatch()
	white := NewTexture(1, 1, 1)
	sb.white = &white
	sb.DrawLine(math.Vector{X: 10, Y: 21}, math.Vector{X: 10, Y: 27}, 2, White)

	c := corners(t, batchVertices(t, sb))

	// The line points down the screen, so its near side is to the right of the start
	assertCorner(t, c[0], 11, 21, 0, 0)
	assertCorner(t, c[1], 11, 27, 1, 0)
	assertCorner(t, c[2], 9, 27, 1, 1)
	assertCorner(t, c[3], 9, 21, 0, 1)

	for _, v := range batchVertices(t, sb) {
		assert.Equal(t, White, v.color)
	}
}

func TestSpriteBatchFillRectMatchesDrawWithTheWhiteTexture(t *testing.T) {
	white := NewTexture(7, 1, 1)
	color := Color{R: 0.2, G: 0.4, B: 0.6, A: 0.8}

	a := newDrawingBatch()
	a.white = &white
	a.FillRect(3, 4, 10, 20, color, WithOrigin(5, 10), WithRotation(0.5))

	b := newDrawingBatch()
	b.Draw(white, 3, 4, 10, 20, WithOrigin(5, 10), WithRotation(0.5), WithColor(color))

	assert.Equal(t, a.vertices, b.vertices)
	assert.Equal(t, white.ID, a.textureID)
}

func TestSpriteBatchDrawDoesNotAllocate(t *testing.T) {
	sb := newDrawingBatch()
	texture := Texture{ID: 1, U2: 1, V2: 1}
	sb.white = &texture // Making the white texture needs GL

	allocs := testing.AllocsPerRun(100, func() {
		sb.vertices = sb.vertices[:0]
		sb.Draw(texture, 10, 20, 30, 40, WithColor(Color{1, 0, 0, 1}), WithRotation(1), WithOrigin(15, 20))
		sb.FillRect(10, 20, 30, 40, White, WithRotation(1))
	})
	assert.Zero(t, allocs, "a sprite is drawn many hundreds of times a frame")
}

func TestTheBatchCountsWhatItDraws(t *testing.T) {
	withGL(t, func(scene *glScene) {
		other := uploadTexture(image.NewRGBA(image.Rect(0, 0, 1, 1)))

		scene.batch.TakeStats()

		scene.batch.Begin()
		for range 3 {
			scene.batch.FillRect(0, 0, 4, 4, redColor)
		}
		scene.batch.Draw(other, 8, 8, 4, 4)
		scene.batch.End()

		assert.Equal(t, BatchStats{Begins: 1, Flushes: 2, Sprites: 4}, scene.batch.TakeStats(), "a change of texture is a flush, as is the end")
		assert.Equal(t, BatchStats{}, scene.batch.TakeStats(), "asking starts the count again")
	})
}

// A deferred batch holds what End was given, and sends it once, in one draw, however many
// stretches of drawing there were.
func TestADeferredBatchHoldsWhatIsDrawnUntilItIsSent(t *testing.T) {
	withGL(t, func(scene *glScene) {
		scene.batch.SetDeferred(true)
		scene.batch.TakeStats()

		for i := range 5 {
			scene.batch.Begin()
			scene.batch.FillRect(float32(i*8), 0, 8, 8, redColor)
			scene.batch.End()
		}

		assert.Equal(t, BatchStats{Begins: 5, Sprites: 5}, scene.batch.TakeStats(), "nothing was sent")

		scene.batch.Flush()
		assert.Equal(t, BatchStats{Flushes: 1}, scene.batch.TakeStats(), "five stretches are one draw")
		assert.Equal(t, [4]uint8{255, 0, 0, 255}, scene.pixel(36, 4), "all of it was drawn")

		scene.batch.Flush()
		assert.Equal(t, BatchStats{}, scene.batch.TakeStats(), "there is nothing left to send")

		scene.batch.SetDeferred(false)
		scene.batch.Begin()
		scene.batch.FillRect(0, 16, 8, 8, greenColor)
		scene.batch.End()
		assert.Equal(t, 1, scene.batch.TakeStats().Flushes, "a batch that is not deferred sends at End")
	})
}

// What is held is sent, with what it was drawn with, before something about how it is drawn
// changes, so that draws come out as they would have if each were sent as it was made.
func TestAChangeOfHowToDrawSendsWhatIsHeldFirst(t *testing.T) {
	other := image.NewRGBA(image.Rect(0, 0, 1, 1))

	for name, test := range map[string]struct {
		change  func(scene *glScene)
		flushes int
	}{
		"a texture": {func(scene *glScene) {
			scene.batch.Begin()
			scene.batch.Draw(uploadTexture(other), 0, 8, 8, 8)
			scene.batch.End()
		}, 1},
		// Sent when the blend changes, and what is drawn with it is sent at End, which puts the
		// default back
		"a blend mode": {func(scene *glScene) {
			scene.batch.Begin()
			scene.batch.SetBlendMode(BlendAdditive)
			scene.batch.FillRect(0, 8, 8, 8, greenColor)
			scene.batch.End()
		}, 2},
		"a view matrix": {func(scene *glScene) {
			scene.batch.SetViewMatrix(math.IdentityMatrix.Translate(0, 8))
			scene.batch.Begin()
			scene.batch.FillRect(0, 0, 8, 8, greenColor)
			scene.batch.End()
		}, 1},
	} {
		t.Run(name, func(t *testing.T) {
			withGL(t, func(scene *glScene) {
				scene.batch.SetDeferred(true)
				scene.batch.TakeStats()

				scene.batch.Begin()
				scene.batch.FillRect(0, 0, 8, 8, redColor)
				scene.batch.End()
				assert.Equal(t, 0, scene.batch.TakeStats().Flushes)

				test.change(scene)
				assert.Equal(t, test.flushes, scene.batch.TakeStats().Flushes, "the first draw was sent when the second asked to be drawn differently")

				scene.batch.Flush()
				scene.batch.SetViewMatrix(math.IdentityMatrix)
				assert.Equal(t, [4]uint8{255, 0, 0, 255}, scene.pixel(4, 4), "the first was drawn as it was made, and not as the change would have it")
			})
		})
	}
}

// Held draws go to the window, or the target, that they were made for.
func TestAChangeOfTargetSendsWhatIsHeldToTheOneItWasDrawnFor(t *testing.T) {
	withGL(t, func(scene *glScene) {
		target, err := NewTarget(glWidth, glHeight, TargetRGBA8)
		if !assert.NoError(t, err) {
			return
		}
		defer target.Delete()

		scene.batch.SetDeferred(true)

		scene.batch.Begin()
		scene.batch.FillRect(0, 0, 8, 8, redColor)
		scene.batch.End()

		scene.targets.Push(target)
		assert.Equal(t, [4]uint8{0, 0, 0, 0}, scene.pixelOfCurrent(glWidth, glHeight, 4, 4), "nothing was drawn into the target")
		scene.targets.Pop()

		assert.Equal(t, [4]uint8{255, 0, 0, 255}, scene.pixel(4, 4), "it went to the window it was drawn for")
	})
}

// What a stretch of drawing does with another shader or blend is sent when it ends, with
// them, and does not reach the stretch that follows.
func TestWhatIsDrawnWithAnotherShaderIsSentBeforeTheNextStretchBegins(t *testing.T) {
	withGL(t, func(scene *glScene) {
		other, err := NewShader(vertexShaderSource, tintFragmentShader)
		if !assert.NoError(t, err) {
			return
		}
		defer other.Delete()
		other.SetFloat("u_strength", 1)
		other.SetColor("u_tint", blueColor)

		scene.batch.SetDeferred(true)
		scene.batch.TakeStats()

		scene.batch.Begin()
		scene.batch.SetShader(other)
		scene.batch.FillRect(0, 0, 8, 8, redColor)
		scene.batch.End()
		assert.Equal(t, 1, scene.batch.TakeStats().Flushes, "sent at End, with the shader it was drawn with")

		scene.batch.Begin()
		scene.batch.FillRect(8, 0, 8, 8, redColor)
		scene.batch.End()
		scene.batch.Flush()

		assert.Equal(t, [4]uint8{0, 0, 255, 255}, scene.pixel(4, 4), "tinted")
		assert.Equal(t, [4]uint8{255, 0, 0, 255}, scene.pixel(12, 4), "and the next is not")
	})
}

// The indices of a rectangle draw the same two triangles that were once written out as six
// vertices: its first, second, and fourth corner, and its second, third, and fourth, so that
// together they cover it and share its diagonal.
func TestQuadIndicesDrawEachRectangleAsTwoTriangles(t *testing.T) {
	indices := quadIndices(3)

	assert.Equal(t, []uint16{
		0, 1, 3, 1, 2, 3,
		4, 5, 7, 5, 6, 7,
		8, 9, 11, 9, 10, 11,
	}, indices)

	assert.Equal(t, int(SpriteBatchSize*numIndicesPerRect), len(quadIndices(SpriteBatchSize)))
	assert.Less(t, int(SpriteBatchSize*numVerticesPerRect), 1<<16, "a full buffer is indexed by 16 bits")
}

// A color is held as four bytes: from zero to one in 256 steps, to the nearest, and a value
// outside of that is as near as the range gets.
func TestAColorIsHeldAsBytesToTheNearestAndWithinTheRange(t *testing.T) {
	for value, want := range map[float32]uint8{
		0: 0, 1: 255, 0.5: 128, 0.2: 51, 0.3: 77, 0.004: 1, 0.0019: 0,
		-0.5: 0, 3: 255, 18: 255,
	} {
		assert.Equal(t, want, colorByte(value), "%v", value)
	}

	sb := newDrawingBatch()
	sb.SetWhite(NewTexture(1, 1, 1)) // there is no GL here to make one
	sb.FillRect(0, 0, 1, 1, Color{R: 2, G: -1, B: 0.5, A: 1})

	v := sb.vertices[0]
	assert.Equal(t, [4]uint8{255, 0, 128, 255}, [4]uint8{uint8(v.color), uint8(v.color >> 8), uint8(v.color >> 16), uint8(v.color >> 24)}, "red first")
	assert.Equal(t, int32(24), int32(vertexSize), "a corner is 24 bytes where it was 36")
}
