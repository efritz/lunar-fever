package render

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/client/maprender"
	"github.com/efritz/lunar-fever/internal/game/maps"
)

// doorSwitchHalfSize is half the side of the switch of a doorway as it is drawn on its tile.
const doorSwitchHalfSize = float32(14)

// doorSwitchRenderSystem draws the switch of each doorway on the floor of the tile it was placed
// on, as the sprite of the item the editor placed it as, or a square of its color if the game
// has none.
type doorSwitchRenderSystem struct {
	*client.GameContext
}

func NewDoorSwitchRenderSystem(ctx *client.GameContext) system.System {
	return &doorSwitchRenderSystem{GameContext: ctx}
}

func (s *doorSwitchRenderSystem) Process(elapsedMs int64) {
	switches := s.Switches()
	if len(switches) == 0 {
		return
	}

	view := s.Camera.Bounds()
	texture, hasSprite := s.Sprites.Item(maps.ItemSwitch)

	s.SpriteBatch.Begin()

	for _, doorSwitch := range switches {
		center := doorSwitch.Position
		bounds := math.BoundsOf(
			math.Vector{X: center.X - doorSwitchHalfSize, Y: center.Y - doorSwitchHalfSize},
			math.Vector{X: center.X + doorSwitchHalfSize, Y: center.Y + doorSwitchHalfSize},
		)
		if !view.Intersects(bounds) {
			continue
		}

		if hasSprite {
			s.SpriteBatch.Draw(texture, bounds.Min.X, bounds.Min.Y, 2*doorSwitchHalfSize, 2*doorSwitchHalfSize)
		} else {
			s.SpriteBatch.FillRect(bounds.Min.X, bounds.Min.Y, 2*doorSwitchHalfSize, 2*doorSwitchHalfSize, maprender.ItemColor(maps.ItemSwitch))
		}
	}

	s.SpriteBatch.End()
}
