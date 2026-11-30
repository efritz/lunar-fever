package camera

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	delta = 1e-3

	displayWidth  = 1024
	displayHeight = 576
)

func TestNewCamera(t *testing.T) {
	c := NewCamera(displayWidth, displayHeight)
	require.NotNil(t, c)

	x1, y1, x2, y2 := c.Bounds().Min.X, c.Bounds().Min.Y, c.Bounds().Max.X, c.Bounds().Max.Y
	assert.InDelta(t, 0, x1, delta)
	assert.InDelta(t, 0, y1, delta)
	assert.InDelta(t, displayWidth, x2, delta)
	assert.InDelta(t, displayHeight, y2, delta)
}

func TestTranslate(t *testing.T) {
	c := NewCamera(displayWidth, displayHeight)
	c.Translate(10, -20)
	c.Translate(5, 5)

	// Translating the camera moves the world, so the visible bounds move the other way.
	x1, y1, x2, y2 := c.Bounds().Min.X, c.Bounds().Min.Y, c.Bounds().Max.X, c.Bounds().Max.Y
	assert.InDelta(t, -15, x1, delta)
	assert.InDelta(t, 15, y1, delta)
	assert.InDelta(t, displayWidth-15, x2, delta)
	assert.InDelta(t, displayHeight+15, y2, delta)
}

func TestLookAt(t *testing.T) {
	testCases := []struct {
		name string
		x, y float32
		zoom float32
	}{
		{name: "origin", x: 0, y: 0},
		{name: "positive", x: 1000, y: 2000},
		{name: "negative", x: -300, y: -40},
		{name: "zoomed in", x: 640, y: 320, zoom: 0.25},
		{name: "zoomed out", x: 640, y: 320, zoom: -0.5},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			c := NewCamera(displayWidth, displayHeight)
			c.Translate(123, 456) // LookAt overrides any previous position
			c.Zoom(tc.zoom)
			c.LookAt(tc.x, tc.y)

			x1, y1, x2, y2 := c.Bounds().Min.X, c.Bounds().Min.Y, c.Bounds().Max.X, c.Bounds().Max.Y
			assert.InDelta(t, tc.x, (x1+x2)/2, delta)
			assert.InDelta(t, tc.y, (y1+y2)/2, delta)
			assert.InDelta(t, tc.x, c.Unproject(math.Vector{X: displayWidth / 2, Y: displayHeight / 2}).X, delta)
			assert.InDelta(t, tc.y, c.Unproject(math.Vector{X: displayWidth / 2, Y: displayHeight / 2}).Y, delta)
		})
	}
}

func TestZoomClamps(t *testing.T) {
	testCases := []struct {
		name     string
		steps    []float32
		expected float32
	}{
		{name: "none", steps: nil, expected: 1},
		{name: "in", steps: []float32{0.1}, expected: 1.1},
		{name: "out", steps: []float32{-0.5}, expected: 0.5},
		{name: "max", steps: []float32{1}, expected: 1.25},
		{name: "min", steps: []float32{-5}, expected: 0.25},
		{name: "back from max", steps: []float32{1, -0.25}, expected: 1},
		{name: "back from min", steps: []float32{-5, 0.25}, expected: 0.5},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			c := NewCamera(displayWidth, displayHeight)
			for _, s := range tc.steps {
				c.Zoom(s)
			}

			assert.InDelta(t, tc.expected, c.z, delta)
		})
	}
}

func TestBoundsZoomed(t *testing.T) {
	c := NewCamera(displayWidth, displayHeight)
	c.Zoom(-0.5) // z = 0.5: twice as much world visible, centered on the same point

	x1, y1, x2, y2 := c.Bounds().Min.X, c.Bounds().Min.Y, c.Bounds().Max.X, c.Bounds().Max.Y
	assert.InDelta(t, -displayWidth/2, x1, delta)
	assert.InDelta(t, -displayHeight/2, y1, delta)
	assert.InDelta(t, displayWidth*1.5, x2, delta)
	assert.InDelta(t, displayHeight*1.5, y2, delta)
}

func TestUnprojectMatchesBounds(t *testing.T) {
	for _, zoom := range []float32{-0.75, -0.3, 0, 0.2} {
		c := NewCamera(displayWidth, displayHeight)
		c.Translate(-200, 75)
		c.Zoom(zoom)

		x1, y1, x2, y2 := c.Bounds().Min.X, c.Bounds().Min.Y, c.Bounds().Max.X, c.Bounds().Max.Y
		assert.InDelta(t, x1, c.Unproject(math.Vector{}).X, delta)
		assert.InDelta(t, y1, c.Unproject(math.Vector{}).Y, delta)
		assert.InDelta(t, x2, c.Unproject(math.Vector{X: displayWidth, Y: displayHeight}).X, delta)
		assert.InDelta(t, y2, c.Unproject(math.Vector{X: displayWidth, Y: displayHeight}).Y, delta)
	}
}

func TestViewMatrixInvertsUnproject(t *testing.T) {
	testCases := []struct {
		name   string
		tx, ty float32
		zoom   float32
	}{
		{name: "identity"},
		{name: "translated", tx: 100, ty: -50},
		{name: "zoomed", zoom: 0.2},
		{name: "translated and zoomed", tx: -321, ty: 64, zoom: -0.6},
	}

	screenPoints := [][2]float32{{0, 0}, {100, 200}, {displayWidth, displayHeight}, {-30, 700}}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			c := NewCamera(displayWidth, displayHeight)
			c.Translate(tc.tx, tc.ty)
			c.Zoom(tc.zoom)
			m := c.ViewMatrix()

			for _, p := range screenPoints {
				world := c.Unproject(math.Vector{X: p[0], Y: p[1]})
				wx, wy := world.X, world.Y

				// Row-vector convention: translation lives in the last row.
				sx := wx*m.M00 + wy*m.M10 + m.M30
				sy := wx*m.M01 + wy*m.M11 + m.M31
				assert.InDelta(t, p[0], sx, delta)
				assert.InDelta(t, p[1], sy, delta)
			}
		})
	}
}

// An offset shows what a camera translated by as much would show, and leaves the camera
// where it was: taking the offset away, or looking somewhere, forgets it entirely.
func TestSetOffsetDisplacesWhatIsShownAndNotTheCamera(t *testing.T) {
	for _, zoom := range []float32{0, 0.2, -0.6} {
		c := NewCamera(displayWidth, displayHeight)
		c.Translate(-321.3, 64.7)
		c.Zoom(zoom)

		translated := *c
		translated.Translate(13.1, -7.9)

		c.SetOffset(100, 100)
		c.SetOffset(13.1, -7.9)

		screen := math.Vector{X: 100, Y: 200}
		assert.Equal(t, translated.Bounds(), c.Bounds())
		assert.Equal(t, translated.ViewMatrix(), c.ViewMatrix())
		assert.Equal(t, translated.Unproject(screen), c.Unproject(screen))

		// Moving the camera moves it from where it is, not from where the offset shows it.
		c.Translate(5, 5)
		c.SetOffset(0, 0)

		unshaken := NewCamera(displayWidth, displayHeight)
		unshaken.Translate(-321.3, 64.7)
		unshaken.Zoom(zoom)
		unshaken.Translate(5, 5)
		assert.Equal(t, unshaken.Bounds(), c.Bounds(), "nothing of the offset is left")

		c.SetOffset(50, 50)
		c.LookAt(640, 320)
		c.SetOffset(0, 0)
		center := c.Bounds().Center()
		assert.InDelta(t, 640, center.X, delta)
		assert.InDelta(t, 320, center.Y, delta)
	}
}
