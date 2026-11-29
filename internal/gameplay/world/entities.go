package world

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/physics"
	"github.com/efritz/lunar-fever/internal/gameplay/maps"
)

// CreateMapBodies creates the bodies of everything that is part of the tile map itself.
func CreateMapBodies(ctx *World) {
	createWalls(ctx)
	createFixtures(ctx)
}

// CreatePlayer creates the scientist that the player controls.
func CreatePlayer(ctx *World, position math.Vector) entity.Entity {
	player := ctx.EntityManager.Create()
	ctx.TagManager.SetTag(player, constants.TagPlayer)
	ctx.GroupManager.AddGroup(player, constants.GroupScientist)

	body := newScientistBody()
	body.Position = position
	ctx.PhysicsComponentManager.AddComponent(player, &physics.PhysicsComponent{Body: body})
	ctx.InteractionComponentManager.AddComponent(player, &InteractionComponent{})
	ctx.HealthComponentManager.AddComponent(player, &HealthComponent{Health: 100, MaxHealth: 100})

	return player
}

// CreateScientist creates an npc.
func CreateScientist(ctx *World, spawn NpcSpawn) entity.Entity {
	player := ctx.EntityManager.Create()
	ctx.GroupManager.AddGroup(player, constants.GroupScientist)
	ctx.GroupManager.AddGroup(player, constants.GroupNpc)

	body := newScientistBody()
	body.Position = spawn.Position
	ctx.PhysicsComponentManager.AddComponent(player, &physics.PhysicsComponent{Body: body})
	ctx.PathfindingComponentManager.AddComponent(player, newPathfindingComponent(spawn.Behavior))
	ctx.HealthComponentManager.AddComponent(player, &HealthComponent{Health: 100, MaxHealth: 100})

	return player
}

// newScientistBody returns the body of a scientist, whether the player or an npc. The
// navigation mesh and the distances npcs keep from one another are sized for this collider.
func newScientistBody() *physics.Body {
	return physics.NewBody(constants.BodyScientist, []physics.Fixture{
		physics.NewOctagonFixture(
			0, 0, constants.AgentApothem, // bounds
			0.3, 0.2, // material
			0, 0, // friction
		),
	})
}

// newFallenScientistBody returns the body of a scientist that has died: a collider a body
// wide and two long, lying back from where the scientist stood and facing the way it faced.
func newFallenScientistBody(standing *physics.Body) *physics.Body {
	body := physics.NewBody(constants.BodyFallenScientist, []physics.Fixture{
		physics.NewBasicFixture(
			0, 0, constants.AgentApothem, 2*constants.AgentApothem, // bounds
			0.3, 0.2, // material
			0, 0, // friction
		),
	})
	body.Position = standing.Position.Add(standing.Rotation.Mul(math.Vector{0, -constants.AgentApothem}))
	body.SetOrient(standing.Orient)

	return body
}

// CreateRover creates the rover.
func CreateRover(ctx *World, position math.Vector) entity.Entity {
	rover := ctx.EntityManager.Create()
	ctx.TagManager.SetTag(rover, constants.TagRover)

	body := physics.NewBody(constants.BodyRover, []physics.Fixture{
		physics.NewBasicFixture(
			0, 0, 69, 123, // bounds
			20, 0.5, // material
			0, 0, // friction
		),
	})
	body.Position = position
	ctx.PhysicsComponentManager.AddComponent(rover, &physics.PhysicsComponent{Body: body})

	return rover
}

func createWalls(ctx *World) {
	type Options struct {
		name    string // of the group the entity joins, which is also the name of its body
		w       float32
		h       float32
		iOffset float32
		jOffset float32
	}

	build := func(i, j int, opts Options) {
		entity := ctx.EntityManager.Create()
		ctx.GroupManager.AddGroup(entity, opts.name)

		body := physics.NewBody(opts.name, []physics.Fixture{
			physics.NewBasicFixture(
				0, 0, opts.w, opts.h, // bounds
				0.0, 0.5, // material
				0, 0, // friction
			),
		})
		body.Position = math.Vector{float32(j*constants.TileSize) + opts.jOffset, float32(i*constants.TileSize) + opts.iOffset}
		ctx.PhysicsComponentManager.AddComponent(entity, &physics.PhysicsComponent{Body: body})
	}

	// A wall or door runs the length of a tile edge and sits just inside the tile it is on.
	// The navigation mesh is inset to clear these bodies.
	const (
		halfLength    = constants.TileSize / 2
		halfThickness = constants.WallHalfThickness
		near          = constants.WallInset
		far           = constants.TileSize - constants.WallInset
	)

	// Bodies are made in this order on every tile, so that entities get the same ids on every
	// run.
	parameters := []struct {
		bit  maps.TileBitIndex
		opts Options
	}{
		{maps.INTERIOR_WALL_N_BIT, Options{constants.GroupWall, halfLength, halfThickness, near, halfLength}},
		{maps.INTERIOR_WALL_S_BIT, Options{constants.GroupWall, halfLength, halfThickness, far, halfLength}},
		{maps.INTERIOR_WALL_W_BIT, Options{constants.GroupWall, halfThickness, halfLength, halfLength, near}},
		{maps.INTERIOR_WALL_E_BIT, Options{constants.GroupWall, halfThickness, halfLength, halfLength, far}},
		{maps.DOOR_N_BIT, Options{constants.GroupDoor, halfLength, halfThickness, near, halfLength}},
		{maps.DOOR_S_BIT, Options{constants.GroupDoor, halfLength, halfThickness, far, halfLength}},
		{maps.DOOR_W_BIT, Options{constants.GroupDoor, halfThickness, halfLength, halfLength, near}},
		{maps.DOOR_E_BIT, Options{constants.GroupDoor, halfThickness, halfLength, halfLength, far}},
	}

	for i := 0; i < ctx.TileMap.Height(); i++ {
		for j := 0; j < ctx.TileMap.Width(); j++ {
			for _, p := range parameters {
				if ctx.TileMap.GetBit(i, j, p.bit) {
					build(i, j, p.opts)
				}
			}
		}
	}
}

func createFixtures(ctx *World) {
	build := func(i, j, w, h int) {
		entity := ctx.EntityManager.Create()
		ctx.GroupManager.AddGroup(entity, constants.GroupBench)

		body := physics.NewBody(constants.BodyBench, []physics.Fixture{
			physics.NewBasicFixture(
				0, 0, constants.TileSize/2*float32(w), constants.TileSize/2*float32(h), // bounds
				0.0, 0.5, // material
				0, 0, // friction
			),
		})
		body.Position = math.Vector{float32(j*constants.TileSize) + constants.TileSize/2, float32(i*constants.TileSize) + constants.TileSize}
		ctx.PhysicsComponentManager.AddComponent(entity, &physics.PhysicsComponent{Body: body})
	}

	for i := 0; i < ctx.TileMap.Height(); i++ {
		for j := 0; j < ctx.TileMap.Width(); j++ {
			if fixture, ok := ctx.TileMap.GetFixture(i, j); ok {
				build(i, j, fixture.TileWidth, fixture.TileHeight)
			}
		}
	}
}
