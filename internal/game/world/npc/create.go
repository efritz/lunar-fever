package npc

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/component"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/crew"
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

	// Role is the role on the badge of the npc, the scientist's unless it is set. An npc of
	// another role keeps the routine of it, from the step it begins at: StartStep, wrapped
	// round the steps of the routine, so that a crowd of one role is not all at one stop. The
	// routine itself is found when it is needed, since the npcs of a level are made before its
	// routines are placed.
	Role      world.Role
	StartStep int

	// Identity is who the npc is, where a scene names its people: the first shift's receiver, say.
	// An npc with none is given the next of the crew of the level when it is placed
	// (level.PlaceOccupants), and one made by Create alone has none.
	Identity *crew.Identity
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

	if spawn.Identity != nil {
		world.GiveIdentity(ctx, npc, *spawn.Identity, "")
	}

	// Every npc carries a badge, first, naming its role
	world.GiveBadge(ctx, npc, spawn.Role)

	if spawn.Role != world.RoleScientist {
		component := world.NewRoutineComponent(spawn.StartStep)
		component.Role, component.KnownRole = spawn.Role, true
		ctx.RoutineComponentManager.AddComponent(npc, component)
	}

	for _, kind := range spawn.Carries {
		world.CreateCarriedObject(ctx, kind, npc)
	}

	if spawn.Infected {
		world.Infect(ctx, npc)
	}

	return npc
}

// CreateRobot creates a robot vacuum: a body that the movement system walks as it does an npc,
// which re-routes when it is blocked and keeps out of the chambers of air locks, and which is no
// scientist. What it does is the robot system's. It keeps a suspicion of the player, which the
// robot system holds at the most there is, and has Tuning.Robot.MaxHealth of health, which the rover
// and the blast of a charge take.
func CreateRobot(ctx *world.World, position math.Vector) entity.Entity {
	robot := ctx.EntityManager.Create()
	ctx.GroupManager.AddGroup(robot, constants.KindRobot)
	ctx.GroupManager.AddGroup(robot, constants.GroupNpc)

	body := world.NewRobotBody()
	body.Position = position
	ctx.PhysicsComponentManager.AddComponent(robot, &physics.PhysicsComponent{Body: body})

	path := newPathfindingComponent(BehaviorReroute)
	path.CanEnter = ctx.RobotMayEnter
	path.Through = true
	NewComponents(ctx).AddComponent(robot, path)

	ctx.RoutineComponentManager.AddComponent(robot, world.NewRoutineComponent(0))
	ctx.SuspicionComponentManager.AddComponent(robot, world.NewSuspicionComponent())
	ctx.RobotComponentManager.AddComponent(robot, &world.RobotComponent{})

	health := ctx.Tuning.Robot.MaxHealth
	ctx.HealthComponentManager.AddComponent(robot, &world.HealthComponent{Health: health, MaxHealth: health})

	return robot
}
