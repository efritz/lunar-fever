package effects

import (
	_ "embed"
	"fmt"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/world"
)

//go:embed shaders/shockwave.frag.glsl
var shockwaveSource string

const (
	// shockwaveMs is how long a ring takes to go from the wall to its full size and fade.
	shockwaveMs = 700

	// shockwaveReach is how far from the wall the ring gets, and shockwaveWidth how wide it is
	// at the end of that and shockwaveStartWidth how wide it begins, in units of the world.
	shockwaveReach      = float32(constants.TileSize * 3)
	shockwaveStartWidth = float32(14)
	shockwaveWidth      = float32(34)

	// shockwaveStrength is how far the ring moves what is under it, in units of the world,
	// at the start. It falls to nothing as the ring goes.
	shockwaveStrength = float32(18)
)

// Shockwaves draws a ring of distortion that goes out from each charge that goes off and
// each wall that is breached: a ripple through the picture, quick and gone. A wall that a
// charge breaches gives no ring of its own, as the charge's is already going out beside it.
// It knows that a charge went off or a wall was breached from the events, and from then on only the age of the ring, which it takes from the time of the frame
// and not of the world, so that it goes on while the world is slowed.
type Shockwaves struct {
	*client.GameContext

	waves  []wave
	shader *rendering.Shader
}

// wave is a ring: where it began and how long ago.
type wave struct {
	center math.Vector
	ageMs  float32
}

func NewShockwaves(ctx *client.GameContext) *Shockwaves {
	return &Shockwaves{GameContext: ctx}
}

// Active returns true while any ring is going out, which is when the distortion buffer holds
// something.
func (s *Shockwaves) Active() bool {
	return len(s.waves) > 0
}

func (s *Shockwaves) Init() {
	s.ChargeDetonated.Subscribe(s.onChargeDetonated)
	s.WallBreached.Subscribe(s.onWallBreached)

	// Built here, on the game's thread with a window, and so a shader that does not build
	// stops the game as it starts, as a texture that is not there does, and not at the first
	// breach.
	shader, err := rendering.NewSpriteShader(shockwaveSource)
	if err != nil {
		panic(fmt.Errorf("shockwave shader: %w", err))
	}

	s.shader = shader
}

func (s *Shockwaves) Exit() {
	if s.shader != nil {
		s.shader.Delete()
		s.shader = nil
	}
}

func (s *Shockwaves) onChargeDetonated(e world.ChargeDetonatedEvent) {
	s.Spawn(e.Position)
}

func (s *Shockwaves) onWallBreached(e world.WallBreachedEvent) {
	from, to := e.Ends()
	middle := from.Add(to).Divs(2)

	// A charge is announced before the wall it breaches, and its ring has not aged yet.
	for _, w := range s.waves {
		if w.ageMs == 0 && w.center.Sub(middle).Len() <= constants.TileSize {
			return
		}
	}

	s.Spawn(middle)
}

// Spawn starts a ring at a point of the world.
func (s *Shockwaves) Spawn(center math.Vector) {
	s.waves = append(s.waves, wave{center: center})
}

func (s *Shockwaves) Process(elapsedMs int64) {
	s.age(elapsedMs)
	if len(s.waves) == 0 {
		return
	}

	s.draw(s.SpriteBatch, s.Camera.Bounds())
}

// age moves every ring on, and ends those that are over.
func (s *Shockwaves) age(elapsedMs int64) {
	live := s.waves[:0]
	for _, w := range s.waves {
		if w.ageMs += float32(elapsedMs); w.ageMs < shockwaveMs {
			live = append(live, w)
		}
	}

	s.waves = live
}

// draw draws every ring that is in view into the distortion buffer, summed, a draw for each.
func (s *Shockwaves) draw(batch *rendering.SpriteBatch, view math.Rect) {
	batch.Begin()
	batch.SetBlendMode(rendering.BlendAdditive)
	batch.SetShader(s.shader)

	// A ring is drawn on a square that it stays inside of, and the ring is told how big it
	// is as a fraction of that.
	half := shockwaveReach + 3*shockwaveWidth

	for _, w := range s.waves {
		reach := math.Vector{X: half, Y: half}
		if !view.Intersects(math.Rect{Min: w.center.Sub(reach), Max: w.center.Add(reach)}) {
			continue
		}

		// A uniform is read when what the batch holds is sent, so each ring is sent with its own
		radius, width, strength := ring(w.ageMs / shockwaveMs)
		s.shader.SetVec4("u_ring", radius/half, width/half, strength, 0)
		batch.FillRect(w.center.X-half, w.center.Y-half, 2*half, 2*half, rendering.White)
		batch.Flush()
	}

	batch.End()
}

// ring returns how big a ring is at a fraction of its life from zero to one: its radius and
// how wide it is, in units of the world, and how far it moves what is under it. It goes out
// quickly and slows, widens as it goes, and fades faster than it travels.
func ring(progress float32) (radius, width, strength float32) {
	left := 1 - progress
	radius = shockwaveReach * (1 - left*left)
	width = shockwaveStartWidth + (shockwaveWidth-shockwaveStartWidth)*progress
	strength = shockwaveStrength * left * left

	return radius, width, strength
}
