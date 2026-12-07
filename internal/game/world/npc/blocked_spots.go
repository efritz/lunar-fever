package npc

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
	"github.com/efritz/lunar-fever/internal/game/world"
)

// A blocked spot is a place where an npc found a body blocking its way. An npc that reroutes
// keeps its path clear of the spots it has found for as long as there is a path that is.
type blockedSpot struct {
	navmesh.Obstruction       // where the spot is, and how close to it a path may come
	remainingMs         int64 // how much longer the spot is avoided once nothing is standing there
}

// blockedSpotReach is how close to a blocked spot a path may come at first. A body standing at
// the spot would be in the way of an npc passing any closer. How much it grows by, how far, how
// long a spot is avoided, and how near a body is to be at it are the world's PatienceTuning.
const blockedSpotReach = avoidanceRadius + 8

// blockSpot makes an npc avoid the place where a body is standing. An npc that is already
// avoiding that place has found its way around blocked as well, and gives it a wider berth.
func blockSpot(component *PathfindingComponent, body math.Vector, tuning *world.PatienceTuning) {
	for i, spot := range component.blockedSpots {
		if spot.Position.Sub(body).Len() <= tuning.SpotRadius {
			component.blockedSpots[i] = blockedSpot{
				Obstruction: navmesh.Obstruction{Position: body, Reach: min(spot.Reach+tuning.SpotReachStep, tuning.SpotMaxReach)},
				remainingMs: tuning.SpotGraceMs,
			}
			component.syncObstructions()
			return
		}
	}

	component.blockedSpots = append(component.blockedSpots, blockedSpot{
		Obstruction: navmesh.Obstruction{Position: body, Reach: blockedSpotReach},
		remainingMs: tuning.SpotGraceMs,
	})
	component.syncObstructions()
}

// releaseSpots stops an npc avoiding the spots that have had no body at them for a while.
// The bodies are those of the crowd other than the npc's own.
func releaseSpots(component *PathfindingComponent, bodies *crowd, npc entity.Entity, elapsedMs int64, tuning *world.PatienceTuning) {
	spots := component.blockedSpots[:0]
	for _, spot := range component.blockedSpots {
		for _, neighbor := range bodies.around(npc, spot.Position, tuning.SpotRadius) {
			if neighbor.Position.Sub(spot.Position).Len() <= tuning.SpotRadius {
				spot.remainingMs = tuning.SpotGraceMs + elapsedMs
			}
		}

		if spot.remainingMs -= elapsedMs; spot.remainingMs > 0 {
			spots = append(spots, spot)
		}
	}

	component.blockedSpots = spots
	component.syncObstructions()
}
