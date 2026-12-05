package effects

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/game/client"
)

// Dust draws the motes of the world that are in view: the specks of dust that hang in the
// air of every room, and the poison. What they do is the world's, and the motes are not made
// or moved here: this draws where they are.
//
// It is drawn into the scene above the bodies, so that what moves the picture of the world
// moves the motes with it. The motes are stepped with the world, so they go as slowly as
// it does while the radial menu is open.
type Dust struct {
	*client.GameContext
}

func NewDust(ctx *client.GameContext) system.System {
	return &Dust{GameContext: ctx}
}

func (s *Dust) Init() {}

func (s *Dust) Process(elapsedMs int64) {
	view := s.Camera.Bounds()

	s.SpriteBatch.Begin()
	for _, m := range s.Motes.All() {
		alpha := moteAlpha(m) * dustAlpha
		if alpha <= 0.004 || !view.Contains(m.Pos) {
			continue
		}

		color := colorOf(m.Kind)
		color.A = alpha

		if m.Vel.Len() >= dustStreakSpeed {
			s.SpriteBatch.DrawLine(m.Pos, m.Pos.Sub(m.Vel.Muls(dustStreakSec)), m.Size*0.7, color)
			continue
		}

		s.SpriteBatch.FillRect(m.Pos.X-m.Size/2, m.Pos.Y-m.Size/2, m.Size, m.Size, color)
	}

	for _, spore := range s.Motes.Spores() {
		if !view.Contains(spore.Pos) {
			continue
		}

		trail := sporeColor
		trail.A = 0.5
		s.SpriteBatch.DrawLine(spore.Pos, spore.Pos.Sub(spore.Vel.Muls(sporeTrailSec)), sporeSize*0.6, trail)
		s.SpriteBatch.FillRect(spore.Pos.X-sporeSize/2, spore.Pos.Y-sporeSize/2, sporeSize, sporeSize, sporeColor)
	}
	s.SpriteBatch.End()
}
