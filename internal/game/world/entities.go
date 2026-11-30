package world

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
	"github.com/efritz/lunar-fever/internal/game/maps"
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
	ctx.GroupManager.AddGroup(player, constants.KindScientist)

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
	ctx.GroupManager.AddGroup(player, constants.KindScientist)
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
	return physics.NewBody(constants.KindScientist, []physics.Fixture{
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
		kind    string // the group the entity joins and the name of its body
		w       float32
		h       float32
		iOffset float32
		jOffset float32
	}

	build := func(i, j int, edge tileEdge, opts Options) {
		entity := ctx.EntityManager.Create()
		ctx.edgeBodies[edge] = append(ctx.edgeBodies[edge], entity)
		ctx.GroupManager.AddGroup(entity, opts.kind)

		body := physics.NewBody(opts.kind, []physics.Fixture{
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
	//
	// A wall on the north or west of a tile is on the south or east edge of the tile before
	// it, which is how an edge is named.
	parameters := []struct {
		bit        maps.TileBitIndex
		dRow, dCol int
		edge       maps.TileEdge
		opts       Options
	}{
		{maps.InteriorWallNBit, -1, 0, maps.SouthEdge, Options{constants.KindWall, halfLength, halfThickness, near, halfLength}},
		{maps.InteriorWallSBit, 0, 0, maps.SouthEdge, Options{constants.KindWall, halfLength, halfThickness, far, halfLength}},
		{maps.InteriorWallWBit, 0, -1, maps.EastEdge, Options{constants.KindWall, halfThickness, halfLength, halfLength, near}},
		{maps.InteriorWallEBit, 0, 0, maps.EastEdge, Options{constants.KindWall, halfThickness, halfLength, halfLength, far}},
		{maps.DoorNBit, -1, 0, maps.SouthEdge, Options{constants.KindDoor, halfLength, halfThickness, near, halfLength}},
		{maps.DoorSBit, 0, 0, maps.SouthEdge, Options{constants.KindDoor, halfLength, halfThickness, far, halfLength}},
		{maps.DoorWBit, 0, -1, maps.EastEdge, Options{constants.KindDoor, halfThickness, halfLength, halfLength, near}},
		{maps.DoorEBit, 0, 0, maps.EastEdge, Options{constants.KindDoor, halfThickness, halfLength, halfLength, far}},
	}

	for i := 0; i < ctx.TileMap.Height(); i++ {
		for j := 0; j < ctx.TileMap.Width(); j++ {
			for _, p := range parameters {
				if ctx.TileMap.GetBit(i, j, p.bit) {
					build(i, j, tileEdge{row: i + p.dRow, col: j + p.dCol, edge: p.edge}, p.opts)
				}
			}
		}
	}
}

func createFixtures(ctx *World) {
	build := func(i, j, w, h int) {
		entity := ctx.EntityManager.Create()
		ctx.GroupManager.AddGroup(entity, constants.KindBench)

		body := physics.NewBody(constants.KindBench, []physics.Fixture{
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
