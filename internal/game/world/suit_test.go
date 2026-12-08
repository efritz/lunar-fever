package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// suited is a scene with a player in a room of the test map, carrying a suit.
func suited(t *testing.T) (*World, entity.Entity, entity.Entity) {
	t.Helper()

	scene := newTestScene()
	ctx := scene.ctx
	player, _ := carrier(t, ctx)

	suit, ok := CreateCarriedObject(ctx, ObjectSuit, player)
	require.True(t, ok)

	return ctx, player, suit
}

func TestASuitIsPutOnOpenAndSealedWhereThereIsAir(t *testing.T) {
	ctx, player, suit := suited(t)
	assert.Equal(t, "Suit", ObjectSuit.Name())

	_, wearing := WearsSuit(ctx, player)
	assert.False(t, wearing)
	assert.False(t, Sealed(ctx, player))
	assert.False(t, CanSealHelmet(ctx, player), "no suit is on")

	require.True(t, PutOn(ctx, player, suit))
	worn, wearing := WearsSuit(ctx, player)
	assert.True(t, wearing)
	assert.Equal(t, suit, worn)
	assert.False(t, Sealed(ctx, player), "it goes on open")
	assert.False(t, PutOn(ctx, player, suit), "it is on already")

	require.True(t, SealHelmet(ctx, player))
	assert.True(t, Sealed(ctx, player))
	assert.False(t, SealHelmet(ctx, player), "it is shut already")

	require.True(t, OpenHelmet(ctx, player))
	assert.False(t, Sealed(ctx, player))
	assert.False(t, OpenHelmet(ctx, player))

	require.True(t, TakeOff(ctx, player))
	_, wearing = WearsSuit(ctx, player)
	assert.False(t, wearing)
	assert.False(t, TakeOff(ctx, player))
}

func TestAHelmetSealsOnlyWhereThereIsAirAndOpensAnywhere(t *testing.T) {
	ctx, player, suit := suited(t)
	require.True(t, PutOn(ctx, player, suit))

	body, _ := ctx.PhysicsComponentManager.GetComponent(player)
	require.True(t, ctx.SetRoomPressure(body.Body.Position, 0))
	assert.False(t, SealHelmet(ctx, player), "there is no air to take into it")

	require.True(t, ctx.SetRoomPressure(body.Body.Position, 1))
	require.True(t, SealHelmet(ctx, player))

	require.True(t, ctx.SetRoomPressure(body.Body.Position, 0))
	assert.True(t, Sealed(ctx, player), "the air in the suit stays")
	require.True(t, OpenHelmet(ctx, player), "and it opens in vacuum")

	assert.False(t, SealHelmet(ctx, player), "there is still no air")
	require.True(t, TakeOff(ctx, player), "and comes off in vacuum")
}

func TestASecondSuitIsNotPutOn(t *testing.T) {
	ctx, player, suit := suited(t)
	other, ok := CreateCarriedObject(ctx, ObjectSuit, player)
	require.True(t, ok)

	require.True(t, PutOn(ctx, player, suit))
	assert.False(t, CanPutOn(ctx, player, other))
	assert.False(t, PutOn(ctx, player, other))

	notSuit, _ := CreateCarriedObject(ctx, ObjectCase, player)
	assert.False(t, CanPutOn(ctx, player, notSuit), "a case is no suit")

	Damage(ctx, player, 1000)
	assert.False(t, CanPutOn(ctx, player, other), "the fallen put on nothing")
}

func TestDropLeavesAWornSuitOn(t *testing.T) {
	ctx, player, suit := suited(t)
	case1, _ := CreateCarriedObject(ctx, ObjectCase, player)
	require.True(t, PutOn(ctx, player, suit))

	require.True(t, Drop(ctx, player))
	assert.True(t, ctx.PhysicsComponentManager.HasComponent(case1), "the case is set down")

	_, wearing := WearsSuit(ctx, player)
	assert.True(t, wearing, "and the suit stays on")
	assert.False(t, Drop(ctx, player), "nothing else is left to set down")
	assert.Equal(t, 2, everyObjectInOnePlace(t, ctx), "the suit in the inventory, and the case on the floor")
}

func TestASuitThatIsLootedIsTakenOffAndOpen(t *testing.T) {
	ctx, player, suit := suited(t)
	require.True(t, PutOn(ctx, player, suit))
	require.True(t, SealHelmet(ctx, player))

	fallen := player
	Damage(ctx, fallen, 1000)

	taker := otherScientist(ctx)
	require.True(t, Loot(ctx, taker, fallen))

	component, _ := ctx.ObjectComponentManager.GetComponent(suit)
	assert.False(t, component.Worn)
	assert.False(t, component.Sealed)
}

func TestASuitHungInALockerIsTakenOff(t *testing.T) {
	ctx, player, suit := suited(t)
	require.NoError(t, ctx.AddLocker(lockerTile))
	require.True(t, PutOn(ctx, player, suit))

	require.True(t, StowAt(ctx, player, lockerTile, suit, 0))
	component, _ := ctx.ObjectComponentManager.GetComponent(suit)
	assert.False(t, component.Worn)
}

func TestSuitChangedIsAnnouncedForEachStep(t *testing.T) {
	ctx, player, suit := suited(t)

	var seen []SuitChangedEvent
	ctx.SuitChanged.Subscribe(func(event SuitChangedEvent) { seen = append(seen, event) })

	require.True(t, PutOn(ctx, player, suit))
	require.True(t, SealHelmet(ctx, player))
	require.True(t, OpenHelmet(ctx, player))
	require.True(t, TakeOff(ctx, player))

	assert.Equal(t, []SuitChangedEvent{
		{Scientist: player, Suit: suit, Worn: true},
		{Scientist: player, Suit: suit, Worn: true, Sealed: true},
		{Scientist: player, Suit: suit, Worn: true},
		{Scientist: player, Suit: suit},
	}, seen)
}
