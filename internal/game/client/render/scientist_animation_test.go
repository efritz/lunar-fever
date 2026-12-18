package render

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/client/clienttest"
	"github.com/efritz/lunar-fever/internal/game/client/sprites"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/crew"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testScientistSprites returns sprites whose frames can be told apart without loading any
// textures: each has an id of its own.
func testScientistSprites() *scientistSprites {
	next := uint32(0)
	textures := func(n int) []rendering.Texture {
		var textures []rendering.Texture
		for range n {
			next++
			textures = append(textures, rendering.Texture{ID: next})
		}

		return textures
	}

	return newScientistSprites(sprites.Scientist{
		Head:     textures(4),
		Walk:     textures(8),
		Run:      textures(10),
		Interact: textures(3),
		Idle:     textures(8),
		Death:    textures(6),
	})
}

func TestScientistAnimationStandsStill(t *testing.T) {
	sprites := testScientistSprites()
	a := newScientistAnimation(sprites)

	assert.Equal(t, sprites.standing(), a.bodyFrame(0, false, false, 8))
	assert.Equal(t, sprites.standing(), a.bodyFrame(minStartAnimationSpeed/2, false, false, 8), "too slow to start walking")
}

func TestScientistAnimationWalksAndRuns(t *testing.T) {
	sprites := testScientistSprites()
	a := newScientistAnimation(sprites)

	// A stride frame lasts frameInterval of distance, so each second at this speed is ten frames
	seen := map[uint32]bool{}
	for range 125 {
		seen[a.bodyFrame(0.2, false, false, 8).texture.ID] = true
	}
	for _, frame := range sprites.walk {
		assert.True(t, seen[frame.texture.ID], "walk frame %d is shown", frame.texture.ID)
	}
	for _, frame := range sprites.run {
		assert.False(t, seen[frame.texture.ID], "run frame %d is not shown while walking", frame.texture.ID)
	}

	frame := a.bodyFrame(runThreshold, false, false, 8)
	assert.Contains(t, sprites.run, frame)
}

func TestScientistAnimationSettlesIntoStanding(t *testing.T) {
	sprites := testScientistSprites()
	a := newScientistAnimation(sprites)

	a.bodyFrame(0.2, false, false, 8)
	for range 100 {
		a.bodyFrame(0, false, false, 8)
	}

	frame := a.bodyFrame(0, false, false, 8)
	assert.True(t, frame == sprites.walk[2] || frame == sprites.walk[6], "ends on a standing pose")
}

func TestScientistAnimationInteracts(t *testing.T) {
	sprites := testScientistSprites()
	a := newScientistAnimation(sprites)

	frame := a.bodyFrame(0, true, false, 8)
	assert.True(t, frame.isInteracting())
	assert.False(t, sprites.standing().isInteracting())
}

func TestScientistAnimationDies(t *testing.T) {
	sprites := testScientistSprites()
	a := newScientistAnimation(sprites)

	var shown []frame
	for range 200 {
		frame := a.deathFrame(8)
		if len(shown) == 0 || shown[len(shown)-1] != frame {
			shown = append(shown, frame)
		}
	}

	assert.Equal(t, sprites.death, shown, "it falls once, frame by frame, and stays down")
}

