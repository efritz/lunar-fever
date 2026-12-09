package scale

import (
	"fmt"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
	"github.com/efritz/lunar-fever/internal/game/world/walking"
)

// playerRunFactor is how much the player's direction is scaled by while running: what the held
// shift key does in the game.
const playerRunFactor = float32(1.5)

// playerArrivalRadius is how close the player gets to a place before it is sent to another.
const playerArrivalRadius = float32(8)

// player is the body the player controls, steered as the player movement system steers it, and
// running between places chosen by the seed.
type player struct {
	body        *physics.PhysicsComponent
	destination math.Vector
	arrived     bool
}

// AddPlayer puts a controlled, infected body on a tile that no npc stands on, which runs from
// place to place for the rest of the run. It gives the suspicion system a subject to look at, so
// that what is measured is its whole work (the look through the walls at each npc in reach, and the
// spread between them) and not the early return of a world with no player. A workload has one.
func (w *Workload) AddPlayer() error {
	if w.player != nil {
		return fmt.Errorf("the workload has a player already")
	}

	free, ok := w.freeTile()
	if !ok {
		return fmt.Errorf("a base of %d rooms has no free tile for the player", w.rooms)
	}

	entity := npc.Create(w.ctx, npc.Spawn{Position: free})
	physicsComponent, ok := w.ctx.PhysicsComponentManager.GetComponent(entity)
	if !ok {
		return fmt.Errorf("the body made for the player has no body")
	}

	w.ctx.TagManager.SetTag(entity, constants.TagPlayer)
	world.Infect(w.ctx, entity)
	w.ctx.GroupManager.RemoveGroup(entity, constants.GroupNpc)
	npc.NewComponents(w.ctx).RemoveComponent(entity)

	w.player = &player{body: physicsComponent, arrived: true}
	return nil
}

// freeTile returns the first tile of the base that no npc starts on.
func (w *Workload) freeTile() (math.Vector, bool) {
	taken := make(map[math.Vector]bool, len(w.npcs))
	for _, walker := range w.npcs {
		taken[walker.start] = true
	}

	for _, floor := range w.floors {
		if !taken[floor] {
			return floor, true
		}
	}

	return math.Vector{}, false
}

// steer sends the player to a new place when it has come to the last, and steers it toward the
// place at a run.
func (p *player) steer(w *Workload) {
	body := p.body.Body
	if !p.arrived && p.destination.Sub(body.Position).Len() < playerArrivalRadius {
		p.arrived = true
	}

	if p.arrived {
		p.destination = w.floors[w.rng.Intn(len(w.floors))]
		p.arrived = false
	}

	direction := p.destination.Sub(body.Position).Normalize()
	facing := walking.Facing(direction)
	walking.SteerBody(body, direction.Muls(playerRunFactor), constants.StepMs)
	body.SetOrient(facing)
}
