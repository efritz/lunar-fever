package render

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/stretchr/testify/assert"
)

// testScientistSprites returns sprites whose frames can be told apart without loading any
// textures: each has an id of its own.
func testScientistSprites() *scientistSprites {
	next := uint32(0)
	frames := func(n int) []rendering.Texture {
		var frames []rendering.Texture
		for range n {
			next++
			frames = append(frames, rendering.Texture{ID: next})
		}

		return frames
	}

	return &scientistSprites{
		heads:    frames(4),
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
	for range 125 {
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
	for range 100 {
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
	for range 200 {
		frame := a.deathFrame(8)
		if len(shown) == 0 || !shown[len(shown)-1].Equals(frame) {
			shown = append(shown, frame)
		}
	}

	assert.Equal(t, sprites.death, shown, "it falls once, frame by frame, and stays down")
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
