package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAnInfectedScientistInReachOffersTakeControl(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	player, _ := carrier(t, ctx)
	require.True(t, Infect(ctx, player))
	other := patient(t, ctx)

	target, ok := InteractableFor(ctx, player)
	require.True(t, ok)
	assert.Equal(t, InteractableInfected, target.Kind)
	assert.Equal(t, other, target.Infected)
	assert.Equal(t, []Choice{{Action: ActionTakeControl, Enabled: true}}, Choices(ctx, player, target))
	assert.Equal(t, "Take control", ActionTakeControl.Label())
	assert.True(t, target.Same(target))

	require.True(t, Interact(ctx, player, target, ActionTakeControl))
	controlled, ok := ctx.Controlled()
	require.True(t, ok)
	assert.Equal(t, other, controlled)

	// The body that was left is now the one to be switched back to
	target, ok = InteractableFor(ctx, other)
	require.True(t, ok)
	assert.Equal(t, InteractableInfected, target.Kind)
	assert.Equal(t, player, target.Infected)
}

func TestOnlyAnInfectedScientistThatIsUpIsOffered(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	player, _ := carrier(t, ctx)
	other := otherScientist(ctx)

	_, ok := InteractableFor(ctx, player)
	assert.False(t, ok, "a scientist that is not infected is nothing to work at")

	require.True(t, Infect(ctx, other))
	target, ok := InteractableFor(ctx, player)
	require.True(t, ok)
	assert.Equal(t, other, target.Infected)

	newHealthSystem(ctx).Init()
	Damage(ctx, other, 1000)
	_, ok = InteractableFor(ctx, player)
	assert.False(t, ok, "a fallen one is not either")
}

func TestTakeControlIsDisabledFromTheWheelOfTheRover(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	player, _ := carrier(t, ctx)
	patient(t, ctx)

	rover := CreateRover(ctx, maps.TileCenter(4, 3))
	require.True(t, EnterRover(ctx, player, rover))

	target, ok := InteractableInReachOf(ctx, player)
	require.True(t, ok)
	assert.Equal(t, InteractableRover, target.Kind, "the driver has the rover in reach and nothing else")

	infected := Interactable{Kind: InteractableInfected, Infected: ctx.NpcCollection.Entities()[0]}
	assert.Equal(t, []Choice{{Action: ActionTakeControl, Enabled: false}}, Choices(ctx, player, infected))
	assert.False(t, Interact(ctx, player, infected, ActionTakeControl))
}
