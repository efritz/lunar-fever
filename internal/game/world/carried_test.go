package world

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestASuitInTheInventoryOffersItsStatesAndPutDown(t *testing.T) {
	ctx, player, suit := suited(t)
	body, _ := ctx.PhysicsComponentManager.GetComponent(player)
	require.True(t, ctx.SetRoomPressure(body.Body.Position, 1))

	target, ok := CarriedInteractable(ctx, player, suit)
	require.True(t, ok)
	assert.Equal(t, InteractableCarried, target.Kind)
	assert.Equal(t, body.Body.Position, target.Position)

	ring := func() []Choice { return Choices(ctx, player, target) }
	assert.Equal(t, []Choice{{ActionPutOn, true}, {ActionTakeOff, false}, {ActionSealHelmet, false}, {ActionOpenHelmet, false}, {ActionInstallCanister, false}, {ActionRemoveCanister, true}, {ActionPutDown, true}}, ring())

	require.True(t, Interact(ctx, player, target, ActionPutOn))
	rest(ctx, player)
	assert.Equal(t, []Choice{{ActionPutOn, false}, {ActionTakeOff, true}, {ActionSealHelmet, true}, {ActionOpenHelmet, false}, {ActionInstallCanister, false}, {ActionRemoveCanister, true}, {ActionPutDown, false}}, ring(), "a worn suit is not put down")

	require.True(t, Interact(ctx, player, target, ActionSealHelmet))
	rest(ctx, player)
	assert.Equal(t, []Choice{{ActionPutOn, false}, {ActionTakeOff, true}, {ActionSealHelmet, false}, {ActionOpenHelmet, true}, {ActionInstallCanister, false}, {ActionRemoveCanister, false}, {ActionPutDown, false}}, ring())

	require.True(t, Interact(ctx, player, target, ActionOpenHelmet))
	rest(ctx, player)
	require.True(t, Interact(ctx, player, target, ActionTakeOff))
	rest(ctx, player)
	require.True(t, Interact(ctx, player, target, ActionPutDown))
	assert.True(t, ctx.PhysicsComponentManager.HasComponent(suit), "it lies on the floor")
	_, ok = CarriedInteractable(ctx, player, suit)
	assert.False(t, ok, "and is no longer carried")
	assert.Equal(t, 2, everyObjectInOnePlace(t, ctx), "the suit and its canister")
}

func TestACarriedObjectOffersOnlyPutDown(t *testing.T) {
	ctx, player, _ := suited(t)
	other, ok := CreateCarriedObject(ctx, ObjectCase, player)
	require.True(t, ok)

	target, ok := CarriedInteractable(ctx, player, other)
	require.True(t, ok)
	assert.Equal(t, []Choice{{ActionPutDown, true}}, Choices(ctx, player, target))

	// The object chosen is the one set down, and not the one picked up last
	require.True(t, Interact(ctx, player, target, ActionPutDown))
	assert.True(t, ctx.PhysicsComponentManager.HasComponent(other))
}

func TestAnObjectThatIsNotCarriedCannotBeWorkedAt(t *testing.T) {
	ctx, player, suit := suited(t)
	target, ok := CarriedInteractable(ctx, player, suit)
	require.True(t, ok)

	require.True(t, Drop(ctx, player))
	assert.False(t, Interact(ctx, player, target, ActionPutOn), "it lies on the floor now")
}
