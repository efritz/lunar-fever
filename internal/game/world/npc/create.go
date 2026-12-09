package npc

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/component"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
	"github.com/efritz/lunar-fever/internal/game/world"
)

// Spawn is where an npc starts, how it deals with the bodies in its way, and what it has on
// it.
type Spawn struct {
	Position math.Vector
	Behavior Behavior

	// Carries is the objects the npc starts with in its inventory after its badge, as many as
	// there is room for (Tuning.Body.InventoryCapacity). A keycard is carried by an npc that
	// has one here. An npc picks nothing up and sets nothing down, so
	// they are on it until it dies and is looted.
	Carries []world.ObjectKind

	// Infected is true for an npc that starts infected (world.Infect): a patient.
	Infected bool
}

// Components is how the pathfinding component of an npc is found.
type Components = component.TypedManager[*PathfindingComponent, PathfindingComponentType]

// NewComponents returns the pathfinding components of the npcs of a world. It holds nothing
// of its own, so whatever asks after them often makes one and keeps it.
func NewComponents(ctx *world.World) *Components {
	return component.NewTypedManager[*PathfindingComponent](ctx.ComponentManager)
}

// Create creates an npc: a scientist that the movement system walks to wherever it is sent.
func Create(ctx *world.World, spawn Spawn) entity.Entity {
	npc := ctx.EntityManager.Create()
	ctx.GroupManager.AddGroup(npc, constants.KindScientist)
	ctx.GroupManager.AddGroup(npc, constants.GroupNpc)

	body := world.NewScientistBody()
	body.Position = spawn.Position
	ctx.PhysicsComponentManager.AddComponent(npc, &physics.PhysicsComponent{Body: body})
	NewComponents(ctx).AddComponent(npc, newPathfindingComponent(spawn.Behavior))
	ctx.HealthComponentManager.AddComponent(npc, &world.HealthComponent{Health: 100, MaxHealth: 100})
	ctx.InventoryComponentManager.AddComponent(npc, &world.InventoryComponent{})
	ctx.InteractionComponentManager.AddComponent(npc, &world.InteractionComponent{})
	ctx.SuspicionComponentManager.AddComponent(npc, world.NewSuspicionComponent())

	// Every npc carries a badge, first, naming the role of a scientist until routines give out
	// others.
	world.GiveBadge(ctx, npc, world.RoleScientist)

	for _, kind := range spawn.Carries {
		world.CreateCarriedObject(ctx, kind, npc)
	}

	if spawn.Infected {
		world.Infect(ctx, npc)
	}

	return npc
}
