package effects

import (
	"math/rand"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/maps"
)

const (
	// gustIntervalSec is the time between one gust and the next while a burst is under
	// way, spread by up to a half either way, and gustMin and gustMax how many flecks a
	// gust is made of. The flecks of a gust start within gustRadius units of a point on a
	// tile where the air is going, so that they are a cloud and not a line.
	gustIntervalSec = float32(0.1)
	gustMin         = 8
	gustMax         = 16
	gustRadius      = float32(70)

	// gustLifeSec is how long a fleck lasts, spread by up to a third either way; it is
	// long enough to carry a fleck from the hole to the end of the air that goes out past it.
	gustLifeSec = float32(0.9)

	// gustSpeed is how fast the air takes a fleck where the wind is at its strongest, in
	// units a second, and gustFollow how quickly, for each second, a fleck comes to the
	// speed of the air it is in; a fleck that goes out of the wind keeps going, and slows by
	// gustDrag for each second.
	gustSpeed  = float32(650)
	gustFollow = float32(7)
	gustDrag   = float32(2.5)

	// gustStretchSec is the time that a fleck's line reaches back, so that it is a short
	// line along the way it goes, longer as it goes faster, and gustWidth how thick it is.
	gustStretchSec = float32(0.05)
	gustWidth      = float32(2.6)

	// gustAlpha is how much of white the flecks are drawn with at the most, which is light:
	// they are flecks in the air, not the air.
	gustAlpha = float32(0.9)

	// gustsMost is the most flecks there are at once.
	gustsMost = 600

	// gustFullForce is the force on a body at which the wind is at its full for the rate and
	// the speed of the gusts (the force of a burst that has no spike). The blast of a burst
	// begins well over it, and the gusts go past full with it, to gustRateMost times as often
	// and gustSpeedMost times as fast, and fall back as the blast does. gustRateLeast is how
	// seldom they come in the tail of a burst that is nearly spent.
	gustFullForce = float32(2)
	gustRateMost  = float32(3)
	gustRateLeast = float32(0.25)
	gustSpeedMost = float32(1.5)

	// gustFlowMin is the force on a tile, under which no gust begins, so that the faint air
	// far from the hole does not.
	gustFlowMin = float32(0.25)
)

// gustColor is the color of a fleck, before its alpha.
var gustColor = rendering.Color{R: 1, G: 1, B: 1}

// fleck is one speck carried by the wind, for the interface alone.
type fleck struct {
	pos, vel  math.Vector
	age, life float32
}

// Gusts draws the wind of a burst as flecks: small light specks that begin together, in
// gusts, on the tiles where the air is going, are carried along the flow of the air
// (flowGrid, which is what the pressure puts on a body, and carried on past the hole), are
// stretched a little along the way they go, and fade in and out. Nothing is drawn of the air
// itself, so the flow is only implied by the way they go. They are made from the pressure and
// do not change it, draw on a source of their own, and are stepped in the updates of the
// game. When the bursts end no more begin, and those there are fade out with the flow in
// windDecaySec.
type Gusts struct {
	*client.GameContext

	grid   *flowGrid
	flecks []fleck
	rng    *rand.Rand

	// untilGust is the time to the next gust, in seconds.
	untilGust float32
}

func NewGusts(ctx *client.GameContext) system.System {
	return &Gusts{GameContext: ctx}
}

func (s *Gusts) Init() {}

func (s *Gusts) Process(elapsedMs int64) {
	if s.grid == nil {
		s.grid = newFlowGrid(s.TileMap.Width(), s.TileMap.Height())
	}

	s.grid.fill(s.PressureForce, s.Bursts, elapsedMs)
	s.step(float32(elapsedMs) / 1000)

	if len(s.flecks) == 0 {
		return
	}

	view := s.Camera.Bounds()
	s.SpriteBatch.Begin()
	for _, f := range s.flecks {
		if !view.Contains(f.pos) {
			continue
		}

		color := gustColor
		color.A = fleckAlpha(f, s.grid.strength)
		s.SpriteBatch.DrawLine(f.pos.Sub(f.vel.Muls(gustStretchSec)), f.pos, gustWidth, color)
	}
	s.SpriteBatch.End()
}

// fleckAlpha is how much of white a fleck is drawn with: nothing at either end of its life,
// and fainter as the wind it was made by dies away.
func fleckAlpha(f fleck, wind float32) float32 {
	t := f.age / f.life
	return gustAlpha * min(1, t*5) * min(1, (1-t)*3) * wind
}

// step moves the flecks by dt seconds along the flow, and begins a gust when it is time and
// a burst is under way.
func (s *Gusts) step(dt float32) {
	live := s.flecks[:0]
	for _, f := range s.flecks {
		f.age += dt
		if f.age >= f.life {
			continue
		}

		if flow, ok := s.grid.at(f.pos); ok {
			target := flow.Muls(gustSpeed * flowStrength(flow) / flow.Len())
			f.vel = f.vel.Add(target.Sub(f.vel).Muls(min(1, gustFollow*dt)))
		} else {
			f.vel = f.vel.Muls(max(0, 1-gustDrag*dt))
		}

		f.pos = f.pos.Add(f.vel.Muls(dt))
		live = append(live, f)
	}
	s.flecks = live

	if s.grid.strength < 1 {
		return
	}

	s.untilGust -= dt
	for s.untilGust <= 0 {
		s.spawnGust()
		s.untilGust += gustIntervalSec * (0.5 + s.random()) / gustRate(s.grid.peak)
	}
}

// flowStrength is how strong the wind is where the force on a body is flow, from zero to
// gustSpeedMost: the square root of the force over gustFullForce, so that faint air is still
// seen to go, and past one for the force of a blast.
func flowStrength(flow math.Vector) float32 {
	return min(gustSpeedMost, math.Sqrt32(flow.Len()/gustFullForce))
}

// gustRate is how many times as often as usual gusts begin when the greatest force on a body
// is peak: the force over gustFullForce, from gustRateLeast to gustRateMost, so that the gusts
// come thick and fast in the blast at the start of a burst and thin out as it dies away.
func gustRate(peak float32) float32 {
	return min(gustRateMost, max(gustRateLeast, peak/gustFullForce))
}

// spawnGust begins a cloud of flecks on a tile, picked at random from those that the air goes
// on. There are none if there is no such tile.
func (s *Gusts) spawnGust() {
	var tiles []int
	for i := 0; i < len(s.grid.values); i += 2 {
		flow := math.Vector{X: s.grid.values[i], Y: s.grid.values[i+1]}
		if flow.Len() >= gustFlowMin {
			tiles = append(tiles, i/2)
		}
	}

	if len(tiles) == 0 {
		return
	}

	i := tiles[int(s.random()*float32(len(tiles)))%len(tiles)]
	center := maps.TileCenter(i/s.grid.width, i%s.grid.width)

	for range gustMin + int(s.random()*float32(gustMax-gustMin+1)) {
		if len(s.flecks) >= gustsMost {
			return
		}

		s.flecks = append(s.flecks, fleck{
			pos:  center.Add(math.Vector{X: (s.random()*2 - 1) * gustRadius, Y: (s.random()*2 - 1) * gustRadius}),
			life: gustLifeSec * (0.67 + 0.66*s.random()),
		})
	}
}

func (s *Gusts) random() float32 {
	if s.rng == nil {
		s.rng = rand.New(rand.NewSource(1))
	}

	return s.rng.Float32()
}
