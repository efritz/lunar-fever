package world

import (
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
)

const (
	// moteBlastReach and moteBlastSpeed are how far from a breach the motes are thrown, and
	// how fast at the wall, in units a second.
	moteBlastReach = float32(constants.TileSize * 4)
	moteBlastSpeed = float32(900)
)

// motesSystem steps the motes of the world, and throws them out through a wall that is
// breached. It runs after the decompression system, so that the force on a mote is that of
// the same update as the force on a body.
type motesSystem struct {
	*World
}

func NewMotesSystem(ctx *World) system.System {
	return &motesSystem{World: ctx}
}

func (s *motesSystem) Init() {
	s.WallBreached.Subscribe(s.onWallBreached)
}

// onWallBreached throws the motes round the wall outward.
func (s *motesSystem) onWallBreached(e WallBreachedEvent) {
	from, to := e.Ends()
	s.Motes.Blast(from.Add(to).Divs(2), moteBlastReach, moteBlastSpeed)
}

func (s *motesSystem) Process(elapsedMs int64) {
	s.Motes.Step(float32(elapsedMs) / 1000)
}
