package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAScientistWithAKeycardOpensEitherDoorOfAChamberWhoseOtherDoorIsOpen(t *testing.T) {
	r := newChamberRig(t)
	r.set(t, r.roomB, 0)

	_, ok := CreateCarriedObject(r.ctx, ObjectKeycard, r.player)
	require.True(t, ok)

	require.True(t, r.hold(doorIn, true))
	r.step(160)
	require.True(t, r.ctx.doorOpen(doorIn))
	require.False(t, r.hold(doorOut, true), "the rules keep the far side shut")
	assert.True(t, doorChoice(r.ctx, r.player, doorOut, ActionOverrideDoor).Enabled)

	startA := r.pressure(r.roomA)
	require.True(t, OverrideDoor(r.ctx, r.player, doorOut))
	r.step(160)
	assert.True(t, r.ctx.doorOpen(doorOut))
	assert.True(t, r.ctx.doorOpen(doorIn), "both sides are open to their rooms")

	r.step(3000)
	assert.Less(t, r.pressure(r.roomA), startA, "the room with air loses it")

	assert.False(t, doorChoice(r.ctx, r.player, doorOut, ActionOverrideDoor).Enabled, "it is open already")
	require.True(t, r.hold(doorOut, false), "Close is the ordinary one")
	assert.False(t, r.ctx.DoorHeld(doorOut))
	component, _ := r.ctx.doorOn(doorOut)
	assert.False(t, component.Overridden)
	r.step(160)
	assert.False(t, r.ctx.doorOpen(doorOut))
}

func TestAKeycardOpensADoorWhoseAirTheRulesWouldNotLetOpen(t *testing.T) {
	r := newChamberRig(t)
	r.set(t, r.roomB, 0)

	assert.False(t, r.first(doorOut).Enabled && r.ctx.AirLockFirstAction(doorOut) == ActionOpenDoor)
	assert.False(t, r.ctx.MayOpen(doorOut, r.player), "the chamber has air that room B has not")

	_, ok := CreateCarriedObject(r.ctx, ObjectKeycard, r.player)
	require.True(t, ok)

	require.True(t, OverrideDoor(r.ctx, r.player, doorOut))
	r.step(160)
	assert.True(t, r.ctx.doorOpen(doorOut))
}

func TestAScientistWithoutAKeycardFindsOverrideGrey(t *testing.T) {
	r := newChamberRig(t)

	choice := doorChoice(r.ctx, r.player, doorOut, ActionOverrideDoor)
	assert.Equal(t, Choice{Action: ActionOverrideDoor, Enabled: false}, choice)
	assert.False(t, OverrideDoor(r.ctx, r.player, doorOut))
	assert.Equal(t, "Override", ActionOverrideDoor.Label())

	_, ok := CreateCarriedObject(r.ctx, ObjectKeycard, r.player)
	require.True(t, ok)
	assert.True(t, doorChoice(r.ctx, r.player, doorOut, ActionOverrideDoor).Enabled)

	require.True(t, SetDoorLocked(r.ctx, doorOut, true))
	assert.False(t, doorChoice(r.ctx, r.player, doorOut, ActionOverrideDoor).Enabled, "a lock is the player's, and is undone first")
}

func TestADoorOfNoAirLockIsNotOverridden(t *testing.T) {
	ctx := newAirLockWorld(maps.NewAirLockTestMap())
	require.NoError(t, ctx.AddSwitch(switchTile))
	player := CreatePlayer(ctx, maps.TileCenter(2, 3))

	_, ok := CreateCarriedObject(ctx, ObjectKeycard, player)
	require.True(t, ok)

	assert.False(t, doorChoice(ctx, player, doorIn, ActionOverrideDoor).Enabled)
	assert.False(t, OverrideDoor(ctx, player, doorIn))
}
