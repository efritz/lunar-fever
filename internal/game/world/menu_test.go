package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTheMenuOfAnAirLockDoorKeepsTheOpenPlaceToShowTheAirAndDropsWhatCannotBeDone(t *testing.T) {
	ctx := newOperatedAirLock(t)
	player := CreatePlayer(ctx, maps.TileCenter(2, 3))
	door := Interactable{Kind: InteractableDoorway, Edge: doorIn}

	assert.Equal(t, []Choice{
		{Action: ActionLockDoor, Enabled: true},
		{Action: ActionOpenDoor, Enabled: true},
	}, MenuChoices(ctx, player, door), "Unlock, Close, and Override are not shown")

	require.True(t, Interact(ctx, player, door, ActionOpenDoor))
	assert.Equal(t, []Choice{
		{Action: ActionLockDoor, Enabled: true},
		{Action: ActionOpenDoor, Enabled: false},
		{Action: ActionCloseDoor, Enabled: true},
	}, MenuChoices(ctx, player, door), "Open stays, grey, and Close joins it")
}

func TestTheMenuOfAnObjectShowsWhatItIsForAndWhatIsEnabled(t *testing.T) {
	ctx, player := testWorld(t)
	at := v(100, 100)

	menu := func(kind ObjectKind) []Choice {
		object := CreateObject(ctx, kind, at)
		return MenuChoices(ctx, player, Interactable{Kind: InteractableObject, Entity: object})
	}

	assert.Equal(t, []Choice{{ActionPickUp, true}, {ActionArm, true}}, menu(ObjectCharge), "a charge can be armed")
	assert.Equal(t, []Choice{{ActionPickUp, true}}, menu(ObjectCase), "a case cannot, and Arm is not shown")
	assert.Equal(t, []Choice{{ActionLoad, false}}, menu(ObjectCrate), "a crate is loaded and not taken")

	charge := CreateObject(ctx, ObjectCharge, at)
	require.True(t, Arm(ctx, charge))
	assert.Equal(t, []Choice{{ActionPickUp, false}, {ActionArm, false}}, MenuChoices(ctx, player, Interactable{Kind: InteractableObject, Entity: charge}),
		"an armed charge keeps both, grey, which says it is armed")
}

func TestTheSuitHasOnePlaceForPuttingOnAndTakingOffAndOneForTheVisor(t *testing.T) {
	ctx, player, suit := suited(t)
	body, _ := ctx.PhysicsComponentManager.GetComponent(player)
	require.True(t, ctx.SetRoomPressure(body.Body.Position, 1))

	target, ok := CarriedInteractable(ctx, player, suit)
	require.True(t, ok)
	actions := func() []Action {
		var actions []Action
		for _, choice := range MenuChoices(ctx, player, target) {
			actions = append(actions, choice.Action)
		}

		return actions
	}

	assert.Equal(t, []Action{ActionPutOn, ActionRemoveCanister, ActionPutDown}, actions(), "no visor while the suit is off")

	require.True(t, PutOn(ctx, player, suit))
	assert.Equal(t, []Action{ActionTakeOff, ActionSealHelmet, ActionRemoveCanister, ActionPutDown}, actions())

	require.True(t, SealHelmet(ctx, player))
	assert.Equal(t, []Action{ActionTakeOff, ActionOpenHelmet, ActionRemoveCanister, ActionPutDown}, actions())
	menu := MenuChoices(ctx, player, target)
	assert.Equal(t, Choice{Action: ActionPutDown, Enabled: false}, menu[len(menu)-1], "Put down is there, and grey, while it is worn")
	assert.Equal(t, Choice{Action: ActionRemoveCanister, Enabled: false}, menu[len(menu)-2], "and so is Remove canister, with the helmet shut")
}

func TestTheVisorIsShownGreyWhereThereIsNoAirAndOnlyWhileTheSuitIsWorn(t *testing.T) {
	ctx, player, suit := suited(t)
	body, _ := ctx.PhysicsComponentManager.GetComponent(player)
	target, ok := CarriedInteractable(ctx, player, suit)
	require.True(t, ok)

	require.True(t, ctx.SetRoomPressure(body.Body.Position, 0))
	assert.Equal(t, []Choice{{ActionPutOn, true}, {ActionRemoveCanister, true}, {ActionPutDown, true}}, MenuChoices(ctx, player, target), "no visor while the suit is off")

	require.True(t, PutOn(ctx, player, suit))
	assert.Equal(t, []Choice{{ActionTakeOff, true}, {ActionSealHelmet, false}, {ActionRemoveCanister, true}, {ActionPutDown, false}}, MenuChoices(ctx, player, target), "Seal helmet is there, grey, where there is no air")

	require.True(t, ctx.SetRoomPressure(body.Body.Position, 1))
	assert.Equal(t, Choice{Action: ActionSealHelmet, Enabled: true}, MenuChoices(ctx, player, target)[1])
}

func TestTheOrderOfActionsIsOneOrderForEveryThing(t *testing.T) {
	seen := map[int]Action{}
	for _, action := range actionOrder {
		rank := actionRank(action)
		assert.NotContains(t, seen, rank, "two actions have one place in the order")
		seen[rank] = action
	}

	// Every action there is has a place, so that none is left last by being forgotten
	for action := Action(0); action.Label() != ""; action++ {
		assert.Less(t, actionRank(action), len(actionOrder), "%s has no place in actionOrder", action.Label())
	}
}
