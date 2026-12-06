package systems_test

import (
	"slices"
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/level"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
	"github.com/efritz/lunar-fever/internal/game/world/systems"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The default level is played as the game starts it, for ten seconds. Every rover is where it
// was parked, though the surface they are on is a room open to the sky, and nobody has been
// hurt or has fallen, and the game has neither been won nor lost.
func TestDefaultLevelIsAtRestAfterTenSeconds(t *testing.T) {
	defaultLevel := level.Default()
	ctx := world.New(defaultLevel.TileMap, navmesh.Construct(defaultLevel.TileMap))
	manager := system.NewManager()
	systems.Add(manager, ctx)
	require.Empty(t, level.Populate(ctx, defaultLevel))
	manager.Init()

	rovers := ctx.RoverCollection.Entities()
	require.Len(t, rovers, len(defaultLevel.Rovers))

	for elapsed := int64(0); elapsed < 10000; elapsed += constants.StepMs {
		manager.Process(constants.StepMs)
	}

	surface := ctx.Rooms.AtPoint(defaultLevel.Rovers[0])
	for i, rover := range rovers {
		roverPhysics, ok := ctx.PhysicsComponentManager.GetComponent(rover)
		require.True(t, ok)
		assert.Equal(t, defaultLevel.Rovers[i], roverPhysics.Body.Position, "nothing pushed rover %d from where it was parked", i)

		bounds := roverPhysics.Body.CoverBound()
		assert.Equal(t, surface, ctx.Rooms.AtPoint(bounds.Min), "rover %d is on the surface, to its corners", i)
		assert.Equal(t, surface, ctx.Rooms.AtPoint(bounds.Max), "rover %d is on the surface, to its corners", i)
	}
	assert.Zero(t, ctx.RoomState(surface).Pressure)

	hosts := ctx.Hosts()
	assert.Zero(t, hosts.Dead)
	assert.Equal(t, world.Playing, ctx.Outcome(), "there are scientists to infect and the player is infected")
	assert.Equal(t, len(defaultLevel.Npcs)+1, hosts.Total())

	for _, scientist := range ctx.ScientistCollection.Entities() {
		health, ok := ctx.HealthComponentManager.GetComponent(scientist)
		require.True(t, ok)
		assert.Equal(t, health.MaxHealth, health.Health, "everyone is whole in a base with air")
	}
}

// populatedDefaultLevel is the default level played by every system, as the game starts it.
func populatedDefaultLevel(t *testing.T) (*world.World, *system.Manager, level.Level) {
	t.Helper()

	defaultLevel := level.Default()
	ctx := world.New(defaultLevel.TileMap, navmesh.Construct(defaultLevel.TileMap))
	manager := system.NewManager()
	systems.Add(manager, ctx)
	require.Empty(t, level.Populate(ctx, defaultLevel))
	manager.Init()

	return ctx, manager, defaultLevel
}

// A scientist sent from the workshop to the surface goes out through the air lock below it, and
// is out of air when it gets there. Neither doorway of an air lock is open while the other is.
func TestAScientistWalksOutThroughAnAirLockOntoTheSurface(t *testing.T) {
	ctx, manager, defaultLevel := populatedDefaultLevel(t)

	// The npcs are made in the order the level lists them
	index := slices.IndexFunc(defaultLevel.Npcs, func(spawn npc.Spawn) bool {
		return maps.TileAt(spawn.Position) == maps.Tile{Row: 31, Col: 11}
	})
	require.GreaterOrEqual(t, index, 0, "the workshop has an npc at row 31 and column 11")

	walkerEntity := ctx.NpcCollection.Entities()[index]
	walker, ok := npc.NewComponents(ctx).GetComponent(walkerEntity)
	require.True(t, ok)

	target := maps.TileCenter(41, 38)
	walker.Target = &target

	surface := ctx.Rooms.AtPoint(defaultLevel.Rovers[0])
	body, _ := ctx.PhysicsComponentManager.GetComponent(walkerEntity)
	for elapsed := int64(0); elapsed < 40000; elapsed += constants.StepMs {
		manager.Process(constants.StepMs)

		for _, lock := range ctx.AirLocks() {
			require.False(t, ctx.DoorwayOpen(lock, 0) && ctx.DoorwayOpen(lock, 1), "both doors of an air lock were open at %d ms", elapsed)
		}
	}

	assert.Equal(t, surface, ctx.Rooms.AtPoint(body.Body.Position), "it is on the surface")
	health, _ := ctx.HealthComponentManager.GetComponent(walkerEntity)
	assert.Less(t, health.Health, health.MaxHealth, "and it has been out of air")
}
