package controls

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/client/render"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// drag takes hold with the left button at one point of the window, moves to another, and lets go.
func (g *panelGame) drag(from, to math.Vector) {
	g.ctx.Mouse.OnPositionChange(float64(from.X), float64(from.Y))
	g.step()
	g.ctx.Mouse.OnButtonChange(glfw.MouseButtonLeft, glfw.Press)
	g.step()
	g.ctx.Mouse.OnPositionChange(float64(to.X), float64(to.Y))
	g.step()
	g.ctx.Mouse.OnButtonChange(glfw.MouseButtonLeft, glfw.Release)
	g.step()
}

func TestAnObjectIsDraggedToAnotherPlaceOfTheInventoryAndTheOthersStay(t *testing.T) {
	g := newPanelGame(t)
	inventory, ok := g.ctx.InventoryComponentManager.GetComponent(g.player)
	require.True(t, ok)
	_, ok = world.CreateCarriedObject(g.ctx.World, world.ObjectCase, g.player)
	require.True(t, ok)
	_, ok = world.CreateCarriedObject(g.ctx.World, world.ObjectCharge, g.player)
	require.True(t, ok)
	g.step()

	g.drag(render.InventorySlotCenter(0), render.InventorySlotCenter(3))
	assert.False(t, g.ctx.Drag.Active, "it is let go")

	assert.Equal(t, 2, inventory.Count())
	assert.Equal(t, 1, inventory.IndexOf(inventory.Items[1]), "the charge stayed in the second place")
	assert.Equal(t, 3, len(inventory.Items)-1, "and the case is in the fourth")
	assert.Equal(t, []string{"Charge", "Case"}, g.carried())
}

func TestAClickOnAPlaceOfTheInventoryMovesNothing(t *testing.T) {
	g := newPanelGame(t)
	inventory, _ := g.ctx.InventoryComponentManager.GetComponent(g.player)
	_, ok := world.CreateCarriedObject(g.ctx.World, world.ObjectCase, g.player)
	require.True(t, ok)
	g.step()

	g.drag(render.InventorySlotCenter(0), render.InventorySlotCenter(0))
	assert.Equal(t, 1, inventory.Count())
	assert.Equal(t, 0, inventory.IndexOf(inventory.Items[0]))
}

func TestObjectsAreDraggedBetweenTheInventoryAndALockerWhileItsPanelIsOpen(t *testing.T) {
	g := newPanelGame(t)
	inventory, _ := g.ctx.InventoryComponentManager.GetComponent(g.player)
	_, ok := world.CreateCarriedObject(g.ctx.World, world.ObjectCase, g.player)
	require.True(t, ok)
	g.wait()

	// With no panel up, a place of a locker is nothing
	g.openPanel()
	require.True(t, g.ctx.SlotPanel.Open())
	slots := len(g.slots())

	// Into the sixth slot of the locker, and not the first free one
	g.drag(render.InventorySlotCenter(0), pointOnSlot(t, slots, 0, 5))
	assert.Equal(t, []string{"", "", "", "", "", "Case", "", ""}, g.slots())
	assert.Zero(t, inventory.Count())
	assert.Empty(t, g.ctx.SlotPanel.Notice)

	// And out of it, into the third place of the inventory
	g.drag(pointOnSlot(t, slots, 0, 5), render.InventorySlotCenter(2))
	assert.Equal(t, []string{"", "", "", "", "", "", "", ""}, g.slots())
	assert.Equal(t, []string{"Case"}, g.carried())
	assert.Equal(t, 2, inventory.IndexOf(inventory.Items[2]))

	// A drop on nothing moves nothing, and so does a drag with the panel shut
	g.drag(render.InventorySlotCenter(2), math.Vector{X: 600, Y: 300})
	assert.Equal(t, []string{"Case"}, g.carried())

	g.tap(glfw.KeyEscape)
	require.False(t, g.ctx.SlotPanel.Open())
	g.drag(render.InventorySlotCenter(2), pointOnSlot(t, slots, 0, 1))
	assert.Equal(t, []string{"Case"}, g.carried())
}

func TestEscapeLetsGoOfWhatIsHeld(t *testing.T) {
	g := newPanelGame(t)
	_, ok := world.CreateCarriedObject(g.ctx.World, world.ObjectCase, g.player)
	require.True(t, ok)
	g.step()

	from := render.InventorySlotCenter(0)
	g.ctx.Mouse.OnPositionChange(float64(from.X), float64(from.Y))
	g.step()
	g.ctx.Mouse.OnButtonChange(glfw.MouseButtonLeft, glfw.Press)
	g.step()
	require.True(t, g.ctx.Drag.Active)

	g.ctx.Mouse.OnPositionChange(float64(from.X+100), float64(from.Y))
	g.step()
	g.tap(glfw.KeyEscape)
	assert.False(t, g.ctx.Drag.Active)
}
