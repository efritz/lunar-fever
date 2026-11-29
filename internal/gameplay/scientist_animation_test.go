package gameplay

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/engine/rendering"
	"github.com/stretchr/testify/assert"
)

// testScientistSprites returns sprites whose frames can be told apart without loading any
// textures: each has an id of its own.
func testScientistSprites() *scientistSprites {
	next := uint32(0)
	frames := func(n int) []rendering.Texture {
		var frames []rendering.Texture
		for i := 0; i < n; i++ {
			next++
			frames = append(frames, rendering.Texture{ID: next})
		}

		return frames
	}

	return &scientistSprites{
		head:     frames(1)[0],
		walk:     frames(8),
		run:      frames(10),
		interact: frames(3),
		idle:     frames(8),
		death:    frames(6),
	}
}

func TestScientistAnimationStandsStill(t *testing.T) {
	sprites := testScientistSprites()
	a := newScientistAnimation(sprites)

	assert.Equal(t, sprites.standing(), a.bodyFrame(0, false, 8))
	assert.Equal(t, sprites.standing(), a.bodyFrame(minStartAnimationSpeed/2, false, 8), "too slow to start walking")
}

func TestScientistAnimationWalksAndRuns(t *testing.T) {
	sprites := testScientistSprites()
	a := newScientistAnimation(sprites)

	// A stride frame lasts frameInterval of distance, so each second at this speed is ten frames
	seen := map[uint32]bool{}
	for i := 0; i < 125; i++ {
		seen[a.bodyFrame(0.2, false, 8).ID] = true
	}
	for _, frame := range sprites.walk {
		assert.True(t, seen[frame.ID], "walk frame %d is shown", frame.ID)
	}
	for _, frame := range sprites.run {
		assert.False(t, seen[frame.ID], "run frame %d is not shown while walking", frame.ID)
	}

	frame := a.bodyFrame(runThreshold, false, 8)
	assert.Contains(t, sprites.run, frame)
}

func TestScientistAnimationSettlesIntoStanding(t *testing.T) {
	sprites := testScientistSprites()
	a := newScientistAnimation(sprites)

	a.bodyFrame(0.2, false, 8)
	for i := 0; i < 100; i++ {
		a.bodyFrame(0, false, 8)
	}

	frame := a.bodyFrame(0, false, 8)
	assert.True(t, frame.Equals(sprites.walk[2]) || frame.Equals(sprites.walk[6]), "ends on a standing pose")
}

func TestScientistAnimationInteracts(t *testing.T) {
	sprites := testScientistSprites()
	a := newScientistAnimation(sprites)

	frame := a.bodyFrame(0, true, 8)
	assert.True(t, sprites.isInteracting(frame))
	assert.False(t, sprites.isInteracting(sprites.standing()))
}

func TestScientistAnimationDies(t *testing.T) {
	sprites := testScientistSprites()
	a := newScientistAnimation(sprites)

	var shown []rendering.Texture
	for i := 0; i < 200; i++ {
		frame := a.deathFrame(8)
		if len(shown) == 0 || !shown[len(shown)-1].Equals(frame) {
			shown = append(shown, frame)
		}
	}

	assert.Equal(t, sprites.death, shown, "it falls once, frame by frame, and stays down")
}
