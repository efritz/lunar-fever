package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// patientAt returns an infected scientist who is not the player, at a point.
func patientAt(t *testing.T, ctx *World, x, y float32) entity.Entity {
	t.Helper()

	scientist := patient(t, ctx)
	body, ok := ctx.PhysicsComponentManager.GetComponent(scientist)
	require.True(t, ok)
	body.Body.Position = v(x, y)

	return scientist
}

func TestSuccessorIsTheNearestInfectedScientistThatIsUp(t *testing.T) {
	ctx, player := testWorld(t)
	require.True(t, Infect(ctx, player))

	far := patientAt(t, ctx, 400, 100)
	near := patientAt(t, ctx, 200, 100)
	fallen := patientAt(t, ctx, 110, 100)
	Damage(ctx, fallen, 1000)
	uninfected := otherScientist(ctx)
	body, _ := ctx.PhysicsComponentManager.GetComponent(uninfected)
	body.Body.Position = v(105, 100)

	successor, ok := Successor(ctx, player)
	require.True(t, ok)
	assert.Equal(t, near, successor, "not the fallen nor the uninfected, which are nearer")

	Damage(ctx, near, 1000)
	successor, ok = Successor(ctx, player)
	require.True(t, ok)
	assert.Equal(t, far, successor)

	Damage(ctx, far, 1000)
	_, ok = Successor(ctx, player)
	assert.False(t, ok, "no infected scientist is up")
}

func TestSuccessorOfBodiesAsNearIsTheOneWithTheLowestID(t *testing.T) {
	ctx, player := testWorld(t)
	require.True(t, Infect(ctx, player))

	first := patientAt(t, ctx, 100, 300)
	second := patientAt(t, ctx, 300, 100)
	require.Less(t, first.ID, second.ID)

	successor, ok := Successor(ctx, player)
	require.True(t, ok)
	assert.Equal(t, first, successor)

	// Whichever of the two stands where, the lower id is chosen
	body, _ := ctx.PhysicsComponentManager.GetComponent(first)
	body.Body.Position = v(300, 100)
	body, _ = ctx.PhysicsComponentManager.GetComponent(second)
	body.Body.Position = v(100, 300)
	successor, ok = Successor(ctx, player)
	require.True(t, ok)
	assert.Equal(t, first, successor)
}

func TestThePossessionSystemMovesThePlayerOutOfABodyThatHasFallen(t *testing.T) {
	ctx, player := testWorld(t)
	require.True(t, Infect(ctx, player))
	other := patientAt(t, ctx, 200, 100)
	s := NewPossessionSystem(ctx)

	var heard []EntityPossessedEvent
	ctx.EntityPossessed.Subscribe(func(e EntityPossessedEvent) { heard = append(heard, e) })

	s.Process(16)
	assert.Empty(t, heard, "the player is up")

	Damage(ctx, player, 1000)
	s.Process(16)
	controlled, ok := ctx.Controlled()
	require.True(t, ok)
	assert.Equal(t, other, controlled)
	assert.Equal(t, []EntityPossessedEvent{{From: player, To: other}}, heard)

	Damage(ctx, other, 1000)
	s.Process(16)
	controlled, ok = ctx.Controlled()
	require.True(t, ok)
	assert.Equal(t, other, controlled, "with nobody to move into, the player stays where they fell")
	assert.Len(t, heard, 1)
}
