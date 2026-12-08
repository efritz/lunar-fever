package controls

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/client/clienttest"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// playerPosition is where the body of an entity is.
func playerPosition(ctx *client.GameContext, e entity.Entity) math.Vector {
	physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(e)
	if !ok {
		return math.Vector{}
	}

	return physicsComponent.Body.Position
}

// A number key held opens the menu on what the inventory holds in that place, and letting go
// does what the mouse points at.
func TestAnInventoryKeyOpensTheMenuOfWhatIsInItsPlace(t *testing.T) {
	ctx := clienttest.BreachGameContext(t)
	interaction := newInteractionSystem(ctx)
	player := ctx.PlayerCollection.Entities()[0]

	_, ok := world.CreateCarriedObject(ctx.World, world.ObjectCase, player)
	require.True(t, ok)
	suit, ok := world.CreateCarriedObject(ctx.World, world.ObjectSuit, player)
	require.True(t, ok)
	require.True(t, ctx.SetRoomPressure(playerPosition(ctx, player), 1))

	// The first place holds a case and the second a suit
	clienttest.Press(ctx, glfw.Key2)
	interaction.Process(8)
	require.True(t, ctx.InteractionMenu.Open())
	assert.Equal(t, world.InteractableCarried, ctx.InteractionMenu.Target.Kind)
	assert.Equal(t, suit, ctx.InteractionMenu.Target.Entity)

	// Point at the first place of its ring, which is at the top, and let go
	top := playerPosition(ctx, player).Add(math.Vector{Y: -60})
	clienttest.Point(ctx, top.X, top.Y)
	ctx.Keyboard.Update()
	interaction.Process(8)
	clienttest.Release(ctx, glfw.Key2)
	interaction.Process(8)

	assert.False(t, ctx.InteractionMenu.Open())
	_, wearing := world.WearsSuit(ctx.World, player)
	assert.True(t, wearing, "Put on was chosen")

	// A place with nothing in it opens nothing
	clienttest.Press(ctx, glfw.Key4)
	interaction.Process(8)
	assert.False(t, ctx.InteractionMenu.Open())
}
