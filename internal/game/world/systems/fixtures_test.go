package systems_test

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/world"
)

// The tests of this package run every system of the world, in the order the game and the
// simulator run them, and follow what one system does through the others. The tests beside
// each system call its helpers.

type deathRecorder struct{ deaths []entity.Entity }

func (r *deathRecorder) onEntityDeath(e world.EntityDeathEvent) {
	r.deaths = append(r.deaths, e.Entity)
}
