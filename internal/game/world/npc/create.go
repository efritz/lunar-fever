package npc

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/component"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
	"github.com/efritz/lunar-fever/internal/game/world"
)

// Spawn is where an npc starts and how it deals with the bodies in its way.
type Spawn struct {
	Position math.Vector
	Behavior Behavior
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

	return npc
}
