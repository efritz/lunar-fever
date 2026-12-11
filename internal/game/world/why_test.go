package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAPickUpThatIsGreyIsSaidToBeBecauseTheInventoryIsFullOrTheChargeArmed(t *testing.T) {
	ctx, player := testWorld(t)
	ctx.Tuning.Body.InventoryCapacity = 1
	object := CreateObject(ctx, ObjectCase, v(100, 100))
	target := Interactable{Kind: InteractableObject, Entity: object}

	assert.Empty(t, Why(ctx, player, target, ActionPickUp), "it can be done")

	_, ok := CreateCarriedObject(ctx, ObjectCanister, player)
	require.True(t, ok)
	assert.Equal(t, "Inventory full", Why(ctx, player, target, ActionPickUp))

	charge := CreateObject(ctx, ObjectCharge, v(100, 100))
	require.True(t, Arm(ctx, charge))
	assert.Equal(t, "Armed already", Why(ctx, player, Interactable{Kind: InteractableObject, Entity: charge}, ActionArm))
	assert.Equal(t, "It is armed", Why(ctx, player, Interactable{Kind: InteractableObject, Entity: charge}, ActionPickUp))
}

func TestAnAirLockDoorSaysWhyItCannotBeCycled(t *testing.T) {
	ctx := newOperatedAirLock(t)
	player := CreatePlayer(ctx, maps.TileCenter(2, 3))

	// The doors are shut and the air is as it is: only the lock of a door is a reason
	require.True(t, SetDoorLocked(ctx, doorIn, true))
	assert.Equal(t, "The door is locked", Why(ctx, player, Interactable{Kind: InteractableDoorway, Edge: doorIn}, ActionPressurizeDoor))
	require.True(t, SetDoorLocked(ctx, doorIn, false))

	// A door that is open keeps the chamber from being cycled, and the other one says it is the other
	require.True(t, SetDoorHeld(ctx, doorOut, true))
	assert.Equal(t, "The other door is open", Why(ctx, player, Interactable{Kind: InteractableDoorway, Edge: doorIn}, ActionDepressurizeDoor))
	assert.Equal(t, "This door is open", Why(ctx, player, Interactable{Kind: InteractableDoorway, Edge: doorOut}, ActionDepressurizeDoor))
	assert.Equal(t, "The door is open", Why(ctx, player, Interactable{Kind: InteractableDoorway, Edge: doorOut}, ActionOpenDoor))
	assert.Equal(t, "Needs a keycard", Why(ctx, player, Interactable{Kind: InteractableDoorway, Edge: doorIn}, ActionOverrideDoor))
}

func TestAFallenScientistIsToldTheyAreDown(t *testing.T) {
	ctx, player := testWorld(t)
	object := CreateObject(ctx, ObjectCase, v(100, 100))
	Damage(ctx, player, 1000)

	assert.Equal(t, "You are down", Why(ctx, player, Interactable{Kind: InteractableObject, Entity: object}, ActionPickUp))
}

func TestARoverSaysWhyItCannotBeLeftOrUnloaded(t *testing.T) {
	ctx, player := testWorld(t)
	rover := CreateRover(ctx, v(400, 400))
	target := Interactable{Kind: InteractableRover, Entity: rover}
	body, _ := ctx.PhysicsComponentManager.GetComponent(rover)

	assert.Equal(t, "Nothing in the cargo", Why(ctx, player, target, ActionUnload))

	require.True(t, EnterRover(ctx, player, rover))
	assert.Equal(t, "Someone is driving it", Why(ctx, player, target, ActionEnterRover))

	body.Body.LinearVelocity = v(0, -0.5)
	assert.Equal(t, "It is still moving", Why(ctx, player, target, ActionExitRover))
}

func TestASuitSaysWhyItsCanisterAndVisorAreGrey(t *testing.T) {
	ctx, player, suit := suited(t)
	body, _ := ctx.PhysicsComponentManager.GetComponent(player)
	require.True(t, ctx.SetRoomPressure(body.Body.Position, 1))
	target, ok := CarriedInteractable(ctx, player, suit)
	require.True(t, ok)

	require.True(t, PutOn(ctx, player, suit))
	assert.Equal(t, "Take it off first", Why(ctx, player, target, ActionPutDown))

	require.True(t, SealHelmet(ctx, player))
	assert.Equal(t, "Open the helmet first", Why(ctx, player, target, ActionRemoveCanister))
	assert.Equal(t, "There is no air to seal on", Why(ctx, player, target, ActionSealHelmet))
}
