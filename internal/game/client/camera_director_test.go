package client

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/window/camera"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testStepMs    = 8
	testShakeMs   = 150
	testShakeStep = testShakeMs/testStepMs + 1
)

func newTestDirector() *CameraDirector {
	return NewCameraDirector(camera.NewCamera(constants.DisplayWidth, constants.DisplayHeight))
}

// requireWithinShake fails unless what the shaken camera shows is no further from what the
// still one shows than a shake reaches.
func requireWithinShake(t *testing.T, still, shaken *camera.Camera) {
	t.Helper()

	offset := shaken.Bounds().Min.Sub(still.Bounds().Min)
	require.LessOrEqual(t, math.Abs32(offset.X), shakeAmplitude)
	require.LessOrEqual(t, math.Abs32(offset.Y), shakeAmplitude)
}

func TestShakeLeavesTheCameraWhereItWas(t *testing.T) {
	d := newTestDirector()
	d.Camera.Translate(-312.5, 77.25)
	still := *d.Camera
	before := d.Camera.Bounds()

	d.AddShake(testShakeMs)

	shook := false
	for d.Shake() > 0 {
		d.Process(testStepMs)
		requireWithinShake(t, &still, d.Camera)
		shook = shook || d.Camera.Bounds() != before
	}

	assert.True(t, shook, "the camera shows somewhere else while it shakes")
	assert.Equal(t, before, d.Camera.Bounds(), "the update that ends the shake puts the camera back exactly")

	d.Process(testStepMs)
	assert.Equal(t, before, d.Camera.Bounds())
}

// A shake that is added again while one is under way starts over and still leaves nothing
// behind, however many updates it lasted and however long each was.
func TestShakeLeavesNothingBehindAtAnyUpdateRate(t *testing.T) {
	for _, elapsedMs := range []int64{0, 1, 3, 8, 16, 1000} {
		d := newTestDirector()
		before := d.Camera.Bounds()

		d.AddShake(testShakeMs)
		for range 10 {
			d.Process(elapsedMs)
		}
		d.AddShake(testShakeMs)

		for range 10 * testShakeMs {
			d.Process(elapsedMs)
		}
		d.Process(testShakeMs)

		assert.Zero(t, d.Shake())
		assert.Equal(t, before, d.Camera.Bounds(), "updates of %dms", elapsedMs)
	}
}

// The camera is panned by the keys while it shakes, as the camera controller does it. It
// ends where the same panning alone would have put it.
func TestShakeFollowsACameraThatIsPanned(t *testing.T) {
	d := newTestDirector()
	still := camera.NewCamera(constants.DisplayWidth, constants.DisplayHeight)

	d.AddShake(testShakeMs)
	for range 2 * testShakeStep {
		d.Camera.Translate(testStepMs, -testStepMs/2)
		still.Translate(testStepMs, -testStepMs/2)

		d.Process(testStepMs)
		requireWithinShake(t, still, d.Camera)
	}

	assert.Zero(t, d.Shake())
	assert.Equal(t, still.Bounds(), d.Camera.Bounds())
}

// The camera is eased to a point while it shakes, by a LookAt made before the shake and by
// one made in the middle of it. Each update it is within a shake of where the easing alone
// would have it, and it arrives exactly where the easing alone would.
func TestShakeFollowsACameraThatIsEased(t *testing.T) {
	for _, testCase := range []struct {
		name         string
		lookAtUpdate int
	}{
		{name: "eased before the shake", lookAtUpdate: -1},
		{name: "eased during the shake", lookAtUpdate: 5},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			shaken := newTestDirector()
			still := newTestDirector()

			lookAt := func() {
				shaken.LookAt(2000, -700, 400)
				still.LookAt(2000, -700, 400)
			}

			if testCase.lookAtUpdate < 0 {
				lookAt()
			}
			shaken.AddShake(testShakeMs)

			for update := range 100 {
				if update == testCase.lookAtUpdate {
					require.Greater(t, shaken.Shake(), float32(0), "the camera is looking elsewhere when it is sent")
					lookAt()
				}

				shaken.Process(testStepMs)
				still.Process(testStepMs)
				requireWithinShake(t, still.Camera, shaken.Camera)
			}

			assert.Zero(t, shaken.Shake())

			// An easing that began beneath a shake starts from the center shown less the
			// offset, which is where the camera is to within the rounding of a float.
			want, got := still.Camera.Bounds(), shaken.Camera.Bounds()
			assert.InDelta(t, want.Min.X, got.Min.X, 1e-2)
			assert.InDelta(t, want.Min.Y, got.Min.Y, 1e-2)
			assert.InDelta(t, want.Max.X, got.Max.X, 1e-2)
			assert.InDelta(t, want.Max.Y, got.Max.Y, 1e-2)
		})
	}
}
