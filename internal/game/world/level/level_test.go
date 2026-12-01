package level

import (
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

	// The player comes first, then the npcs in the order the level lists them, then the rover
	players := ctx.PlayerCollection.Entities()
	require.Len(t, players, 1)
	assert.Equal(t, ctx.PhysicsCollection.Entities()[0], players[0])
	assert.Equal(t, level.Player, position(0))

	carried := 0
	npcs := ctx.NpcCollection.Entities()
	require.Len(t, npcs, len(level.Npcs))
	for i, spawn := range level.Npcs {
		assert.Equal(t, spawn.Position, position(1+i), "npc %d", i)

		path, ok := npc.NewComponents(ctx).GetComponent(npcs[i])
		require.True(t, ok)
		assert.Equal(t, spawn.Behavior, path.Behavior, "npc %d", i)

		// What an npc starts with is in its inventory, and nowhere in the world
		inventory, ok := ctx.InventoryComponentManager.GetComponent(npcs[i])
		require.True(t, ok)
		require.Len(t, inventory.Items, len(spawn.Carries), "npc %d", i)
		for j, kind := range spawn.Carries {
			object, ok := ctx.ObjectComponentManager.GetComponent(inventory.Items[j])
			require.True(t, ok)
			assert.Equal(t, &world.ObjectComponent{Kind: kind, Carried: true, Carrier: npcs[i]}, object, "npc %d", i)
			assert.False(t, ctx.PhysicsComponentManager.HasComponent(inventory.Items[j]))
		}
		carried += len(spawn.Carries)
	}
	assert.NotZero(t, carried, "some npc of the default level has something on it")

	rovers := ctx.RoverCollection.Entities()
	require.Len(t, rovers, 1)
	assert.Equal(t, level.Rover, position(1+len(level.Npcs)))

	// Then the bodies of the map, and last the objects
	bodies := ctx.PhysicsCollection.Entities()[2+len(level.Npcs):]
	require.Greater(t, len(bodies), len(level.Objects))

	walls := bodies[:len(bodies)-len(level.Objects)]
	for _, entity := range walls {
		component, ok := ctx.PhysicsComponentManager.GetComponent(entity)
		require.True(t, ok)
		assert.Contains(t, []string{constants.KindWall, constants.KindDoor, constants.KindBench}, component.Body.Name)
	}
	assert.NotEmpty(t, walls)

	require.NotEmpty(t, level.Objects)
	lying := ctx.ObjectCollection.Entities()[carried:]
	assert.Equal(t, bodies[len(walls):], lying, "the objects made last are the ones on the floor")
	for i, spawn := range level.Objects {
		assert.Equal(t, spawn.Position, position(2+len(level.Npcs)+len(walls)+i), "object %d", i)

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

func TestEditedLevel(t *testing.T) {
	tileMap := maps.NewTileMap(4, 4)
	level := Edited(tileMap, nil)

	assert.Same(t, tileMap, level.TileMap)
	assert.Equal(t, Default().Player, level.Player)
	assert.Equal(t, Default().Rover, level.Rover)
	assert.Len(t, level.Npcs, 1)
	assert.Empty(t, level.Objects, "a map with no items placed on it has no objects")
}

// The objects of a map from the editor are the items placed on it, each in the middle of
// its tile, and one that the tiles have changed under is left out.
func TestEditedLevelHasTheItemsOfItsMap(t *testing.T) {
	tileMap := maps.NewTileMap(6, 6)
	for col := 1; col <= 4; col++ {
		tileMap.AddFloor(1, col)
	}

	level := Edited(tileMap, maps.NewItems(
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
