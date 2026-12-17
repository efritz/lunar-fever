package controls

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/client/clienttest"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The player takes control of an infected scientist from the menu, and every system that
// reads the player finds the new body on the next update: the interaction goes with it, with
// no cooldown to wait out, and the old body is an npc that is not the player's.
func TestInteractionSystemTakesControlOfAnInfectedScientist(t *testing.T) {
	ctx, player := clienttest.GameContext(t)
	require.True(t, world.Infect(ctx.World, player))
	other := npc.Create(ctx.World, npc.Spawn{Position: math.Vector{X: 164, Y: 100}, Infected: true})

	s := newInteractionSystem(ctx)
	follow := NewCameraFollowSystem(ctx)
	follow.(interface{ Init() }).Init()

	require.True(t, openMenu(ctx, s))
	assert.Equal(t, world.InteractableInfected, ctx.InteractionMenu.Target.Kind)
	assert.Equal(t, other, ctx.InteractionMenu.Target.Entity)
	assert.Equal(t, []world.Choice{{Action: world.ActionTakeControl, Enabled: true}}, ctx.InteractionMenu.Choices)

	choose(ctx, s, 164, 60)
	assert.False(t, ctx.InteractionMenu.Open())

	controlled, ok := ctx.Controlled()
	require.True(t, ok)
	assert.Equal(t, other, controlled)
	interaction, ok := ctx.InteractionComponentManager.GetComponent(other)
	require.True(t, ok)
	assert.Zero(t, interaction.CooldownTimer, "there is no cooldown to wait out")
	assert.Contains(t, ctx.NpcCollection.Entities(), player)

	// The next update works from the new body, which has the old one in reach
	s.Process(8)
	assert.True(t, ctx.Reach.Found)
	assert.Equal(t, player, ctx.Reach.Target.Entity)

	// The camera eases to the body that was entered
	for range cameraSwitchMs/8 + 2 {
		ctx.CameraDirector.Process(8)
	}
	assert.InDelta(t, 164, ctx.Camera.Bounds().Center().X, 2)
	assert.InDelta(t, 100, ctx.Camera.Bounds().Center().Y, 2)
}

func TestHostSwitchSystemMovesThePlayerToTheNextHost(t *testing.T) {
	ctx, player := clienttest.GameContext(t)
	require.True(t, world.Infect(ctx.World, player))
	s := NewHostSwitchSystem(ctx)

	clienttest.Press(ctx, glfw.KeyQ)
	s.Process(16)
	controlled, _ := ctx.Controlled()
	assert.Equal(t, player, controlled, "with one host the key does nothing")

	other := npc.Create(ctx.World, npc.Spawn{Position: math.Vector{X: 1600, Y: 100}, Infected: true})

	ctx.Keyboard.Update()
	s.Process(16)
	controlled, _ = ctx.Controlled()
	assert.Equal(t, player, controlled, "holding the key does not switch")

	clienttest.Release(ctx, glfw.KeyQ)
	clienttest.Press(ctx, glfw.KeyQ)
	s.Process(16)
	controlled, _ = ctx.Controlled()
	assert.Equal(t, other, controlled, "whatever the distance")

	clienttest.Release(ctx, glfw.KeyQ)
	ctx.InteractionMenu.Show(world.Interactable{}, nil)
	clienttest.Press(ctx, glfw.KeyQ)
	s.Process(16)
	controlled, _ = ctx.Controlled()
	assert.Equal(t, other, controlled, "not while a menu is open")
}
