package client

import (
	"math/rand"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/window/camera"
)

// shakeAmplitude is how far, in pixels along each axis, the hardest moment of a shake may
// show the world from where the camera is. It falls to nothing as the shake dies away.
const shakeAmplitude = float32(24)

// CameraDirector moves the game's camera on the game's behalf: it eases it to a point, and
// shakes it.
//
// A shake is an offset laid over the camera (camera.SetOffset) and never a move of it. The
// camera goes on being panned and eased beneath a shake as if there were none, and when the
// shake has died away it shows exactly what it would have shown without one.
type CameraDirector struct {
	Camera *camera.Camera

	startX            float32
	startY            float32
	targetX           float32
	targetY           float32
	currentMagnitude  float32
	startingMagnitude float32
	time              int64
	totalTime         int64

	// shakeX and shakeY are the offset the camera was last given.
	shakeX float32
	shakeY float32
}

func NewCameraDirector(camera *camera.Camera) *CameraDirector {
	return &CameraDirector{Camera: camera}
}

// LookAt eases the camera to a point of the world over timeMs, from where it is now.
func (d *CameraDirector) LookAt(x, y float32, timeMs int64) {
	// Translating the camera moves what it shows the other way, so adding the offset to
	// the center of what is shown gives the center of where the camera is beneath a shake.
	center := d.Camera.Bounds().Center()
	d.startX = center.X + d.shakeX
	d.startY = center.Y + d.shakeY

	d.targetX = x
	d.targetY = y

	d.time = timeMs
	d.totalTime = timeMs
}

// AddShake shakes the camera for magnitude milliseconds, hardest at first. A shake under
// way that has longer left is kept in place of it.
func (d *CameraDirector) AddShake(magnitude float32) {
	if magnitude > d.currentMagnitude {
		d.currentMagnitude = magnitude
		d.startingMagnitude = magnitude
	}
}

// Shake returns how hard the camera is shaking, which is zero once a shake has died away.
func (d *CameraDirector) Shake() float32 {
	return d.currentMagnitude
}

func (d *CameraDirector) Process(elapsedMs int64) {
	if d.time > 0 {
		x := ease(d.startX, d.targetX, 1-float32(d.time)/float32(d.totalTime))
		y := ease(d.startY, d.targetY, 1-float32(d.time)/float32(d.totalTime))

		d.time -= elapsedMs
		d.Camera.LookAt(x, y)
	}

	// The offset of this update takes the place of the last one, so offsets do not add up,
	// and the update on which the shake dies sets it to zero.
	d.shakeX, d.shakeY = 0, 0
	if d.currentMagnitude > 0 {
		d.currentMagnitude = max(0, d.currentMagnitude-float32(elapsedMs))

		amplitude := shakeAmplitude * d.currentMagnitude / d.startingMagnitude
		d.shakeX = jitter(-amplitude, amplitude)
		d.shakeY = jitter(-amplitude, amplitude)
	}
	d.Camera.SetOffset(d.shakeX, d.shakeY)
}

// jitter draws from the shared random source. A camera shake is not part of the world, which
// may not use it (docs/reference/layering.md, "Determinism").
func jitter(min, max float32) float32 {
	return min + rand.Float32()*(max-min)
}

func ease(min, max, percent float32) float32 {
	return (1-math.Pow32(1-percent, 3))*(max-min) + min
}