// A scientist that is short of air and standing goes through the idle animation at once and over and
// over, where one at rest waits three seconds for it, and it walks when it walks.
func TestAGaspingScientistGoesThroughTheIdleAnimationAtOnceAndOverAgain(t *testing.T) {
	sprites := testScientistSprites()

	calm := newScientistAnimation(sprites)
	for range 100 {
		assert.Equal(t, sprites.standing(), calm.bodyFrame(0, false, false, 8), "at rest it stands for seconds")
	}

	a := newScientistAnimation(sprites)
	seen := map[pose]bool{}
	var idleFrames int
	for range 400 {
		frame := a.bodyFrame(0, false, true, 8)
		seen[frame.pose] = true
		if frame.pose == poseIdle {
			idleFrames++
		}
	}

	assert.True(t, seen[poseIdle], "it plays the idle frames within the first 3 seconds")
	assert.Greater(t, idleFrames, 2*len(sprites.idle)*int(transitionMs/8), "and goes on, for more than the idle animation twice")

	// Walking comes before it
	assert.Equal(t, poseWalk, a.bodyFrame(0.2, false, true, 8).pose)
	for range 20 {
		a.bodyFrame(0.2, false, true, 8)
	}
	assert.Equal(t, poseWalk, a.bodyFrame(0.2, false, true, 8).pose)

	// And it stands again when it can breathe, once the animation that is playing is out (and before
	// the wait for the idle one is over)
	for range 200 {
		a.bodyFrame(0, false, false, 8)
	}
	assert.Equal(t, sprites.standing(), a.bodyFrame(0, false, false, 8))
}

// A scientist that dies in the middle of an idle or interact animation, or on the way to a standing
// pose, falls from the first frame it is drawn fallen in: no frame of the living is drawn over a
// fallen body, since none has a head for it.
func TestScientistAnimationDiesInTheMiddleOfAnotherAnimation(t *testing.T) {
	sprites := testScientistSprites()

	for name, begin := range map[string]func(a *scientistAnimation){
		"interacting": func(a *scientistAnimation) { a.bodyFrame(0, true, false, 8) },
		"idle": func(a *scientistAnimation) {
			for range 1000 {
				a.bodyFrame(0, false, false, 8)
			}
		},
		"stopping": func(a *scientistAnimation) {
			a.bodyFrame(0.2, false, false, 8)
			a.bodyFrame(0, false, false, 8)
		},
	} {
		t.Run(name, func(t *testing.T) {
			a := newScientistAnimation(sprites)
			begin(a)

			var shown []frame
			for range 200 {
				frame := a.deathFrame(8)
				assert.Equal(t, poseDeath, frame.pose, "every frame drawn over the fallen body is of the fall")

				if _, _, ok := sprites.fallenHead(frame); !ok {
					assert.Fail(t, "a frame of the fall has a head")
				}

				if len(shown) == 0 || shown[len(shown)-1] != frame {
					shown = append(shown, frame)
				}
			}

			assert.Equal(t, sprites.death, shown, "it falls once, frame by frame, and stays down")
		})
	}
}

// A scientist that gets up after a fall stands, and does not go on falling.
func TestScientistAnimationStandsAgainAfterAFall(t *testing.T) {
	sprites := testScientistSprites()
	a := newScientistAnimation(sprites)

	for range 100 {
		a.deathFrame(8)
	}

	assert.Equal(t, sprites.standing(), a.bodyFrame(0, false, false, 8))
}

// A frame says what it is, so that nothing looks for it in the lists of frames: what pose it
// is of and where it is in it.
func TestFramesKnowTheirPoseAndPlace(t *testing.T) {
	sprites := testScientistSprites()

	for p, frames := range map[pose][]frame{
		poseWalk: sprites.walk, poseRun: sprites.run, poseInteract: sprites.interact,
		poseIdle: sprites.idle, poseDeath: sprites.death,
	} {
		for i, f := range frames {
			assert.Equal(t, p, f.pose)
			assert.Equal(t, i, f.index)
		}
	}
}

func TestScientistSpritesFallenHead(t *testing.T) {
	sprites := testScientistSprites()

	var heads []rendering.Texture
	for i, frame := range sprites.death {
		head, offset, ok := sprites.fallenHead(frame)
		assert.True(t, ok, "frame %d of the fall has a head", i)
		heads = append(heads, head)

		if i > 0 {
			_, last, _ := sprites.fallenHead(sprites.death[i-1])
			assert.Less(t, offset.Y, last.Y, "the head moves up the image on frame %d", i)
		}
	}

	assert.True(t, heads[0].Equals(sprites.head()), "it starts as the head of a standing scientist")
	assert.True(t, heads[len(heads)-1].Equals(sprites.heads[len(sprites.heads)-1]), "it ends face up")

	_, _, ok := sprites.fallenHead(sprites.standing())
	assert.False(t, ok, "a frame that is not of the fall has no fallen head")
}

