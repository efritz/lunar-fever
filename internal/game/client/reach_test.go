package client_test

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/client/clienttest"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReachIsWhatThePlayerCouldWorkAtAndWhatItOffers(t *testing.T) {
	ctx, player := clienttest.GameContext(t)
	var reach client.Reach

	reach.Update(ctx.World, player)
	assert.False(t, reach.Found, "nothing is near")
	assert.False(t, reach.Offers)
	assert.Empty(t, reach.Choices)

	charge := world.CreateObject(ctx.World, world.ObjectCharge, math.Vector{X: 110, Y: 100})
	reach.Update(ctx.World, player)
	require.True(t, reach.Found)
	assert.Equal(t, charge, reach.Target.Entity)
	assert.Equal(t, world.MenuChoices(ctx.World, player, reach.Target), reach.Choices, "what it offers is what the menu shows")
	assert.True(t, reach.Offers, "a charge can be picked up")

	ctx.EntityManager.Remove(charge)
	reach.Update(ctx.World, player)
	assert.False(t, reach.Found, "it is gone")
	assert.False(t, reach.Offers)
	assert.Empty(t, reach.Choices, "and so is what it offered")
}

// Looking again allocates nothing once the list of choices has been as long as it gets, which
// is what lets it be done for every update.
func TestLookingForWhatIsInReachAllocatesNothing(t *testing.T) {
	ctx, player := clienttest.GameContext(t)
	world.CreateObject(ctx.World, world.ObjectCharge, math.Vector{X: 110, Y: 100})

	var reach client.Reach
	reach.Update(ctx.World, player)
	require.True(t, reach.Found)

	assert.Zero(t, testing.AllocsPerRun(100, func() { reach.Update(ctx.World, player) }))
}

// A list given to the menu is the caller's to change: the menu keeps a copy.
func TestTheMenuKeepsACopyOfWhatItOffers(t *testing.T) {
	menu := client.NewInteractionMenu()
	choices := []world.Choice{{Action: world.ActionPickUp, Enabled: true}, {Action: world.ActionArm}, {Action: world.ActionLoad, Enabled: false}}

	menu.Show(world.Interactable{}, choices)
	choices[0].Enabled = false
	assert.True(t, menu.Choices[0].Enabled, "shown")

	menu.Follow(world.Interactable{}, choices)
	choices[1].Enabled = true
	assert.False(t, menu.Choices[1].Enabled, "followed")
}

func BenchmarkReachUpdate(b *testing.B) {
	ctx, player := clienttest.GameContext(&testing.T{})
	world.CreateObject(ctx.World, world.ObjectCharge, math.Vector{X: 110, Y: 100})

	var reach client.Reach
	b.ReportAllocs()
	for b.Loop() {
		reach.Update(ctx.World, player)
	}
}
