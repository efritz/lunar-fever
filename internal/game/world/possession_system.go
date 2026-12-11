package world

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
)

// possessionSystem moves the player out of a body that has fallen and into the nearest
// infected scientist that is up (Successor), so that a player whose body dies goes on in
// another without asking. It runs after everything that hurts a scientist and before the
// outcome system, so that the outcome is of the body the player is moved into. A player with
// no infected body to move into stays where they fell, and the game is lost (Outcome).
type possessionSystem struct {
	*World
}

func NewPossessionSystem(ctx *World) system.System {
	return &possessionSystem{World: ctx}
}

func (s *possessionSystem) Process(elapsedMs int64) {
	controlled, ok := s.Controlled()
	if !ok || !s.Fallen(controlled) {
		return
	}

	if successor, ok := Successor(s.World, controlled); ok {
		Possess(s.World, controlled, successor)
	}
}

// Successor returns the body the player would be moved into from the body from: the
// infected scientist nearest it in a straight line that the player could move into now
// (CanPossess), and of those as near, the one with the lowest id, so that the choice does
// not depend on the order the scientists are walked in. The flag is false if there is none,
// or if from has no body to measure from.
func Successor(ctx *World, from entity.Entity) (entity.Entity, bool) {
	fromBody, ok := ctx.PhysicsComponentManager.GetComponent(from)
	if !ok {
		return entity.Entity{}, false
	}

	var (
		best     entity.Entity
		bestDist float32
		found    bool
	)

	for _, scientist := range ctx.ScientistCollection.Entities() {
		if !CanPossess(ctx, from, scientist) {
			continue
		}

		body, ok := ctx.PhysicsComponentManager.GetComponent(scientist)
		if !ok {
			continue
		}

		dist := body.Body.Position.Sub(fromBody.Body.Position).Len()
		if !found || dist < bestDist || (dist == bestDist && scientist.ID < best.ID) {
			best, bestDist, found = scientist, dist, true
		}
	}

	return best, found
}
