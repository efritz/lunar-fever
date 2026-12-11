package controls

import (
	stdmath "math"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/client/clienttest"
	"github.com/efritz/lunar-fever/internal/game/client/render"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// lockerTile is where the locker of these tests is on the breach map. The player starts on
// the tile beside it, 64 units away, which is in reach.
var lockerTile = maps.Tile{Row: 1, Col: 1}

// panelGame is a game with a locker, a player beside it, and the systems that open and work the
// panel as the game runs them.
type panelGame struct {
	t       *testing.T
	ctx     *client.GameContext
	player  entity.Entity
	systems []system.System
}

func newPanelGame(t *testing.T) *panelGame {
	ctx := clienttest.BreachGameContext(t)
	require.NoError(t, ctx.AddLocker(lockerTile))

	return &panelGame{
		t:      t,
		ctx:    ctx,
		player: ctx.PlayerCollection.Entities()[0],
		systems: []system.System{
			newInteractionSystem(ctx),
			NewInventoryDragSystem(ctx),
			NewLockerPanelSystem(ctx),
		},
	}
}

// openPanel opens the panel the way a player does: holds the radial menu key over what is in
// reach, points at its Open or Unload place, and lets go. It does nothing where nothing is in
// reach.
func (g *panelGame) openPanel() {
	g.step()
	if !g.ctx.Reach.Found {
		return
	}

	target := g.ctx.Reach.Target
	choices := world.MenuChoices(g.ctx.World, g.player, target)
	wedge := -1
	for i, choice := range choices {
		if choice.Action == world.ActionOpenLocker || choice.Action == world.ActionUnload {
			wedge = i
		}
	}
	if wedge < 0 {
		return
	}

	angle := client.WedgeAngle(wedge, len(choices))
	toward := math.Vector{X: float32(stdmath.Cos(float64(angle))), Y: float32(stdmath.Sin(float64(angle)))}
	point := target.Position.Add(toward.Muls(client.InteractionMenuDeadRadius + 30))

	g.ctx.Keyboard.OnKeyChange(interactionKey, glfw.Press)
	g.step()
	g.ctx.Mouse.OnPositionChange(float64(point.X), float64(point.Y))
	g.step()
	g.ctx.Keyboard.OnKeyChange(interactionKey, glfw.Release)
	g.step()
}

// step runs one update of the systems.
func (g *panelGame) step() {
	g.ctx.Keyboard.Update()
	g.ctx.Mouse.Update()

	for _, s := range g.systems {
		s.Process(8)
	}
}

// wait runs updates for as long as it takes to get over an interaction.
func (g *panelGame) wait() {
	for range 70 {
		g.step()
	}
}

// tap presses a key and lets it go, over two updates.
func (g *panelGame) tap(key glfw.Key) {
	g.ctx.Keyboard.OnKeyChange(key, glfw.Press)
	g.step()
	g.ctx.Keyboard.OnKeyChange(key, glfw.Release)
	g.step()
}

// click presses the left button over a point of the window and lets it go.
func (g *panelGame) click(at math.Vector) {
	g.ctx.Mouse.OnPositionChange(float64(at.X), float64(at.Y))
	g.step()
	g.ctx.Mouse.OnButtonChange(glfw.MouseButtonLeft, glfw.Press)
	g.step()
	g.ctx.Mouse.OnButtonChange(glfw.MouseButtonLeft, glfw.Release)
	g.step()
}

// slots returns what the locker holds in each slot, as the names of their kinds.
func (g *panelGame) slots() []string {
	var names []string
	for _, slot := range g.ctx.LockerSlots(lockerTile) {
		name := ""
		if slot.Filled {
			component, ok := g.ctx.ObjectComponentManager.GetComponent(slot.Object)
			require.True(g.t, ok)
			name = component.Kind.Name()
		}

		names = append(names, name)
	}

	return names
}

// carried returns what the player carries, as the names of their kinds.
func (g *panelGame) carried() []string {
	var names []string
	for _, object := range client.CarriedBy(g.ctx.World, g.player) {
		component, ok := g.ctx.ObjectComponentManager.GetComponent(object)
		require.True(g.t, ok)
		names = append(names, component.Kind.Name())
	}

	return names
}

// walkAway moves the player out of reach of the locker.
func (g *panelGame) walkAway() {
	physics, ok := g.ctx.PhysicsComponentManager.GetComponent(g.player)
	require.True(g.t, ok)
	physics.Body.Position = maps.TileCenter(0, 0)
}

// pointOnSlot returns a point of the window over a slot of the panel that is open, which is the
// middle of its box.
func (g *panelGame) pointOnSlot(slot int) math.Vector {
	return render.PanelSlotCenter(client.PanelView(g.ctx.World, g.ctx.SlotPanel.Target, g.player), slot)
}

func TestLockerPanelOpensAtALockerAndNotElsewhere(t *testing.T) {
	// A player with no locker in reach
	ctx, _ := clienttest.GameContext(t)
	g := &panelGame{t: t, ctx: ctx, systems: []system.System{newInteractionSystem(ctx), NewLockerPanelSystem(ctx)}}
	g.openPanel()
	assert.False(t, ctx.SlotPanel.Open(), "there is no locker")

	g = newPanelGame(t)
	g.openPanel()
	require.True(t, g.ctx.SlotPanel.Open())
	assert.Equal(t, world.InteractableLocker, g.ctx.SlotPanel.Target.Kind)
	assert.Equal(t, lockerTile, g.ctx.SlotPanel.Target.Tile)

	g.tap(glfw.KeyEscape)
	assert.False(t, g.ctx.SlotPanel.Open(), "escape shuts it again")

	g.walkAway()
	g.step()
	g.openPanel()
	assert.False(t, g.ctx.SlotPanel.Open(), "the locker is out of reach")
}

func TestLockerPanelOpensOnlyAtALockerAndNotAtOtherThings(t *testing.T) {
	g := newPanelGame(t)
	world.CreateObject(g.ctx.World, world.ObjectCharge, maps.TileCenter(1, 0))
	g.step()
	require.True(t, g.ctx.Reach.Found)
	require.Equal(t, world.InteractableObject, g.ctx.Reach.Target.Kind, "the charge underfoot is what is in reach")

	g.openPanel()
	assert.False(t, g.ctx.SlotPanel.Open())
}

// The panel stows and retrieves with the mouse and with the keys, each through the checks and
// the cooldown of the world.
func TestLockerPanelChoosesASlotWithTheMouseAndTheKeys(t *testing.T) {
	g := newPanelGame(t)
	tile := lockerTile

	require.True(t, g.ctx.StockAt(tile, world.ObjectCase, 1))
	require.True(t, g.ctx.StockAt(tile, world.ObjectCharge, 2))
	_, ok := world.CreateCarriedObject(g.ctx.World, world.ObjectCanister, g.player)
	require.True(t, ok)
	_, ok = world.CreateCarriedObject(g.ctx.World, world.ObjectKeycard, g.player)
	require.True(t, ok)
	g.wait()

	g.openPanel()
	require.True(t, g.ctx.SlotPanel.Open())

	// A click on the second slot takes the case out
	cooldown, ok := g.ctx.InteractionComponentManager.GetComponent(g.player)
	require.True(t, ok)
	g.click(g.pointOnSlot(1))
	assert.Equal(t, []string{"", "", "Charge", "", "", "", "", ""}, g.slots())
	assert.Equal(t, []string{"Canister", "Keycard", "Case"}, g.carried())
	assert.Positive(t, cooldown.CooldownTimer, "choosing a slot is an interaction like any other")
	assert.True(t, g.ctx.SlotPanel.Open(), "the panel stays up through the cooldown")

	// Another before the cooldown is over is refused, and says so
	g.click(g.pointOnSlot(2))
	assert.Equal(t, []string{"", "", "Charge", "", "", "", "", ""}, g.slots())
	assert.NotEmpty(t, g.ctx.SlotPanel.Notice)

	// The keys: down onto the empty fourth slot's neighbor, and enter puts the last carried in
	g.wait()
	g.ctx.SlotPanel.Slot = 0
	g.tap(glfw.KeyRight)
	g.tap(glfw.KeyRight)
	g.tap(glfw.KeyRight)
	assert.Equal(t, 3, g.ctx.SlotPanel.Slot)

	g.tap(glfw.KeyEnter)
	assert.Equal(t, []string{"", "", "Charge", "Case", "", "", "", ""}, g.slots(), "the last carried went in the fourth slot")
	assert.Equal(t, []string{"Canister", "Keycard"}, g.carried())
	assert.Empty(t, g.ctx.SlotPanel.Notice)

	// Enter on a filled slot takes it out
	g.wait()
	g.tap(glfw.KeyLeft)
	g.tap(glfw.KeyLeft)
	require.Equal(t, 1, g.ctx.SlotPanel.Slot)
	g.tap(glfw.KeyLeft)
	assert.Equal(t, 0, g.ctx.SlotPanel.Slot)
	g.tap(glfw.KeyLeft)
	assert.Equal(t, 7, g.ctx.SlotPanel.Slot, "the selection wraps")

	g.ctx.SlotPanel.Slot = 2
	g.tap(glfw.KeyEnter)
	assert.Equal(t, []string{"", "", "", "Case", "", "", "", ""}, g.slots())
	assert.Equal(t, []string{"Canister", "Keycard", "Charge"}, g.carried(), "what is taken out goes in the first place that is empty, and the others stay where they were")
}

// What the panel puts in a full slot, or takes out with no room to carry it, is refused by the
// world and said by the panel.
func TestLockerPanelSaysWhyItWasRefused(t *testing.T) {
	g := newPanelGame(t)
	tile := lockerTile

	require.True(t, g.ctx.StockAt(tile, world.ObjectCase, 0))
	g.openPanel()
	require.True(t, g.ctx.SlotPanel.Open())

	g.tap(glfw.KeyDown)
	g.tap(glfw.KeyEnter)
	assert.Equal(t, "Nothing carried to put in.", g.ctx.SlotPanel.Notice, "slot 2 is empty and nothing is carried")

	for range g.ctx.Tuning.Body.InventoryCapacity {
		_, ok := world.CreateCarriedObject(g.ctx.World, world.ObjectCanister, g.player)
		require.True(t, ok)
	}

	g.wait()
	g.ctx.SlotPanel.Slot = 0
	g.tap(glfw.KeyEnter)
	assert.Equal(t, "No room to carry that.", g.ctx.SlotPanel.Notice)
	assert.Equal(t, "Case", g.slots()[0])
}

func TestLockerPanelShutsWhenThePlayerWalksAwayOrFalls(t *testing.T) {
	g := newPanelGame(t)
	g.openPanel()
	require.True(t, g.ctx.SlotPanel.Open())

	g.walkAway()
	g.step()
	assert.False(t, g.ctx.SlotPanel.Open(), "walking out of reach shuts it")

	g = newPanelGame(t)
	g.openPanel()
	require.True(t, g.ctx.SlotPanel.Open())

	health, ok := g.ctx.HealthComponentManager.GetComponent(g.player)
	require.True(t, ok)
	health.Health = 0
	g.step()
	assert.False(t, g.ctx.SlotPanel.Open(), "falling shuts it")
}

func TestLockerPanelShutsOnEscape(t *testing.T) {
	g := newPanelGame(t)
	g.openPanel()
	require.True(t, g.ctx.SlotPanel.Open())

	g.tap(glfw.KeyEscape)
	assert.False(t, g.ctx.SlotPanel.Open())
}

// The ring of a locker is one place, Open, which shows the panel and does nothing to the world.
func TestTheRingOfALockerHasOneChoiceThatOpensThePanel(t *testing.T) {
	g := newPanelGame(t)
	require.True(t, g.ctx.StockAt(lockerTile, world.ObjectCase, 1))
	g.wait()

	require.True(t, openMenu(g.ctx, g.systems[0]))
	assert.Equal(t, []world.Choice{{Action: world.ActionOpenLocker, Enabled: true}}, g.ctx.InteractionMenu.Choices)
	assert.False(t, g.ctx.SlotPanel.Open())

	center := maps.TileCenter(lockerTile.Row, lockerTile.Col)
	choose(g.ctx, g.systems[0], center.X, center.Y-40)
	assert.False(t, g.ctx.InteractionMenu.Open())
	g.step()
	assert.True(t, g.ctx.SlotPanel.Open())
	assert.Equal(t, lockerTile, g.ctx.SlotPanel.Target.Tile)
	assert.Equal(t, []string{"", "Case", "", "", "", "", "", ""}, g.slots(), "nothing was done to the slots")
}

// The player opens the panel at a rover and takes out the crate of the slot they choose, and
// not the one that was loaded last.
func TestPlayerChoosesWhichCrateToUnloadFromTheRoversPanel(t *testing.T) {
	g := newPanelGame(t)
	playerBody, ok := g.ctx.PhysicsComponentManager.GetComponent(g.player)
	require.True(t, ok)

	rover := world.CreateRover(g.ctx.World, playerBody.Body.Position.Add(math.Vector{X: -140}))
	g.ctx.BodyIndex.Refresh()
	require.True(t, g.ctx.LoadNew(rover, world.ObjectCrate))
	require.True(t, g.ctx.LoadNew(rover, world.ObjectCrate))
	first := world.Cargo(g.ctx.World, rover)[0]

	g.wait()
	g.openPanel()
	require.True(t, g.ctx.SlotPanel.Open())
	require.Equal(t, world.InteractableRover, g.ctx.SlotPanel.Target.Kind)

	view := client.PanelView(g.ctx.World, g.ctx.SlotPanel.Target, g.player)
	assert.Equal(t, "Rover cargo", view.Title)
	assert.Len(t, view.Slots, 2)
	assert.Equal(t, 3, view.Columns, "the cargo is a row of large boxes")

	// The second slot holds the crate loaded last: choose the first, and take that one out
	g.tap(glfw.KeyDown)
	g.tap(glfw.KeyUp)
	require.Equal(t, 0, g.ctx.SlotPanel.Slot)
	g.tap(glfw.KeyEnter)

	assert.Len(t, world.Cargo(g.ctx.World, rover), 1)
	assert.NotContains(t, world.Cargo(g.ctx.World, rover), first, "the one chosen was taken")
	assert.True(t, g.ctx.PhysicsComponentManager.HasComponent(first), "and lies on the floor")
	assert.Empty(t, g.ctx.SlotPanel.Notice)

	// Nothing is in the slot now
	g.wait()
	g.tap(glfw.KeyEnter)
	assert.Equal(t, "Nothing is in that slot.", g.ctx.SlotPanel.Notice)
}

// The slots of a locker are boxes in rows, and up and down step a row where left and right step a box.
func TestLockerPanelStepsAlongRowsAndDownThem(t *testing.T) {
	g := newPanelGame(t)
	g.wait()
	g.openPanel()
	require.True(t, g.ctx.SlotPanel.Open())
	columns := client.PanelView(g.ctx.World, g.ctx.SlotPanel.Target, g.player).Columns
	require.Equal(t, 4, columns)

	g.tap(glfw.KeyDown)
	assert.Equal(t, 4, g.ctx.SlotPanel.Slot, "a row down")
	g.tap(glfw.KeyDown)
	assert.Equal(t, 0, g.ctx.SlotPanel.Slot, "wrapping")
	g.tap(glfw.KeyRight)
	assert.Equal(t, 1, g.ctx.SlotPanel.Slot)
	g.tap(glfw.KeyUp)
	assert.Equal(t, 5, g.ctx.SlotPanel.Slot)
}

// The u key puts on the suit of the selected slot of a rack, and says why not at a locker or an
// empty slot.
func TestLockerPanelPutsASuitOnAtARack(t *testing.T) {
	g := newPanelGame(t)
	rack := maps.Tile{Row: 1, Col: 0}
	require.NoError(t, g.ctx.AddRack(rack))
	require.True(t, g.ctx.StockAt(rack, world.ObjectSuit, 1))

	g.openPanel()
	require.True(t, g.ctx.SlotPanel.Open())
	g.ctx.SlotPanel.Slot = 0
	g.tap(glfw.KeyU)
	assert.Equal(t, "No suit in that slot.", g.ctx.SlotPanel.Notice)

	g.ctx.SlotPanel.Slot = 1
	g.tap(glfw.KeyU)
	assert.Empty(t, g.ctx.SlotPanel.Notice)

	_, wears := world.WearsSuit(g.ctx.World, g.player)
	assert.True(t, wears)
	assert.Empty(t, g.ctx.LockerHolds(rack))
}
