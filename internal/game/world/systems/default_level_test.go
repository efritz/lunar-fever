package systems_test

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/level"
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
