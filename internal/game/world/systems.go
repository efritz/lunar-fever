package world

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
)

// AddSystems adds the systems that move bodies around the base to an update manager.
// The game and the headless simulator both build their update loop with it, so a system
// added here runs in both, in the same order.
//
// Bodies are moved and their collisions resolved first. The controllers, which are whatever
// decides where bodies go from outside the world (the keyboard and mouse in the game), run
// next, so that doors and npcs react in the same update to what they did.
func AddSystems(manager *system.Manager, ctx *World, controllers ...system.System) {
	manager.Add(physics.NewMovementSystem(ctx.ComponentManager, ctx.PhysicsCollection, &ctx.EntityMoved), 0)
	manager.Add(physics.NewCollisionResolutionSystem(ctx.ComponentManager, ctx.PhysicsCollection, ctx.BodyIndex), 0)
	manager.Add(NewHealthSystem(ctx), 0)

	for _, controller := range controllers {
		manager.Add(controller, 0)
	}

	manager.Add(NewDoorOpenerSystem(ctx), 0)
	manager.Add(NewNpcMovementSystem(ctx), 0)

	// Last, so that the force on a body is worked out from where the update leaves it. The
	// next update turns it into velocity before anything walks the body.
	manager.Add(NewDecompressionSystem(ctx), 0)
}
