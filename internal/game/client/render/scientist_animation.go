package render

import (
	"slices"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/world"
)

const (
	minStartAnimationSpeed    = world.StandingSpeed // Minimum speed to start animation
	minContinueAnimationSpeed = 0.1                 // Minimum speed to continue animation
	runThreshold              = 0.35                // Speed threshold to switch to run animation
	frameInterval             = 0.02                // How much distance to travel before next frame
	transitionMs              = 100                 // How long each frame of a transition between poses is shown
	timeUntilIdleAnimation    = 3
	idleAnimationRepeats      = 3

	// The size in pixels of each image of the fall: a body wide and two long
	fallFrameWidth  = 64
	fallFrameHeight = 128
)

// scientistSprites are the frames that every scientist is drawn from.
type scientistSprites struct {
	heads    []rendering.Texture // the head from above, then tipping back until it is face up
	walk     []rendering.Texture // frames 3 and 7 are the two standing poses
	run      []rendering.Texture // ten frames covering the same stride as the eight of walk
	interact []rendering.Texture
	idle     []rendering.Texture
	death    []rendering.Texture
}

func loadScientistSprites(loader *rendering.TextureLoader) *scientistSprites {
	return &scientistSprites{
		heads:    loader.LoadFrames("character/headspack/head_1/head_1_%d", 4, 64, 64),
		walk:     loader.LoadFrames("character/scientist_1/walk_1/sci_walk_1_%d", 8, 64, 64),
		run:      loader.LoadFrames("character/scientist_1/run_1/sci_run_1_%d", 10, 64, 64),
		interact: loader.LoadFrames("character/scientist_1/interact_1/sci_interact_1_%d", 3, 64, 64),
		idle:     loader.LoadFrames("character/scientist_1/idle_2/sci_idle_2_%d", 8, 64, 64),
		death:    loader.LoadFrames("character/scientist_1/die_1/sci_fall_1_%d", 6, fallFrameWidth, fallFrameHeight),
	}
}

// head is the head of a scientist on its feet, seen from above.
func (s *scientistSprites) head() rendering.Texture {
	return s.heads[0]
}

// fallenHead returns the head that goes with a frame of the fall, and how far the center of
// the head is from the center of that frame, in pixels of the image. The frames of the fall
// have no head in them, and the neck moves from the bottom of the image to the top of it as
// the body goes down, so each frame has a place of its own.
func (s *scientistSprites) fallenHead(frame rendering.Texture) (rendering.Texture, math.Vector, bool) {
	// Which head, and where its center is in the 64 by 128 image of the body
	placements := [...]struct {
		head int
		x, y float32
	}{
		{0, 32, 96},
		{1, 32, 85},
		{1, 33, 70},
		{2, 32, 40},
		{3, 31, 13},
		{3, 30, 10},
	}

	i := slices.IndexFunc(s.death, frame.Equals)
	if i < 0 || i >= len(placements) {
		return rendering.Texture{}, math.Vector{}, false
	}

	p := placements[i]
	return s.heads[p.head], math.Vector{p.x - fallFrameWidth/2, p.y - fallFrameHeight/2}, true
}

// standing is the frame of a scientist standing still.
func (s *scientistSprites) standing() rendering.Texture {
	return s.walk[2]
}

// isInteracting returns true if a frame is one of those of a scientist reaching for something.
func (s *scientistSprites) isInteracting(frame rendering.Texture) bool {
	return slices.ContainsFunc(s.interact, frame.Equals)
}

// scientistAnimation chooses the frame that one scientist's body is drawn with from how fast
// it is moving and what it is doing. It knows nothing of where the scientist is or how it is
// drawn, so it can be driven without a window.
type scientistAnimation struct {
	sprites          *scientistSprites
	lastFrame        rendering.Texture
	queue            *rendering.FrameQueue
	distanceTraveled float32
	wasMoving        bool
	died             bool
	idleTimer        int64
	idleRepeats      int
}

func newScientistAnimation(sprites *scientistSprites) *scientistAnimation {
	return &scientistAnimation{
		sprites:   sprites,
		lastFrame: sprites.standing(),
		queue:     rendering.NewFrameQueue(transitionMs),
	}
}

// deathFrame returns the frame of a scientist that has died: it falls once and stays down.
func (a *scientistAnimation) deathFrame(elapsedMs int64) rendering.Texture {
	if !a.died && a.queue.Empty() {
		a.died = true
		a.queue.Load(a.sprites.death)
	}

	if frame, ok := a.queue.Next(elapsedMs); ok {
		a.lastFrame = frame
	}

	return a.lastFrame
}

// bodyFrame returns the frame of a living scientist moving at the given speed.
func (a *scientistAnimation) bodyFrame(speed float32, interacting bool, elapsedMs int64) rendering.Texture {
	if a.canWalk(speed) {
		// Animate movement
		a.idleTimer = 0
		a.idleRepeats = 0
		a.wasMoving = true
		a.queue.Reset()
		a.lastFrame = a.movingFrame(speed, elapsedMs)
		return a.lastFrame
	}

	if a.wasMoving {
		// Transition to idle animation
		a.idleTimer = 0
		a.idleRepeats = 0
		a.wasMoving = false
		a.queue.Load(a.pathToStanding())
	}

	if interacting {
		// Poke animation
		a.idleTimer = 0
		a.idleRepeats = 0
		a.queue.Load(a.sprites.interact)
	}

	a.idleTimer += elapsedMs
	if a.queue.Empty() && a.idleTimer > timeUntilIdleAnimation*1000 {
		if a.idleRepeats < idleAnimationRepeats {
			a.idleRepeats++
			a.queue.Load(a.sprites.idle)
		} else {
			a.idleTimer = 0
			a.idleRepeats = 0
		}
	}

	if a.queue.Empty() {
		a.lastFrame = a.sprites.standing()
	}

	if frame, ok := a.queue.Next(elapsedMs); ok {
		a.lastFrame = frame
	}

	return a.lastFrame
}

func (a *scientistAnimation) canWalk(speed float32) bool {
	// Continuing movement
	if a.wasMoving && speed >= minContinueAnimationSpeed {
		return true
	}

	// Starting movement
	if !a.wasMoving && speed >= minStartAnimationSpeed {
		// Do not animate if we're animating the transition to idle
		return a.queue.Empty()
	}

	// Velocity decaying toward zero
	return false
}

func (a *scientistAnimation) movingFrame(speed float32, elapsedMs int64) rendering.Texture {
	a.distanceTraveled += speed * float32(elapsedMs) / 1000.0
	progress := int(a.distanceTraveled / frameInterval)

	if speed >= runThreshold {
		return a.sprites.run[progress%len(a.sprites.run)]
	}

	return a.sprites.walk[progress%len(a.sprites.walk)]
}

// pathToStanding returns the walking frames that take a scientist from the stride it stopped
// in to the nearer of the two standing poses.
func (a *scientistAnimation) pathToStanding() []rendering.Texture {
	walk := a.sprites.walk

	switch int(a.distanceTraveled/frameInterval) % len(walk) {
	case 0:
		// [0 ->] 1 -> 2
		return walk[1:3]
	case 1, 3:
		// [1,3 -> ] 2
		return walk[2:3]
	case 4:
		// [4 ->] 5 -> 6
		return walk[5:7]
	case 5, 7:
		// [5,7 ->] 6
		return walk[6:7]
	}

	// Empty path; already at idle position
	return nil
}
