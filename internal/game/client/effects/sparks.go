package effects

import (
	stdmath "math"
	"math/rand"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/world"
)

const (
	// sparksPerSpeed is how many sparks a bump makes for each unit per millisecond of its speed,
	// sparksLeast how many even a light bump makes, and sparksMost how many the hardest does: a
	// rover flat out settles at a third of a unit, so such a blow makes about fourteen.
	sparksPerSpeed = float32(30)
	sparksLeast    = 3
	sparksMost     = 24

	// sparkSpeed is how fast a spark leaves, in units a second, at the speed of a rover flat out
	// and in proportion to the blow, and sparkSpread how far its direction may be from straight
	// away from the thing that was hit, in radians.
	sparkSpeed  = float32(520)
	sparkSpread = float32(1.1)

	// sparkLifeSec is how long a spark lasts, spread by up to a half either way, and sparkDrag how
	// fast it slows, for each second. sparkGravity does not pull it, since the view is from above.
	sparkLifeSec = float32(0.45)
	sparkDrag    = float32(3.5)
	sparkSize    = float32(2.2)

	// blastSparks is how many sparks a charge that goes off throws, in every direction, at up
	// to blastSparkSpeed, in units a second.
	blastSparks     = 48
	blastSparkSpeed = float32(700)
)

// sparkColor is the color of a spark at its brightest, which cools to the second as it ages.
var (
	sparkHot  = rendering.Color{R: 1, G: 0.95, B: 0.7, A: 1}
	sparkCool = rendering.Color{R: 1, G: 0.45, B: 0.1, A: 1}
)

// spark is one spark, for the interface alone: the world knows nothing of it.
type spark struct {
	pos, vel  math.Vector
	age, life float32
}

// Sparks draws the sparks that fly where a rover runs into something that does not move, in
// number and speed by the blow (world.RoverBumpedEvent), and the ones a charge throws all
// round as it goes off (world.ChargeDetonatedEvent). They are made of what the world announces
// and are not part of it: they have no effect on it, and draw on a source of their own, as the
// shake of the camera does. They are stepped in the updates of the game, so they go as slowly as
// it does while the radial menu is open.
type Sparks struct {
	*client.GameContext

	sparks []spark
}

func NewSparks(ctx *client.GameContext) system.System {
	return &Sparks{GameContext: ctx}
}

func (s *Sparks) Init() {
	s.RoverBumped.Subscribe(s.onBumped)
	s.ChargeDetonated.Subscribe(s.onDetonated)
}

// sparkCount is how many sparks a bump of a speed makes.
func sparkCount(speed float32) int {
	return min(max(int(speed*sparksPerSpeed), sparksLeast), sparksMost)
}

func (s *Sparks) onBumped(e world.RoverBumpedEvent) {
	base := math.Atan232(e.Away.Y, e.Away.X)
	power := min(e.Speed/0.33, 1.5)

	for range sparkCount(e.Speed) {
		direction := math.UnitVector(base + (rand.Float32()*2-1)*sparkSpread)
		life := sparkLifeSec * (0.5 + rand.Float32())
		s.sparks = append(s.sparks, spark{
			pos:  e.Position,
			vel:  direction.Muls(sparkSpeed * power * (0.4 + 0.6*rand.Float32())),
			life: life,
		})
	}
}

func (s *Sparks) onDetonated(e world.ChargeDetonatedEvent) {
	for range blastSparks {
		direction := math.UnitVector(rand.Float32() * 2 * stdmath.Pi)
		s.sparks = append(s.sparks, spark{
			pos:  e.Position,
			vel:  direction.Muls(blastSparkSpeed * (0.3 + 0.7*rand.Float32())),
			life: sparkLifeSec * (0.75 + rand.Float32()),
		})
	}
}

func (s *Sparks) Process(elapsedMs int64) {
	dt := float32(elapsedMs) / 1000
	view := s.Camera.Bounds()

	s.SpriteBatch.Begin()

	live := s.sparks[:0]
	for _, p := range s.sparks {
		p.age += dt
		if p.age >= p.life {
			continue
		}

		p.vel = p.vel.Muls(max(0, 1-sparkDrag*dt))
		before := p.pos
		p.pos = p.pos.Add(p.vel.Muls(dt))
		live = append(live, p)

		if !view.Contains(p.pos) {
			continue
		}

		heat := p.age / p.life
		color := rendering.Color{
			R: sparkHot.R + (sparkCool.R-sparkHot.R)*heat,
			G: sparkHot.G + (sparkCool.G-sparkHot.G)*heat,
			B: sparkHot.B + (sparkCool.B-sparkHot.B)*heat,
			A: 1 - heat*heat,
		}
		s.SpriteBatch.DrawLine(before, p.pos.Add(p.vel.Muls(0.02)), sparkSize*(1-heat*0.5), color)
	}
	s.sparks = live

	s.SpriteBatch.End()
}
