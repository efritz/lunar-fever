package world

import (
	stdmath "math"
	"testing"

	"github.com/efritz/lunar-fever/internal/game/world/motes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLaunchSendsASporeTheWayTheScientistFaces(t *testing.T) {
	ctx, player := testWorld(t)
	require.True(t, Infect(ctx, player))

	physicsComponent, _ := ctx.PhysicsComponentManager.GetComponent(player)
	physicsComponent.Body.SetOrient(float32(stdmath.Pi / 2)) // a body faces up at no rotation, so this is east

	require.True(t, CanLaunch(ctx, player))
	require.True(t, Launch(ctx, player))

	require.Len(t, ctx.Motes.Spores(), 1)
	spore := ctx.Motes.Spores()[0]
	assert.InDelta(t, 0, spore.Vel.Y, 0.5, "it goes the way the body faces")
	assert.Greater(t, spore.Vel.X, float32(0))
	assert.InDelta(t, ctx.Motes.Tuning().SporeSpeed, spore.Vel.Len(), 0.5)
	assert.InDelta(t, motes.SporeReach, spore.Pos.Sub(physicsComponent.Body.Position).Len(), 0.5, "from the front of the body")
	assert.Equal(t, SporeCooldownMs, SporeCooldown(ctx))
}

func TestLaunchRefusesWhatItShould(t *testing.T) {
	ctx, player := testWorld(t)

	assert.False(t, Launch(ctx, player), "a scientist who is not infected launches nothing")
	require.True(t, Infect(ctx, player))

	rover := CreateRover(ctx, v(400, 400))
	require.True(t, EnterRover(ctx, player, rover))
	assert.False(t, Launch(ctx, player), "nor one at the wheel")
	require.True(t, ExitRover(ctx, rover))

	require.True(t, Launch(ctx, player))
	assert.False(t, Launch(ctx, player), "a launch waits out the cooldown")
	assert.Len(t, ctx.Motes.Spores(), 1)

	other := patient(t, ctx)
	assert.False(t, Launch(ctx, other), "and the world waits it out for everyone")

	ctx.sporeCooldownMs = 0
	newHealthSystem(ctx).Init()
	Damage(ctx, player, 1000)
	assert.False(t, Launch(ctx, player), "the dead launch nothing")
	assert.Len(t, ctx.Motes.Spores(), 1)
}

func TestSporeCooldownRunsOutInTheSameTimeForAnyUpdateLength(t *testing.T) {
	for _, step := range []int64{8, 16, 50} {
		ctx, player := testWorld(t)
		require.True(t, Infect(ctx, player))
		require.True(t, Launch(ctx, player))

		s := NewMotesSystem(ctx)

		elapsed := int64(0)
		for ; SporeCooldown(ctx) > 0; elapsed += step {
			assert.False(t, CanLaunch(ctx, player))
			s.Process(step)
		}

		assert.GreaterOrEqual(t, elapsed, SporeCooldownMs, "step %d", step)
		assert.Less(t, elapsed, SporeCooldownMs+step+1, "step %d", step)
		assert.True(t, Launch(ctx, player), "step %d", step)
	}
}
