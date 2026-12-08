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
	createBoundary(ctx)
}

// CreatePlayer creates the scientist that the player controls.
func CreatePlayer(ctx *World, position math.Vector) entity.Entity {
	player := ctx.EntityManager.Create()
	ctx.TagManager.SetTag(player, constants.TagPlayer)
	ctx.GroupManager.AddGroup(player, constants.KindScientist)

	body := NewScientistBody()
	body.Position = position
	ctx.PhysicsComponentManager.AddComponent(player, &physics.PhysicsComponent{Body: body})
	ctx.InteractionComponentManager.AddComponent(player, &InteractionComponent{})
	ctx.InventoryComponentManager.AddComponent(player, &InventoryComponent{})
	ctx.HealthComponentManager.AddComponent(player, &HealthComponent{Health: 100, MaxHealth: 100})

	return player
}

// NewScientistBody returns the body of a scientist, whether the player or an npc. The
// navigation mesh and the distances npcs keep from one another are sized for this collider.
func NewScientistBody() *physics.Body {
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

// CreateRover creates a rover, facing up the screen, with nobody at its wheel.
func CreateRover(ctx *World, position math.Vector) entity.Entity {
	rover := ctx.EntityManager.Create()
	ctx.GroupManager.AddGroup(rover, constants.GroupRover)

	body := newRoverBody()
	body.Position = position
	ctx.PhysicsComponentManager.AddComponent(rover, &physics.PhysicsComponent{Body: body})
	ctx.RoverComponentManager.AddComponent(rover, &RoverComponent{Cargo: NewSlotStore(SizeLarge)})

	return rover
}

// edgeBodyShape is the body of a wall or door on one side of the tile that records it: the
// bit of the tile that says it is there, what it is, and where on the tile it stands.
type edgeBodyShape struct {
	bit  maps.TileBitIndex
	side maps.TileSide
	kind string // the group the entity joins and the name of its body
	w    float32
	h    float32

	// iOffset and jOffset are how far down and across the tile the middle of the body is.
	iOffset float32
	jOffset float32
}

// edgeBodyShapes returns the body of a wall and of a door on each side of a tile, in the
// order they are made on every tile.
func edgeBodyShapes() []edgeBodyShape {
	// A wall or door runs the length of a tile edge and sits just inside the tile it is on.
	// The navigation mesh is inset to clear these bodies.
	const (
		halfLength    = constants.TileSize / 2
		halfThickness = constants.WallHalfThickness
		near          = constants.WallInset
		far           = constants.TileSize - constants.WallInset
	)

	return []edgeBodyShape{
		{maps.InteriorWallNBit, maps.NorthSide, constants.KindWall, halfLength, halfThickness, near, halfLength},
		{maps.InteriorWallSBit, maps.SouthSide, constants.KindWall, halfLength, halfThickness, far, halfLength},
		{maps.InteriorWallWBit, maps.WestSide, constants.KindWall, halfThickness, halfLength, halfLength, near},
		{maps.InteriorWallEBit, maps.EastSide, constants.KindWall, halfThickness, halfLength, halfLength, far},
		{maps.DoorNBit, maps.NorthSide, constants.KindDoor, halfLength, halfThickness, near, halfLength},
		{maps.DoorSBit, maps.SouthSide, constants.KindDoor, halfLength, halfThickness, far, halfLength},
		{maps.DoorWBit, maps.WestSide, constants.KindDoor, halfThickness, halfLength, halfLength, near},
		{maps.DoorEBit, maps.EastSide, constants.KindDoor, halfThickness, halfLength, halfLength, far},
	}
}

// createWalls creates the body of every wall and door of the map.
//
// Bodies are made in the same order on every tile, so that entities get the same ids on
// every run.
func createWalls(ctx *World) {
	shapes := edgeBodyShapes()

	for i := 0; i < ctx.TileMap.Height(); i++ {
		for j := 0; j < ctx.TileMap.Width(); j++ {
			for _, shape := range shapes {
				if ctx.TileMap.GetBit(i, j, shape.bit) {
					createEdgeBody(ctx, i, j, shape)
				}
			}
		}
	}
}

// createEdgeBodies creates the bodies of whatever stands on one edge of the map: one on
// each of the two tiles beside it that records it. It is how a wall or door that was not
// there when the map's bodies were made comes to have them.
func createEdgeBodies(ctx *World, edge maps.EdgeRef) {
	side := edge.Edge.Side()
	nRow, nCol := side.Neighbor(edge.Row, edge.Col)

	for _, shape := range edgeBodyShapes() {
		if shape.side == side && ctx.TileMap.GetBit(edge.Row, edge.Col, shape.bit) {
			createEdgeBody(ctx, edge.Row, edge.Col, shape)
		}
		if shape.side == side.Opposite() && ctx.TileMap.GetBit(nRow, nCol, shape.bit) {
			createEdgeBody(ctx, nRow, nCol, shape)
		}
	}
}

// createEdgeBody creates the body of a wall or door on one side of the tile at (i, j).
//
// The bodies of a wall or door are kept under the edge it is on (maps.EdgeOnSide), which
// is how a breach finds them.
func createEdgeBody(ctx *World, i, j int, shape edgeBodyShape) {
	edge := maps.EdgeOnSide(maps.Tile{Row: i, Col: j}, shape.side)

	entity := ctx.EntityManager.Create()
	ctx.edgeBodies[edge] = append(ctx.edgeBodies[edge], entity)
	ctx.GroupManager.AddGroup(entity, shape.kind)

	body := physics.NewBody(shape.kind, []physics.Fixture{
		physics.NewBasicFixture(
			0, 0, shape.w, shape.h, // bounds
			0.0, 0.5, // material
			0, 0, // friction
		),
	})
	body.Position = math.Vector{float32(j*constants.TileSize) + shape.jOffset, float32(i*constants.TileSize) + shape.iOffset}
	ctx.PhysicsComponentManager.AddComponent(entity, &physics.PhysicsComponent{Body: body})

	if shape.kind == constants.KindDoor {
		ctx.DoorComponentManager.AddComponent(entity, &DoorComponent{Edge: edge})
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
		// The middle of the tiles it covers, from the one at its top left corner
		body.Position = math.Vector{
			X: float32(j*constants.TileSize) + constants.TileSize/2*float32(w),
			Y: float32(i*constants.TileSize) + constants.TileSize/2*float32(h),
		}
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