// A scientist keeps one animation for as long as it is there, found by its id in a slice that
// grows to hold it, and gives it up when it is removed.
func TestAScientistKeepsItsAnimationUntilItIsRemoved(t *testing.T) {
	s := &scientistRenderSystem{sprites: testScientistSprites()}

	first, other := entity.Entity{ID: 3}, entity.Entity{ID: 40}

	a := s.animation(first)
	assert.NotNil(t, a)
	assert.Same(t, a, s.animation(first), "the same animation each time")
	assert.NotSame(t, a, s.animation(other), "and one of its own for another")

	s.onEntityRemoved(entity.RemovedEvent{Entity: first})
	assert.NotSame(t, a, s.animation(first), "a removed entity starts again")

	assert.NotPanics(t, func() { s.onEntityRemoved(entity.RemovedEvent{Entity: entity.Entity{ID: 9999}}) }, "one that was never drawn is nothing to forget")
}

// The scientists that are not drawn are those at the wheel of a rover, as world.Driving says.
func TestTheDriversOfRoversAreTheScientistsThatAreNotSeen(t *testing.T) {
	ctx, player := clienttest.GameContext(t)
	rover := world.CreateRover(ctx.World, math.Vector{X: 100, Y: 100})
	s := &scientistRenderSystem{GameContext: ctx}

	s.findDrivers()
	assert.Empty(t, s.drivers)

	require.True(t, world.EnterRover(ctx.World, player, rover))
	s.findDrivers()
	assert.Equal(t, []entity.Entity{player}, s.drivers)

	_, driving := world.Driving(ctx.World, player)
	assert.True(t, driving, "which is who world.Driving says")
}

func TestAHandlerIsDrawnInItsRolesColorWhetherOrNotItIsInfected(t *testing.T) {
	assert.Equal(t, rendering.White, tintOf(world.RoleScientist, false), "the scientist's is none")
	assert.Equal(t, infectedTint, tintOf(world.RoleScientist, true))

	handler := tintOf(world.RoleFreightHandler, false)
	assert.NotEqual(t, rendering.White, handler)
	assert.Greater(t, handler.R, handler.B, "warm")

	infected := tintOf(world.RoleFreightHandler, true)
	assert.NotEqual(t, infectedTint, infected, "an infected handler is not an infected scientist")
	assert.NotEqual(t, handler, infected, "nor an uninfected handler")
	assert.Greater(t, infected.G, infected.R, "and is still green")
}

func TestAHeadIsDrawnInItsHairAndTheBodyKeepsTheRole(t *testing.T) {
	red := crew.Color{R: 168, G: 62, B: 34}

	head := headTintOf(&red, world.RoleFreightHandler, false)
	assert.InDelta(t, 168.0/255, head.R, 0.001)
	assert.InDelta(t, 62.0/255, head.G, 0.001)
	assert.NotEqual(t, tintOf(world.RoleFreightHandler, false), head, "the head is not the role's")

	// Infection draws it toward green, as it does the body, and the hair is seen still
	infected := headTintOf(&red, world.RoleFreightHandler, true)
	assert.Greater(t, infected.G, infected.R, "green")
	assert.NotEqual(t, headTintOf(&crew.Color{R: 28, G: 22, B: 20}, world.RoleFreightHandler, true), infected, "and the colors of hair are told apart")

	// A scientist with no identity is drawn as it is today
	assert.Equal(t, tintOf(world.RoleFreightHandler, false), headTintOf(nil, world.RoleFreightHandler, false))
	assert.Equal(t, tintOf(world.RoleScientist, true), headTintOf(nil, world.RoleScientist, true))
}
