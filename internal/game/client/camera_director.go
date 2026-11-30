package client

import (
	"math/rand"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/window/camera"
)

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
}

func NewCameraDirector(camera *camera.Camera) *CameraDirector {
	return &CameraDirector{Camera: camera}
}

func (d *CameraDirector) LookAt(x, y float32, timeMs int64) {
	center := d.Camera.Bounds().Center()
	d.startX = center.X
	d.startY = center.Y

	d.targetX = x
	d.targetY = y

	d.time = timeMs
	d.totalTime = timeMs
}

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

	if d.currentMagnitude > 0 {
		min := float32(+3*elapsedMs) * d.currentMagnitude / d.startingMagnitude
		max := float32(-3*elapsedMs) * d.currentMagnitude / d.startingMagnitude

		d.currentMagnitude -= float32(elapsedMs)
		d.Camera.Translate(jitter(min, max), jitter(min, max))
	}
}

// jitter draws from the shared random source. A camera shake is not part of the world, which
// may not use it (docs/layering.md, "Determinism").
func jitter(min, max float32) float32 {
	return min + rand.Float32()*(max-min)
}

func ease(min, max, percent float32) float32 {
	return (1-math.Pow32(1-percent, 3))*(max-min) + min
}
