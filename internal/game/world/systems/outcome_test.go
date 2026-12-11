package systems_test

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/motes"
	"github.com/efritz/lunar-fever/internal/game/world/worldtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// outcomeScene is the test map with what the world says of how the game ended recorded.
type outcomeScene struct {
	*worldtest.Scene
	won, lost int
}

func newOutcomeScene() *outcomeScene {
	scene := &outcomeScene{Scene: worldtest.NewTestMapScene()}
	scene.World.GameWon.Subscribe(func(world.GameWonEvent) { scene.won++ })
	scene.World.GameLost.Subscribe(func(world.GameLostEvent) { scene.lost++ })

	return scene
}

func TestTheGameIsWonInTheUpdateTheLastHostIsInfectedAndOnce(t *testing.T) {
	scene := newOutcomeScene()
	ctx := scene.World
	player := world.CreatePlayer(ctx, maps.TileCenter(1, 1))
	require.True(t, world.Infect(ctx, player))
	actor := scene.AddNpc(maps.TileCenter(3, 3))

	scene.Run(1000)
	assert.Equal(t, world.Playing, ctx.Outcome())
	assert.Zero(t, scene.won+scene.lost, "a host is left")

	world.Emit(ctx, motes.Poison, actor.Body().Position, 1)
	scene.Run(constants.StepMs)
	require.True(t, ctx.Infected(actor.Entity))
	assert.Equal(t, 1, scene.won, "announced in the update that did it")
	assert.Zero(t, scene.lost)

	scene.Run(2000)
	assert.Equal(t, 1, scene.won, "and not again")
}

func TestTheGameIsLostWhenTheLastInfectedBodyDiesAndOnce(t *testing.T) {
	scene := newOutcomeScene()
	ctx := scene.World
	player := world.CreatePlayer(ctx, maps.TileCenter(1, 1))
	require.True(t, world.Infect(ctx, player))
	scene.AddNpc(maps.TileCenter(3, 3))

	scene.Run(1000)
	require.Zero(t, scene.won+scene.lost)

	world.Damage(ctx, player, 1000)
	scene.Run(constants.StepMs)
	assert.Equal(t, 1, scene.lost)
	assert.Zero(t, scene.won)

	scene.Run(2000)
	assert.Equal(t, 1, scene.lost, "and not again")
}

func TestTheGameGoesOnWhenTheControlledBodyDiesAndAnotherInfectedBodyIsUp(t *testing.T) {
	scene := newOutcomeScene()
	ctx := scene.World
	player := world.CreatePlayer(ctx, maps.TileCenter(1, 1))
	require.True(t, world.Infect(ctx, player))
	infected := scene.AddNpc(maps.TileCenter(3, 3))
	require.True(t, world.Infect(ctx, infected.Entity))
	scene.AddNpc(maps.TileCenter(6, 6))

	world.Damage(ctx, player, 1000)
	scene.Run(1000)
	assert.Zero(t, scene.won+scene.lost, "another infected body is up, which the player is moved into")
}

func TestAWorldWithNoScientistIsWonWhenItStarts(t *testing.T) {
	scene := newOutcomeScene()

	scene.Run(constants.StepMs)
	assert.Equal(t, 1, scene.won)
	assert.Zero(t, scene.lost)
}

// The player's body dies while every system runs: the player is moved into the nearest
// infected body that is up in the same update, and not into a nearer one that is not
// infected, and the game goes on.
func TestTheControlledBodyThatDiesIsLeftForTheNearestInfectedBody(t *testing.T) {
	scene := newOutcomeScene()
	ctx := scene.World
	player := world.CreatePlayer(ctx, maps.TileCenter(1, 1))
	require.True(t, world.Infect(ctx, player))
	scene.AddNpc(maps.TileCenter(2, 1))
	near := scene.AddNpc(maps.TileCenter(3, 3))
	require.True(t, world.Infect(ctx, near.Entity))
	far := scene.AddNpc(maps.TileCenter(6, 6))
	require.True(t, world.Infect(ctx, far.Entity))

	scene.Run(1000)
	world.Damage(ctx, player, 1000)
	scene.Run(constants.StepMs)

	controlled, ok := ctx.Controlled()
	require.True(t, ok)
	assert.Equal(t, near.Entity, controlled)
	assert.Equal(t, world.Playing, ctx.Outcome())
	assert.Zero(t, scene.won+scene.lost)
}
