package systems

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
	"github.com/efritz/lunar-fever/internal/game/world/scene"
)

// Add adds the systems that move bodies around the base to an update manager.
// The game and the headless simulator both build their update loop with it, so a system
// added here runs in both, in the same order.
//
// Bodies are moved and their collisions resolved first, and the health and rover impact systems
// subscribe to what they act on. The controllers, which are whatever decides where bodies go from outside
// the world (the keyboard and mouse in the game), run next, so that doors and npcs react in
// the same update to what they did.
func Add(manager *system.Manager, ctx *world.World, controllers ...system.System) {
	// First, so that every system of an update reads the same time
	manager.Add(world.NewClockSystem(ctx), 0)

	manager.Add(physics.NewMovementSystem(ctx.ComponentManager, ctx.PhysicsCollection, &ctx.EntityMoved), 0)
	manager.Add(physics.NewCollisionResolutionSystem(ctx.ComponentManager, ctx.BodyIndex, &ctx.EntitiesCollided), 0)
	manager.Add(world.NewHealthSystem(ctx), 0)
	manager.Add(world.NewRoverImpactSystem(ctx), 0)

	// Before the controllers, which are what call Interact, so that a reach lasts the update it
	// is made in and the cooldown is counted from the update after.
	manager.Add(world.NewInteractionCooldownSystem(ctx), 0)

	// Before the controllers, so that what a scene leaves the player holds in the update it is
	// set, and before the npcs, so that what it tells them is walked in the update.
	manager.Add(scene.NewSystem(ctx), 0)

	for _, controller := range controllers {
		manager.Add(controller, 0)
	}

	// After the controllers, which arm a charge, and before everything that reacts to a
	// wall that has gone.
	manager.Add(world.NewChargeSystem(ctx), 0)

	// After the controllers, which say what is asked of a rover, and before the doors, so
	// that a driver is where the rover is by the time anything asks where they are.
	manager.Add(world.NewRoverSystem(ctx), 0)
	manager.Add(world.NewDoorOpenerSystem(ctx), 0)

	// After the controllers, which move the controlled body, and before the npcs, so that
	// what the player did in this update is what it sees.
	manager.Add(world.NewInfectionSystem(ctx), 0)

	// After the infection system, and before the npcs, so that what an npc suspects of what the
	// player did is what it acts on in the same update.
	manager.Add(world.NewSuspicionSystem(ctx), 0)
	// After the suspicion system, which is the next to say what the player sees; nothing reads it yet
	manager.Add(world.NewStrangenessSystem(ctx), 0)
	// Before the routines, so that the routine a robot is given is walked in the update
	manager.Add(npc.NewRobotSystem(ctx), 0)
	// Before the npcs move, so that where a routine sends one is walked to in the update
	manager.Add(npc.NewRoutineSystem(ctx), 0)
	manager.Add(npc.NewMovementSystem(ctx), 0)

	// After everything that says where a scientist is, and whether they are in the rover.
	manager.Add(world.NewSuffocationSystem(ctx), 0)

	// Last, so that the force on a body is worked out from where the update leaves it. The
	// next update turns it into velocity before anything walks the body.
	manager.Add(world.NewDecompressionSystem(ctx), 0)

	// After decompression, so that a mote is carried by the air as that update left it, as a
	// body is.
	manager.Add(world.NewMotesSystem(ctx), 0)

	// After everything that hurts a scientist, and before the outcome, so that a player whose
	// body fell in this update is in another by the time the outcome is asked.
	manager.Add(world.NewPossessionSystem(ctx), 0)

	// Last, so that the outcome is of the world as the update leaves it, and announced in the
	// update that makes it so.
	manager.Add(world.NewOutcomeSystem(ctx), 0)
}

// NewWorld returns a world over a tile map with the bodies of its walls, doors, and
// fixtures, and a manager that holds every system of the world, initialized. Nobody is in
// it. It takes the options of world.New. It is what the simulator and the tests that run every system stand on; the game
// adds its controllers and places a level itself.
func NewWorld(tileMap *maps.TileMap, opts ...world.Option) (*world.World, *system.Manager) {
	return NewWorldWith(tileMap, world.CreateMapBodies, opts...)
}

// NewWorldWith is NewWorld with place in the place of the creation of the bodies of the map:
// place is called once, before the systems are initialized, and must create them
// (world.CreateMapBodies), as level.PlaceBase does.
func NewWorldWith(tileMap *maps.TileMap, place func(*world.World), opts ...world.Option) (*world.World, *system.Manager) {
	ctx := world.New(tileMap, navmesh.Construct(tileMap), opts...)

	manager := system.NewManager()
	Add(manager, ctx)
	place(ctx)
	manager.Init()

	return ctx, manager
}
