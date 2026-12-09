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
	assert.Equal(t, 3, everyObjectInOnePlace(t, ctx), "the suit and its canister, and the case on the floor")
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

func TestTheAirOfASuitIsUsedWhileTheHelmetIsShutAndNotWhileItIsOpen(t *testing.T) {
	ctx, player, suit := suited(t)
	ctx.Tuning.Suit = SuitTuning{OxygenMs: 10000}

	_, wearing := SuitOxygen(ctx, player)
	assert.False(t, wearing, "no suit is on")

	require.True(t, PutOn(ctx, player, suit))
	left, _ := SuitOxygen(ctx, player)
	assert.Equal(t, float32(1), left, "a suit is fitted with a full canister")

	breathSuit(ctx, player, 3000)
	left, _ = SuitOxygen(ctx, player)
	assert.Equal(t, float32(1), left, "with the helmet open the wearer breathes the room")

	require.True(t, SealHelmet(ctx, player))
	breathSuit(ctx, player, 4000)
	left, _ = SuitOxygen(ctx, player)
	assert.InDelta(t, 0.6, left, 1e-6)
	breathSuit(ctx, player, 20000)
	left, _ = SuitOxygen(ctx, player)
	assert.Zero(t, left, "it is empty and no less")

	// Opening the helmet does not fill it again
	require.True(t, OpenHelmet(ctx, player))
	breathSuit(ctx, player, 5000)
	left, _ = SuitOxygen(ctx, player)
	assert.Zero(t, left)
}

func TestACanisterIsChangedWithTheHelmetOpenAndMovesBetweenSuitAndInventory(t *testing.T) {
	ctx, player, suit := suited(t)
	ctx.Tuning.Suit = SuitTuning{OxygenMs: 10000}
	body, _ := ctx.PhysicsComponentManager.GetComponent(player)
	require.True(t, ctx.SetRoomPressure(body.Body.Position, 1))
	require.True(t, PutOn(ctx, player, suit))

	component, _ := ctx.ObjectComponentManager.GetComponent(suit)
	fitted := component.Canister
	assert.Equal(t, []Place{{Kind: PlaceSuit, Holder: suit}}, ctx.PlacesOf(fitted))

	require.True(t, SealHelmet(ctx, player))
	breathSuit(ctx, player, 10000)
	assert.False(t, CanRemoveCanister(ctx, player, suit), "not with the helmet shut")
	require.True(t, OpenHelmet(ctx, player))

	require.True(t, RemoveCanister(ctx, player, suit))
	assert.False(t, component.Fitted)
	assert.Equal(t, []Place{{Kind: PlaceInventory, Holder: player}}, ctx.PlacesOf(fitted))
	left, _ := SuitOxygen(ctx, player)
	assert.Zero(t, left, "a suit with none has no air")

	// The one with the most air goes in, which is the spare and not the one that was used up
	spare, ok := CreateCarriedObject(ctx, ObjectCanister, player)
	require.True(t, ok)
	require.True(t, InstallCanister(ctx, player, suit))
	assert.True(t, component.Fitted)
	assert.Equal(t, spare, component.Canister)
	assert.Equal(t, []Place{{Kind: PlaceSuit, Holder: suit}}, ctx.PlacesOf(spare))
	assert.Equal(t, []Place{{Kind: PlaceInventory, Holder: player}}, ctx.PlacesOf(fitted))
	left, _ = SuitOxygen(ctx, player)
	assert.Equal(t, float32(1), left)

	assert.False(t, InstallCanister(ctx, player, suit), "one is fitted already")
	assert.Equal(t, 3, everyObjectInOnePlace(t, ctx), "the suit and two canisters")
}

func TestASealedScientistWhoseSuitIsEmptyLosesHealthWhereverTheyAre(t *testing.T) {
	ctx, player, suit := suited(t)
	ctx.Tuning.Suit = SuitTuning{OxygenMs: 1000}
	body, _ := ctx.PhysicsComponentManager.GetComponent(player)
	require.True(t, ctx.SetRoomPressure(body.Body.Position, 1))
	require.True(t, PutOn(ctx, player, suit))
	require.True(t, SealHelmet(ctx, player))

	assert.Zero(t, SuffocationRate(ctx, player), "there is air in the suit")
	breathSuit(ctx, player, 1000)
	assert.Equal(t, suffocationDamagePerSecond, SuffocationRate(ctx, player), "there is none, in a room full of air")
}

func TestAirAroundIsThePressureOfTheRoom(t *testing.T) {
	ctx, player, _ := suited(t)
	body, _ := ctx.PhysicsComponentManager.GetComponent(player)
	require.True(t, ctx.SetRoomPressure(body.Body.Position, 0.5))

	assert.InDelta(t, 0.5, AirAround(ctx, player), 1e-6)
}

func TestAScientistInASealedSuitIsLowOnAirWhenTheCanisterIsNearlyUsed(t *testing.T) {
	ctx, player, suit := suited(t)
	ctx.Tuning.Suit = SuitTuning{OxygenMs: 10000}
	require.True(t, PutOn(ctx, player, suit))
	require.True(t, SealHelmet(ctx, player))

	assert.False(t, LowOnAir(ctx, player), "a full canister")

	breathSuit(ctx, player, 7000)
	assert.False(t, LowOnAir(ctx, player), "a third left")

	breathSuit(ctx, player, 1000)
	assert.True(t, LowOnAir(ctx, player), "a fifth left")

	require.True(t, OpenHelmet(ctx, player))
	assert.False(t, LowOnAir(ctx, player), "the room's air is breathed with the helmet open")
}
