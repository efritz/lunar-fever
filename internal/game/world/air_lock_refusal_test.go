package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// refusals collects what a world announces on DoorRefused.
func refusals(ctx *World) *[]DoorRefusedEvent {
	var refused []DoorRefusedEvent
	ctx.DoorRefused.Subscribe(func(e DoorRefusedEvent) { refused = append(refused, e) })

	return &refused
}

func doorRefusedFlag(ctx *World, edge maps.EdgeRef) bool {
	for _, body := range ctx.edgeBodies[edge] {
		if component, ok := ctx.DoorComponentManager.GetComponent(body); ok && component.Refused {
			return true
		}
	}

	return false
}

func TestAskingAnAirLockDoorToOpenWhileItIsGreyIsAnnounced(t *testing.T) {
	ctx := newAirLockWorld(maps.NewAirLockTestMap())
	require.NoError(t, ctx.AddAirLock(maps.AirLockTestChamber))
	opener := NewDoorOpenerSystem(ctx)
	announced := refusals(ctx)

	// The player is in room B, at the outer door, with the inner one open
	player := CreatePlayer(ctx, maps.TileCenter(2, 6))
	require.True(t, SetDoorHeld(ctx, doorIn, true))
	opener.Process(16)

	target := Interactable{Kind: InteractableDoorway, Edge: doorOut}
	require.False(t, doorChoice(ctx, player, doorOut, ActionOpenDoor).Enabled)
	assert.False(t, Interact(ctx, player, target, ActionOpenDoor))
	assert.Equal(t, []DoorRefusedEvent{{EdgeRef: doorOut, By: player}}, *announced)

	// A choice that is grey for another reason is no refusal of the air lock
	assert.False(t, Interact(ctx, player, target, ActionCloseDoor))
	assert.False(t, Interact(ctx, player, target, ActionUnlockDoor))
	assert.Len(t, *announced, 1)
}

func TestAskingAnAirLockDoorToShutWithSomeoneInItIsAnnounced(t *testing.T) {
	ctx := newAirLockWorld(maps.NewAirLockTestMap())
	require.NoError(t, ctx.AddAirLock(maps.AirLockTestChamber))
	opener := NewDoorOpenerSystem(ctx)
	announced := refusals(ctx)

	// The player is in the doorway of the inner door, which is held open
	doorway, ok := ctx.DoorwayCenter(doorIn)
	require.True(t, ok)
	player := CreatePlayer(ctx, doorway)
	require.True(t, SetDoorHeld(ctx, doorIn, true))
	opener.Process(16)
	require.True(t, ctx.doorOpen(doorIn))

	target := Interactable{Kind: InteractableDoorway, Edge: doorIn}
	assert.False(t, Interact(ctx, player, target, ActionCloseDoor))
	assert.Equal(t, []DoorRefusedEvent{{EdgeRef: doorIn, By: player}}, *announced)
	assert.True(t, ctx.DoorHeld(doorIn), "it stays open")
}

func TestAnAirLockDoorThatOpensWhenAskedAnnouncesNoRefusal(t *testing.T) {
	ctx := newAirLockWorld(maps.NewAirLockTestMap())
	require.NoError(t, ctx.AddAirLock(maps.AirLockTestChamber))
	announced := refusals(ctx)

	player := CreatePlayer(ctx, maps.TileCenter(2, 3))
	require.True(t, Interact(ctx, player, Interactable{Kind: InteractableDoorway, Edge: doorIn}, ActionOpenDoor))
	assert.Empty(t, *announced)
}

func TestADoorOfAnAirLockIsAmberWhileThePlayerIsAtItAndItWillNotOpen(t *testing.T) {
	scene := newAirLockScene(t)
	ctx, opener := scene.ctx, scene.opener

	player := CreatePlayer(ctx, maps.TileCenter(2, 6))
	require.True(t, SetDoorHeld(ctx, doorIn, true))
	opener.Process(16)
	assert.True(t, doorRefusedFlag(ctx, doorOut), "Open is grey, and the door says why")
	assert.False(t, doorRefusedFlag(ctx, doorIn))
	assert.False(t, ctx.DoorHeld(doorOut), "nothing is waiting to open it")

	// The player walks away, and a scientist who is not the player comes up to it
	physicsComponent, _ := ctx.PhysicsComponentManager.GetComponent(player)
	physicsComponent.Body.Position = maps.TileCenter(2, 9)
	scene.addScientist(maps.TileCenter(2, 6))
	opener.Process(16)
	assert.False(t, doorRefusedFlag(ctx, doorOut), "the amber is for the player")

	physicsComponent.Body.Position = maps.TileCenter(2, 6)
	opener.Process(16)
	assert.True(t, doorRefusedFlag(ctx, doorOut))

	// Once the inner door is let go, the outer one may open and is no longer refused
	require.True(t, SetDoorHeld(ctx, doorIn, false))
	opener.Process(16)
	opener.Process(16)
	assert.False(t, doorRefusedFlag(ctx, doorOut))
}
