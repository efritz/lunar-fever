package level

import (
	"fmt"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPlaceBaseHasNobody(t *testing.T) {
	level := Default()
	ctx := world.New(level.TileMap, navmesh.Construct(level.TileMap))
	assert.Empty(t, PlaceBase(ctx, level))

	assert.Empty(t, ctx.PlayerCollection.Entities())
	assert.Empty(t, ctx.NpcCollection.Entities())
	assert.Len(t, ctx.RoverCollection.Entities(), len(level.Rovers))
}

func TestPopulate(t *testing.T) {
	level := Default()
	ctx := world.New(level.TileMap, navmesh.Construct(level.TileMap))
	Populate(ctx, level)

	position := func(index int) math.Vector {
		entities := ctx.PhysicsCollection.Entities()
		require.Greater(t, len(entities), index)
		component, ok := ctx.PhysicsComponentManager.GetComponent(entities[index])
		require.True(t, ok)
		return component.Body.Position
	}

	// The player comes first, then the npcs in the order the level lists them, then the robots, then
	// the rovers
	players := ctx.PlayerCollection.Entities()
	require.Len(t, players, 1)
	assert.Equal(t, ctx.PhysicsCollection.Entities()[0], players[0])
	assert.Equal(t, level.Player, position(0))

	carried := 0
	npcs := ctx.NpcCollection.Entities()
	require.Len(t, npcs, len(level.Npcs)+len(level.Robots), "the npcs and the robots walk by themselves")
	for i, spawn := range level.Npcs {
		assert.Equal(t, spawn.Position, position(1+i), "npc %d", i)

		path, ok := npc.NewComponents(ctx).GetComponent(npcs[i])
		require.True(t, ok)
		assert.Equal(t, spawn.Behavior, path.Behavior, "npc %d", i)

		// What an npc starts with is in its inventory, and nowhere in the world
		inventory, ok := ctx.InventoryComponentManager.GetComponent(npcs[i])
		require.True(t, ok)
		require.Len(t, inventory.Items(), 1+len(spawn.Carries), "npc %d: its badge, then what it carries", i)
		badge, ok := ctx.ObjectComponentManager.GetComponent(inventory.Items()[0])
		require.True(t, ok)
		identity, ok := ctx.IdentityComponentManager.GetComponent(npcs[i])
		require.True(t, ok, "npc %d is named", i)
		assert.Equal(t, &world.ObjectComponent{Kind: world.ObjectBadge, Carried: true, Role: spawn.Role, IssuedTo: identity.Initial()}, badge, "npc %d", i)
		for j, kind := range spawn.Carries {
			object, ok := ctx.ObjectComponentManager.GetComponent(inventory.Items()[1+j])
			require.True(t, ok)
			assert.Equal(t, &world.ObjectComponent{Kind: kind, Carried: true}, object, "npc %d", i)
			assert.False(t, ctx.PhysicsComponentManager.HasComponent(inventory.Items()[1+j]))
		}
		carried += 1 + len(spawn.Carries)
	}
	assert.NotZero(t, carried, "some npc of the default level has something on it")

	require.NotEmpty(t, level.Robots)
	for i, robot := range level.Robots {
		assert.Equal(t, robot, position(1+len(level.Npcs)+i), "robot %d", i)
		assert.True(t, ctx.IsRobot(npcs[len(level.Npcs)+i]), "robot %d", i)
	}
	occupants := 1 + len(level.Npcs) + len(level.Robots)

	rovers := ctx.RoverCollection.Entities()
	require.Len(t, rovers, len(level.Rovers))
	for i, rover := range level.Rovers {
		assert.Equal(t, rover, position(occupants+i), "rover %d", i)
	}

	// Then the bodies of the map, and last the objects
	bodies := ctx.PhysicsCollection.Entities()[occupants+len(level.Rovers):]
	require.Greater(t, len(bodies), len(level.Objects))

	walls := bodies[:len(bodies)-len(level.Objects)]
	for _, entity := range walls {
		component, ok := ctx.PhysicsComponentManager.GetComponent(entity)
		require.True(t, ok)
		assert.Contains(t, []string{constants.KindWall, constants.KindDoor, constants.KindBench}, component.Body.Name)
	}
	assert.NotEmpty(t, walls)

	require.NotEmpty(t, level.Objects)
	// The canisters that suits are fitted with are made with them, and are on no floor
	var lying []entity.Entity
	for _, object := range ctx.ObjectCollection.Entities()[carried:] {
		if ctx.PhysicsComponentManager.HasComponent(object) {
			lying = append(lying, object)
		}
	}
	assert.Equal(t, bodies[len(walls):], lying, "the objects made last are the ones on the floor")
	for i, spawn := range level.Objects {
		assert.Equal(t, spawn.Position, position(occupants+len(level.Rovers)+len(walls)+i), "object %d", i)

		object, ok := ctx.ObjectComponentManager.GetComponent(lying[i])
		require.True(t, ok)
		assert.Equal(t, spawn.Kind, object.Kind, "object %d", i)
	}
}

func TestDefaultLevelStartsEveryoneOnTheMesh(t *testing.T) {
	level := Default()
	mesh := navmesh.NewMesh(navmesh.Construct(level.TileMap))

	closest, ok := mesh.ClosestPoint(level.Player)
	require.True(t, ok)
	assert.InDelta(t, 0, closest.Sub(level.Player).Len(), 1e-3, "the player starts on the floor")

	for i, spawn := range level.Npcs {
		closest, ok := mesh.ClosestPoint(spawn.Position)
		require.True(t, ok)
		assert.InDelta(t, 0, closest.Sub(spawn.Position).Len(), 1e-3, "npc %d starts on the floor", i)
	}

	// An object lies where a scientist can walk to it, with the whole of it on the floor
	// that the mesh covers: clear of the walls, and not under anybody.
	for i, spawn := range level.Objects {
		closest, ok := mesh.ClosestPoint(spawn.Position)
		require.True(t, ok)
		assert.InDelta(t, 0, closest.Sub(spawn.Position).Len(), 1e-3, "object %d lies on the floor", i)

		assert.Greater(t, spawn.Position.Sub(level.Player).Len(), 2*constants.AgentRadius, "object %d is not under the player", i)
		for j, other := range level.Npcs {
			assert.Greater(t, spawn.Position.Sub(other.Position).Len(), 2*constants.AgentRadius, "object %d is not under npc %d", i, j)
		}
	}
}

// The furniture of the default map leaves a way from the player to everyone and everything:
// each room can still be crossed, and each doorway got to.
func TestDefaultLevelCanBeWalkedAcrossWithItsFurniture(t *testing.T) {
	level := Default()
	mesh := navmesh.NewMesh(navmesh.Construct(level.TileMap))

	fixtures := 0
	for row := 0; row < level.TileMap.Height(); row++ {
		for col := 0; col < level.TileMap.Width(); col++ {
			if _, ok := level.TileMap.GetFixture(row, col); ok {
				fixtures++
			}
		}
	}
	require.Greater(t, fixtures, 0, "the default map has furniture")

	reaches := func(name string, to math.Vector) {
		length, ok := mesh.Walk(level.Player, to, nil)
		assert.True(t, ok, "%s can be walked to from the player", name)
		assert.Greater(t, length, float32(0), name)
	}

	for i, spawn := range level.Npcs {
		reaches(fmt.Sprintf("npc %d", i), spawn.Position)
	}
	for i, spawn := range level.Objects {
		reaches(fmt.Sprintf("object %d", i), spawn.Position)
	}
	for i, rover := range level.Rovers {
		reaches(fmt.Sprintf("rover %d", i), rover)
	}
}

// A map with nothing placed on it has the player, where they start on the default map, and
// nobody and nothing else.
func TestEditedLevel(t *testing.T) {
	tileMap := maps.NewTileMap(4, 4)
	level := edited(tileMap, nil)

	assert.Same(t, tileMap, level.TileMap)
	assert.Equal(t, Default().Player, level.Player)
	assert.Empty(t, level.Rovers)
	assert.Empty(t, level.Npcs)
	assert.Empty(t, level.Objects)

	w := world.New(tileMap, navmesh.Construct(tileMap))
	Populate(w, level)
	assert.Len(t, w.PlayerCollection.Entities(), 1)
	assert.Empty(t, w.RoverCollection.Entities())
	assert.Empty(t, w.NpcCollection.Entities())
}

// The player, the rovers, and the npcs of a map from the editor are where they were placed
// on it, each in the middle of its tile.
func TestEditedLevelHasWhoWasPlacedOnItsMap(t *testing.T) {
	tileMap := maps.NewTileMap(8, 6)
	for row := 1; row <= 3; row++ {
		for col := 1; col <= 6; col++ {
			tileMap.AddFloor(row, col)
		}
	}

	at := func(kind maps.ItemKind, row, col int) maps.Item {
		return maps.Item{Kind: kind, Tile: maps.Tile{Row: row, Col: col}}
	}
	level := edited(tileMap, maps.NewItems(
		at(maps.ItemNpc, 1, 5),
		at(maps.ItemPlayer, 2, 2),
		at(maps.ItemRover, 3, 5),
		at(maps.ItemRover, 3, 2),
		at(maps.ItemNpc, 1, 1),
		at(maps.ItemNpc, 5, 5),
		at(maps.ItemCharge, 3, 1),
		at(maps.ItemRobot, 2, 4),
	))

	assert.Equal(t, maps.TileCenter(2, 2), level.Player)
	assert.Equal(t, []math.Vector{maps.TileCenter(3, 5), maps.TileCenter(3, 2)}, level.Rovers, "every rover, in the order placed")
	assert.Equal(t, []npc.Spawn{{Position: maps.TileCenter(1, 5)}, {Position: maps.TileCenter(1, 1)}}, level.Npcs,
		"in the order they were placed, without the one that is not on floor")
	assert.Equal(t, []ObjectSpawn{{Kind: world.ObjectCharge, Position: maps.TileCenter(3, 1)}}, level.Objects)
	assert.Equal(t, []math.Vector{maps.TileCenter(2, 4)}, level.Robots)

	w := world.New(tileMap, navmesh.Construct(tileMap))
	Populate(w, level)
	assert.Len(t, w.PlayerCollection.Entities(), 1)
	assert.True(t, w.Infected(w.PlayerCollection.Entities()[0]), "the player is patient zero")
	assert.Len(t, w.RoverCollection.Entities(), 2)
	assert.Len(t, w.NpcCollection.Entities(), 3, "the npcs and the robot")
	assert.Len(t, w.RobotCollection.Entities(), 1)
	assert.Equal(t, world.Hosts{Infected: 1, Uninfected: 2}, w.Hosts(), "patient zero, and the npcs, and not the robot")
}

// The objects of a map from the editor are the items placed on it, each in the middle of
// its tile, and one that the tiles have changed under is left out.
func TestEditedLevelHasTheItemsOfItsMap(t *testing.T) {
	tileMap := maps.NewTileMap(6, 6)
	for col := 1; col <= 4; col++ {
		tileMap.AddFloor(1, col)
	}

	level := edited(tileMap, maps.NewItems(
		maps.Item{Kind: maps.ItemCharge, Tile: maps.Tile{Row: 1, Col: 3}},
		maps.Item{Kind: maps.ItemCharge, Tile: maps.Tile{Row: 4, Col: 4}},
		maps.Item{Kind: maps.ItemCharge, Tile: maps.Tile{Row: 1, Col: 1}},
	))

	assert.Equal(t, []ObjectSpawn{
		{Kind: world.ObjectCharge, Position: math.Vector{X: 3*64 + 32, Y: 64 + 32}},
		{Kind: world.ObjectCharge, Position: math.Vector{X: 64 + 32, Y: 64 + 32}},
	}, level.Objects, "in the order they were placed, without the one that is not on floor")

	w := world.New(tileMap, navmesh.Construct(tileMap))
	Populate(w, level)
	assert.Len(t, w.ObjectCollection.Entities(), 2)
}

// An air lock placed on a map is the room of its tile, when that room has two doorways, and a
// problem that is told, and not a game that does not start, when it has not.
func TestEditedLevelMakesTheAirLocksOfItsMap(t *testing.T) {
	tileMap := maps.NewAirLockTestMap()
	at := func(row, col int) maps.Item {
		return maps.Item{Kind: maps.ItemAirLock, Tile: maps.Tile{Row: row, Col: col}}
	}

	level := edited(tileMap, maps.NewItems(at(2, 4), at(2, 1), at(0, 0)))
	assert.Equal(t, []maps.Tile{{Row: 2, Col: 4}, {Row: 2, Col: 1}}, level.AirLocks, "without the one that is not on floor")

	w := world.New(tileMap, navmesh.Construct(tileMap))
	problems := Populate(w, level)

	require.Len(t, w.AirLocks(), 1)
	assert.Equal(t, maps.Tile{Row: 2, Col: 4}, w.AirLocks()[0].Tile)
	require.Len(t, problems, 1)
	assert.ErrorContains(t, problems[0], "row 2 and column 1")

	// An air lock has no body, and no entity is made for it
	plain := world.New(maps.NewAirLockTestMap(), navmesh.Construct(tileMap))
	Populate(plain, edited(maps.NewAirLockTestMap(), nil))
	assert.Len(t, w.PhysicsCollection.Entities(), len(plain.PhysicsCollection.Entities()))
}

// A switch placed on a map is paired with the doorway nearest it, and one with no doorway near
// is a problem that is told, and not a game that does not start.
func TestEditedLevelMakesTheSwitchesOfItsMap(t *testing.T) {
	tileMap := maps.NewAirLockTestMap()
	at := func(row, col int) maps.Item {
		return maps.Item{Kind: maps.ItemSwitch, Tile: maps.Tile{Row: row, Col: col}}
	}

	level := edited(tileMap, maps.NewItems(at(1, 3), at(0, 0), at(1, 6)))
	assert.Equal(t, []maps.Tile{{Row: 1, Col: 3}, {Row: 1, Col: 6}}, level.Switches, "without the one that is not on floor")

	w := world.New(tileMap, navmesh.Construct(tileMap))
	assert.Empty(t, Populate(w, level))
	assert.Len(t, w.Switches(), 2)
}

// A rover door placed on a map makes the doorway beside its tile one, and a tile with no door on
// its edges is a problem that is told.
func TestEditedLevelMakesTheRoverDoorsOfItsMap(t *testing.T) {
	tileMap := maps.NewAirLockTestMap()
	at := func(row, col int) maps.Item {
		return maps.Item{Kind: maps.ItemRoverDoor, Tile: maps.Tile{Row: row, Col: col}}
	}

	level := edited(tileMap, maps.NewItems(at(2, 3), at(1, 1)))
	assert.Equal(t, []maps.Tile{{Row: 2, Col: 3}, {Row: 1, Col: 1}}, level.RoverDoors)

	w := world.New(tileMap, navmesh.Construct(tileMap))
	problems := Populate(w, level)
	require.Len(t, problems, 1, "the tile that has no door beside it")
	assert.Contains(t, problems[0].Error(), "no door stands on an edge")
	assert.Len(t, w.RoverDoors(), 1)

	assert.Len(t, Problems(level), 1, "the editor is told the same")
}

// A case, a badge, and a keycard of a map lie on the floor of a game on it, in the order placed,
// as objects.
func TestEditedLevelPlacesCasesBadgesAndKeycardsAsObjects(t *testing.T) {
	tileMap := maps.NewTestMap()
	at := func(kind maps.ItemKind, col int) maps.Item {
		return maps.Item{Kind: kind, Tile: maps.Tile{Row: 1, Col: col}}
	}

	level := edited(tileMap, maps.NewItems(at(maps.ItemKeycard, 1), at(maps.ItemCase, 2), at(maps.ItemBadge, 3)))
	assert.Equal(t, []ObjectSpawn{
		{Kind: world.ObjectKeycard, Position: maps.TileCenter(1, 1)},
		{Kind: world.ObjectCase, Position: maps.TileCenter(1, 2)},
		{Kind: world.ObjectBadge, Position: maps.TileCenter(1, 3)},
	}, level.Objects)

	w := world.New(tileMap, navmesh.Construct(tileMap))
	assert.Empty(t, PlaceBase(w, level))
	assert.Len(t, w.ObjectCollection.Entities(), 3)
}

// A crate of a map lies on the floor of a game on it as a large object.
func TestEditedLevelPlacesACrateAsALargeObject(t *testing.T) {
	tileMap := maps.NewTestMap()
	level := edited(tileMap, maps.NewItems(maps.Item{Kind: maps.ItemCrate, Tile: maps.Tile{Row: 1, Col: 1}}))
	assert.Equal(t, []ObjectSpawn{{Kind: world.ObjectCrate, Position: maps.TileCenter(1, 1)}}, level.Objects)

	w := world.New(tileMap, navmesh.Construct(tileMap))
	assert.Empty(t, PlaceBase(w, level))
	require.Len(t, w.ObjectCollection.Entities(), 1)
}

// The default level has two crates, on the walk of the garage.
func TestDefaultLevelHasTwoCratesByTheBays(t *testing.T) {
	var crates []ObjectSpawn
	for _, spawn := range Default().Objects {
		if spawn.Kind == world.ObjectCrate {
			crates = append(crates, spawn)
		}
	}

	require.Len(t, crates, 2)
	for _, crate := range crates {
		assert.Less(t, crate.Position.Y, maps.TileCenter(defaultBayRow, 0).Y, "north of the rovers")
	}
}

// A surface item makes its room start with no air, where the same room without one starts full
// and empties through its hole, and one in a room with no hole is a problem that is told.
func TestEditedLevelStartsTheRoomOfASurfaceWithNoAir(t *testing.T) {
	holed := maps.NewTestMap()
	holed.SetEdge(0, 1, maps.SouthEdge, maps.EdgeOpen)
	surface := func(row, col int) maps.Item {
		return maps.Item{Kind: maps.ItemSurface, Tile: maps.Tile{Row: row, Col: col}}
	}
	pressure := func(w *world.World) float64 { return float64(w.RoomState(w.Rooms.At(1, 1)).Pressure) }

	without := edited(holed, maps.NewItems())
	assert.Empty(t, without.Outdoors)
	w := world.New(holed, navmesh.Construct(holed))
	assert.Empty(t, PlaceBase(w, without))
	assert.InDelta(t, 1, pressure(w), 0.001, "a room with a hole starts full without the item")

	with := edited(holed, maps.NewItems(surface(1, 1), surface(0, 0)))
	assert.Equal(t, []maps.Tile{{Row: 1, Col: 1}}, with.Outdoors, "without the one that is not on floor")
	w = world.New(holed, navmesh.Construct(holed))
	assert.Empty(t, PlaceBase(w, with))
	assert.Zero(t, pressure(w))

	sealed := maps.NewTestMap()
	problems := PlaceBase(world.New(sealed, navmesh.Construct(sealed)), edited(sealed, maps.NewItems(surface(1, 1))))
	require.Len(t, problems, 1)
	assert.ErrorAs(t, problems[0], &world.OutdoorsProblem{})
}

// The vent ends of a map are joined by the links they hold, and one with none is a problem that
// is told.
func TestEditedLevelJoinsTheVentEndsByTheirLinks(t *testing.T) {
	tileMap := maps.NewAirLockTestMap()
	at := func(row, col int) maps.Item {
		return maps.Item{Kind: maps.ItemVent, Tile: maps.Tile{Row: row, Col: col}}
	}

	items := maps.NewItems(at(2, 1), at(2, 4), at(2, 5), at(2, 2), at(2, 3))
	require.True(t, items.Join(maps.Tile{Row: 2, Col: 1}, maps.Tile{Row: 2, Col: 5}))
	require.True(t, items.Join(maps.Tile{Row: 2, Col: 4}, maps.Tile{Row: 2, Col: 2}))

	level := edited(tileMap, items)
	assert.Equal(t, [][2]maps.Tile{
		{{Row: 2, Col: 1}, {Row: 2, Col: 5}},
		{{Row: 2, Col: 4}, {Row: 2, Col: 2}},
	}, level.Vents, "not in the order placed: by what is joined")
	assert.Equal(t, []maps.Tile{{Row: 2, Col: 3}}, level.LooseVents)

	problems := Populate(world.New(tileMap, navmesh.Construct(tileMap)), level)
	require.Len(t, problems, 1)
	assert.ErrorContains(t, problems[0], "row 2 and column 3")

	apart := edited(tileMap, maps.NewItems(at(2, 1), at(2, 4)))
	assert.Empty(t, apart.Vents)
	assert.Equal(t, []maps.Tile{{Row: 2, Col: 1}, {Row: 2, Col: 4}}, apart.LooseVents, "ends that are not joined are not joined by being placed")
}

// A receiving locker and a terminal of a map are set pieces of a game on it, each on the tile it
// was placed on, in the order placed, and neither is an object or an npc.
func TestEditedLevelPlacesLockersAndTerminals(t *testing.T) {
	tileMap := maps.NewTestMap()
	at := func(kind maps.ItemKind, col int) maps.Item {
		return maps.Item{Kind: kind, Tile: maps.Tile{Row: 1, Col: col}}
	}

	level := edited(tileMap, maps.NewItems(at(maps.ItemTerminal, 1), at(maps.ItemLocker, 2), at(maps.ItemLocker, 3)))
	assert.Equal(t, []maps.Tile{{Row: 1, Col: 2}, {Row: 1, Col: 3}}, level.Lockers)
	assert.Equal(t, []maps.Tile{{Row: 1, Col: 1}}, level.Terminals)
	assert.Empty(t, level.Objects)

	w := world.New(tileMap, navmesh.Construct(tileMap))
	assert.Empty(t, Populate(w, level))
	assert.Len(t, w.Lockers(), 2)
	assert.Len(t, w.Terminals(), 1)
	assert.Empty(t, w.ObjectCollection.Entities())
	assert.Empty(t, Problems(level), "and the editor's check of the map is as clean")
}

// A rack of a map is a set piece that starts with a suit hung on it, and shares its tile rule
// with the lockers and terminals.
func TestEditedLevelPlacesRacksWithASuitOnEach(t *testing.T) {
	tileMap := maps.NewTestMap()
	at := func(kind maps.ItemKind, col int) maps.Item {
		return maps.Item{Kind: kind, Tile: maps.Tile{Row: 1, Col: col}}
	}

	level := edited(tileMap, maps.NewItems(at(maps.ItemRack, 1), at(maps.ItemLocker, 2)))
	assert.Equal(t, []maps.Tile{{Row: 1, Col: 1}}, level.Racks)

	w := world.New(tileMap, navmesh.Construct(tileMap))
	assert.Empty(t, Populate(w, level))
	require.Len(t, w.Lockers(), 2)
	assert.True(t, w.Lockers()[1].Rack)
	assert.Len(t, w.LockerHolds(level.Racks[0]), 1)
	assert.Empty(t, w.LockerHolds(level.Lockers[0]))
}

// edited is Edited for a test of what the map places other than the player: it leaves the player
// as if one were placed, which a map from the editor says if none is.
func edited(tileMap *maps.TileMap, items *maps.Items) Level {
	level := Edited(tileMap, items)
	level.PlayerUnplaced = false

	return level
}

func TestEditedLevelSaysWhenNoPlayerIsPlaced(t *testing.T) {
	tileMap := maps.NewAirLockTestMap()

	level := Edited(tileMap, maps.NewItems())
	assert.True(t, level.PlayerUnplaced)
	require.Len(t, Problems(level), 1)
	assert.ErrorContains(t, Problems(level)[0], "no player is placed")

	placed := Edited(tileMap, maps.NewItems(maps.Item{Kind: maps.ItemPlayer, Tile: maps.Tile{Row: 1, Col: 1}}))
	assert.False(t, placed.PlayerUnplaced)
	assert.Equal(t, maps.TileCenter(1, 1), placed.Player)
	assert.Empty(t, Problems(placed))
}

// The default level has a rack of suits by each of its air locks, on the side of the base, each
// with a suit hung on it, and no suit lies on a floor.
func TestDefaultMapHasARackOfSuitsBesideEachAirLock(t *testing.T) {
	for _, spawn := range Default().Objects {
		assert.NotEqual(t, world.ObjectSuit, spawn.Kind, "a suit hangs on a rack")
	}

	ctx, level := populatedDefault(t)
	require.Len(t, level.Racks, len(defaultAirLocks))
	for i, rack := range level.Racks {
		position := maps.TileCenter(rack.Row, rack.Col)
		lock := maps.TileCenter(defaultAirLocks[i].Row, defaultAirLocks[i].Col)
		assert.Less(t, position.Y, lock.Y, "north of the air lock, on the side of the base")
		assert.Less(t, lock.Sub(position).Len(), float32(4*64), "and near it")
		assert.Len(t, ctx.LockerHolds(rack), 1, "with a suit on it")
	}
}

// A level places the routines of its roles, and says of a stop that is not on floor, as it does of
// a locker, and the editor's check of the map says the same.
func TestALevelPlacesItsRoutinesAndTellsOfAStopInAWall(t *testing.T) {
	tileMap := maps.NewTestMap()
	stop := func(row, col int) world.Step {
		return world.Step{Stop: world.Stop{Name: "stop", Tile: maps.Tile{Row: row, Col: col}}}
	}
	handler := func(steps ...world.Step) Level {
		return Level{TileMap: tileMap, Player: defaultPlayerSpawn, Routines: []world.Routine{{Role: world.RoleFreightHandler, Steps: steps}}}
	}

	w := world.New(tileMap, navmesh.Construct(tileMap))
	assert.Empty(t, Populate(w, handler(stop(1, 9), stop(4, 9))))
	_, ok := w.RoutineOf(world.RoleFreightHandler)
	assert.True(t, ok)

	w = world.New(tileMap, navmesh.Construct(tileMap))
	problems := Populate(w, handler(stop(0, 0)))
	require.Len(t, problems, 1)
	assert.ErrorContains(t, problems[0], "not floor")
	assert.Len(t, Problems(handler(stop(0, 0))), 1)
	_, ok = w.RoutineOf(world.RoleFreightHandler)
	assert.False(t, ok)
}
