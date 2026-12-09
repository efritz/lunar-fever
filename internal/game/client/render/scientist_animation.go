package render

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/client/sprites"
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

// pose is what a frame of a scientist shows it doing.
type pose uint8

const (
	poseWalk pose = iota
	poseRun
	poseInteract
	poseIdle
	poseDeath
)

// frame is a texture of a scientist and what is known of it, so that what has to be told of a
// frame is read from it and not looked for in the lists of frames on every draw: which pose it
// is of, and where it is in that pose.
type frame struct {
	texture rendering.Texture
	pose    pose
	index   int
}

// scientistSprites are the frames that every scientist is drawn from.
type scientistSprites struct {
	heads    []rendering.Texture // the head from above, then tipping back until it is face up
	walk     []frame             // frames 3 and 7 are the two standing poses
	run      []frame             // ten frames covering the same stride as the eight of walk
	interact []frame
	idle     []frame
	death    []frame
}

// newScientistSprites makes the frames of the sprites of a scientist.
func newScientistSprites(s sprites.Scientist) *scientistSprites {
	frames := func(p pose, textures []rendering.Texture) []frame {
		frames := make([]frame, len(textures))
		for i, texture := range textures {
			frames[i] = frame{texture: texture, pose: p, index: i}
		}

		return frames
	}

	return &scientistSprites{
		heads:    s.Head,
		walk:     frames(poseWalk, s.Walk),
		run:      frames(poseRun, s.Run),
		interact: frames(poseInteract, s.Interact),
		idle:     frames(poseIdle, s.Idle),
		death:    frames(poseDeath, s.Death),
	}
}

// head is the head of a scientist on its feet, seen from above.
func (s *scientistSprites) head() rendering.Texture {
	return s.heads[0]
}

// fallenHeads is, for each frame of the fall, which head goes with it and where its center is
// in the 64 by 128 image of the body. The frames of the fall have no head in them, and the neck
// moves from the bottom of the image to the top of it as the body goes down, so each frame has
// a place of its own.
var fallenHeads = [...]struct {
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

// fallenHead returns the head that goes with a frame of the fall, and how far the center of the
// head is from the center of that frame, in pixels of the image. A frame that is not of the
// fall has none.
func (s *scientistSprites) fallenHead(f frame) (rendering.Texture, math.Vector, bool) {
	if f.pose != poseDeath || f.index >= len(fallenHeads) {
		return rendering.Texture{}, math.Vector{}, false
	}

	p := fallenHeads[f.index]
	return s.heads[p.head], math.Vector{p.x - fallFrameWidth/2, p.y - fallFrameHeight/2}, true
}

// standing is the frame of a scientist standing still.
func (s *scientistSprites) standing() frame {
	return s.walk[2]
}

// isInteracting returns true if a frame is one of those of a scientist reaching for something.
func (f frame) isInteracting() bool {
	return f.pose == poseInteract
}

// scientistAnimation chooses the frame that one scientist's body is drawn with from how fast
// it is moving and what it is doing. It knows nothing of where the scientist is or how it is
// drawn, so it can be driven without a window.
type scientistAnimation struct {
	sprites          *scientistSprites
	lastFrame        frame
	queue            *rendering.FrameQueue[frame]
	distanceTraveled float32
	wasMoving        bool
	died             bool
	gasping          bool // the queue is the idle animation of a scientist short of air, which walking breaks off
	idleTimer        int64
	idleRepeats      int
}

func newScientistAnimation(sprites *scientistSprites) *scientistAnimation {
	return &scientistAnimation{
		sprites:   sprites,
		lastFrame: sprites.standing(),
		queue:     rendering.NewFrameQueue[frame](transitionMs),
	}
}

// deathFrame returns the frame of a scientist that has died: it falls once and stays down. The
// fall begins with the update that the scientist is found fallen in, whatever frames were queued
// before: a body that dies in the middle of an idle or interact animation would otherwise go on
// with those, which have no head to put over the fallen body, until they ran out.
func (a *scientistAnimation) deathFrame(elapsedMs int64) frame {
	if !a.died {
		a.died = true
		a.queue.Reset()
		a.queue.Load(a.sprites.death)
	}

	if frame, ok := a.queue.Next(elapsedMs); ok {
		a.lastFrame = frame
	}

	return a.lastFrame
}

// bodyFrame returns the frame of a living scientist moving at the given speed. A scientist that is
// short of air (gasping) and is standing goes through the idle animation over and over, with no
// wait for it: it is a placeholder for a pose of its own.
func (a *scientistAnimation) bodyFrame(speed float32, interacting, gasping bool, elapsedMs int64) frame {
	// A scientist that is up again after a fall (the simulator revives one) stands
	if a.died {
		a.died = false
		a.queue.Reset()
		a.lastFrame = a.sprites.standing()
	}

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

	a.gasping = gasping
	if gasping {
		a.idleTimer = 0
		a.idleRepeats = 0

		if a.queue.Empty() {
			a.queue.Load(a.sprites.idle)
		}
	} else {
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
		// Do not animate if we're animating the transition to idle, but a scientist that is
		// gasping goes on at once
		return a.queue.Empty() || a.gasping
	}

	// Velocity decaying toward zero
	return false
}

func (a *scientistAnimation) movingFrame(speed float32, elapsedMs int64) frame {
	a.distanceTraveled += speed * float32(elapsedMs) / 1000.0
	progress := int(a.distanceTraveled / frameInterval)

	if speed >= runThreshold {
		return a.sprites.run[progress%len(a.sprites.run)]
	}

	return a.sprites.walk[progress%len(a.sprites.walk)]
}

// pathToStanding returns the walking frames that take a scientist from the stride it stopped
// in to the nearer of the two standing poses.
func (a *scientistAnimation) pathToStanding() []frame {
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
