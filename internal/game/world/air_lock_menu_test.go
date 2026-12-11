package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func doorChoice(ctx *World, scientist entity.Entity, door maps.EdgeRef, action Action) Choice {
	for _, choice := range Choices(ctx, scientist, Interactable{Kind: InteractableDoorway, Edge: door}) {
		if choice.Action == action {
			return choice
		}
	}

	return Choice{}
}

func TestADoorOfAnAirLockOffersOpenAndCloseOnItsOwnMenu(t *testing.T) {
	ctx := newOperatedAirLock(t)
	player := CreatePlayer(ctx, maps.TileCenter(2, 3))
	door := Interactable{Kind: InteractableDoorway, Edge: doorIn}

	assert.Equal(t, []Choice{
		{Action: ActionLockDoor, Enabled: true},
		{Action: ActionUnlockDoor, Enabled: false},
		{Action: ActionOpenDoor, Enabled: true},
		{Action: ActionCloseDoor, Enabled: false},
		{Action: ActionOverrideDoor, Enabled: false},
	}, Choices(ctx, player, door))

	require.True(t, Interact(ctx, player, door, ActionOpenDoor))
	assert.True(t, ctx.DoorHeld(doorIn))
	assert.True(t, doorChoice(ctx, player, doorIn, ActionCloseDoor).Enabled)
	assert.False(t, doorChoice(ctx, player, doorIn, ActionOpenDoor).Enabled)
	assert.False(t, doorChoice(ctx, player, doorOut, ActionOpenDoor).Enabled, "the far side is grey while the near side is open")

	interaction, _ := ctx.InteractionComponentManager.GetComponent(player)
	interaction.CooldownTimer = 0
	require.True(t, Interact(ctx, player, door, ActionCloseDoor))
	assert.False(t, ctx.DoorHeld(doorIn))
	assert.True(t, doorChoice(ctx, player, doorOut, ActionOpenDoor).Enabled)
}

func TestADoorOfNoAirLockOffersOpenAndCloseGrey(t *testing.T) {
	// A door with a switch that is no air lock's is worked from its switch
	ctx := newAirLockWorld(maps.NewAirLockTestMap())
	require.NoError(t, ctx.AddSwitch(switchTile))
	player := CreatePlayer(ctx, maps.TileCenter(2, 3))

	assert.False(t, doorChoice(ctx, player, doorIn, ActionOpenDoor).Enabled)
	assert.False(t, doorChoice(ctx, player, doorIn, ActionCloseDoor).Enabled)
	assert.Len(t, Choices(ctx, player, Interactable{Kind: InteractableDoorway, Edge: doorIn}), 5)
}

func TestADoorThatStopsBeingAnAirLocksStillOffersOpenAndClose(t *testing.T) {
	ctx := newOperatedAirLock(t)
	player := CreatePlayer(ctx, maps.TileCenter(2, 3))
	assert.True(t, doorChoice(ctx, player, doorOut, ActionOpenDoor).Enabled)

	// It is an air lock door still, which is worked at the door, switch or not
	require.True(t, Breach(ctx, doorIn.Row, doorIn.Col, doorIn.Edge))
	assert.True(t, doorChoice(ctx, player, doorOut, ActionOpenDoor).Enabled)
	assert.False(t, doorChoice(ctx, player, doorOut, ActionCloseDoor).Enabled)
	assert.Len(t, Choices(ctx, player, Interactable{Kind: InteractableDoorway, Edge: doorOut}), 5)
}
