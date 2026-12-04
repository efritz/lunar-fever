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
	// dustAlpha is how much of its color the darkest mote in full air is drawn with.
	dustAlpha = float32(0.85)

	// dustStreakSpeed is how fast a mote is going, in units a second, for it to be drawn as a
	// line along the way it is going and not as a point, and dustStreakSec how long a line of
	// the speed it is going it is: the distance it goes in that time.
	dustStreakSpeed = float32(35)
	dustStreakSec   = float32(0.035)
)

// dustColor is the color of a mote, which is a darker speck than the floor it hangs over.
var dustColor = rendering.Color{R: 0.36, G: 0.33, B: 0.28}

// Dust draws the specks that hang in the air of every room in view. There are fewer of them as
// a room's air thins and none where there is none, the air takes them where it goes, and
// they stop at a wall: all of which is dustModel, which this draws and gives the world to.
//
// It is drawn into the scene above the bodies, so that what moves the picture of the world
// moves the dust with it. It counts time in the frames and not the world's, so that dust
// goes on drifting while the radial menu slows the world.
type Dust struct {
	*client.GameContext

	model *dustModel
}

func NewDust(ctx *client.GameContext) system.System {
	air := dustAir{
		// A room that the partition has no more of, and the outside, have none
		pressure: func(point math.Vector) float32 {
			return ctx.RoomState(ctx.Rooms.AtPoint(point)).Pressure
		},

		force: ctx.PressureForce,

		// A wall holds dust, and so does a door unless the air is going somewhere and takes it
		// through
		canCross: func(tile maps.Tile, side maps.TileSide, flowing bool) bool {
			if !ctx.TileMap.HasBarrier(tile.Row, tile.Col, side) {
				return true
			}

			if !flowing {
				return false
			}

			edge := maps.EdgeOnSide(tile, side)
			return ctx.TileMap.EdgeIs(edge.Row, edge.Col, edge.Edge, maps.EdgeDoor)
		},
	}

	// Dust is not part of the world and is not the same twice, so it draws on the shared
	// source, as the camera shake does.
	rng := rand.New(rand.NewSource(rand.Int63()))

	return &Dust{GameContext: ctx, model: newDustModel(air, rng, ctx.TileMap.Width(), ctx.TileMap.Height())}
}

func (s *Dust) Process(elapsedMs int64) {
	view := s.Camera.Bounds()
	s.model.step(float32(elapsedMs)/1000, view)

	s.SpriteBatch.Begin()
	for _, m := range s.model.motes {
		alpha := m.alpha() * dustAlpha
		if alpha <= 0.004 || !view.Contains(m.pos) {
			continue
		}

		color := dustColor
		color.A = alpha

		if m.vel.Len() >= dustStreakSpeed {
			s.SpriteBatch.DrawLine(m.pos, m.pos.Sub(m.vel.Muls(dustStreakSec)), m.size*0.7, color)
			continue
		}

		s.SpriteBatch.FillRect(m.pos.X-m.size/2, m.pos.Y-m.size/2, m.size, m.size, color)
	}
	s.SpriteBatch.End()
}
