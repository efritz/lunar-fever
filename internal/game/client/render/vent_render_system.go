package render

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/client/maprender"
	"github.com/efritz/lunar-fever/internal/game/maps"
)

const (
	// ventGrateSize is the side of the grate drawn on the floor at a vent end, and ventBars
	// how many slats it has, for a game with no sprite of the vent item.
	ventGrateSize = float32(36)
	ventBars      = 4
)

// ventRenderSystem draws the grate at each end of a vent on the floor, beneath the bodies
// that walk over it: the sprite of the vent item, or a square and bars if the game has none.
type ventRenderSystem struct {
	*client.GameContext
}

func NewVentRenderSystem(ctx *client.GameContext) system.System {
	return &ventRenderSystem{GameContext: ctx}
}

func (s *ventRenderSystem) Process(elapsedMs int64) {
	vents := s.Vents()
	if len(vents) == 0 {
		return
	}

	view := s.Camera.Bounds()
	slat := maprender.ItemColor(maps.ItemVent)
	texture, hasSprite := s.Sprites.Item(maps.ItemVent)

	s.SpriteBatch.Begin()

	for _, vent := range vents {
		for _, tile := range vent.Ends {
			center := maps.TileCenter(tile.Row, tile.Col)
			half := ventGrateSize / 2
			bounds := math.Rect{Min: center.Sub(math.Vector{X: half, Y: half}), Max: center.Add(math.Vector{X: half, Y: half})}
			if !view.Intersects(bounds) {
				continue
			}

			if hasSprite {
				s.SpriteBatch.Draw(texture, bounds.Min.X, bounds.Min.Y, ventGrateSize, ventGrateSize)
				continue
			}

			s.SpriteBatch.FillRect(bounds.Min.X, bounds.Min.Y, ventGrateSize, ventGrateSize, rendering.Color{R: 0.08, G: 0.08, B: 0.1, A: 1})

			// The slats run across the grate, with a gap of the dark below between each
			pitch := ventGrateSize / float32(ventBars)
			for i := range ventBars {
				s.SpriteBatch.FillRect(bounds.Min.X+3, bounds.Min.Y+float32(i)*pitch+pitch/4, ventGrateSize-6, pitch/2, slat)
			}
		}
	}

	s.SpriteBatch.End()
}
