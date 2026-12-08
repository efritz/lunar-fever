package world

import (
	"fmt"
	"strings"
	"testing"

	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// everyObjectInOnePlace fails unless each object of the world is in exactly one of the floor
// (it has a body), an inventory of one of the scientists, and a slot of a locker, and counts
// them.
func everyObjectInOnePlace(t *testing.T, ctx *World, scientists ...entity.Entity) int {
	t.Helper()

	places := map[entity.Entity][]string{}
	for _, scientist := range scientists {
		inventory, _ := ctx.InventoryComponentManager.GetComponent(scientist)
		for _, object := range inventory.Items {
			places[object] = append(places[object], "an inventory")
		}
	}
	for _, locker := range ctx.lockers {
		for i, slot := range locker.slots {
			if slot.Filled {
				places[slot.Object] = append(places[slot.Object], fmt.Sprintf("slot %d", i))
			}
		}
	}

	objects := ctx.ObjectCollection.Entities()
	for _, object := range objects {
		if _, ok := ctx.PhysicsComponentManager.GetComponent(object); ok {
			places[object] = append(places[object], "the floor")
		}
	}

	for _, object := range objects {
		assert.Len(t, places[object], 1, "object %d is in %v", object.ID, places[object])
	}
	assert.Len(t, places, len(objects), "something is somewhere that is no object")

	return len(objects)
}

// slotted is the objects of the slots of the locker on a tile, with a zero entity for an empty one.
func slotted(ctx *World, tile maps.Tile) []entity.Entity {
	var objects []entity.Entity
	for _, slot := range ctx.LockerSlots(tile) {
		objects = append(objects, slot.Object)
	}

	return objects
}

func TestTheSlotsOfALockerHoldOneObjectEachAndAreChosen(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	require.NoError(t, ctx.AddLocker(lockerTile))
	ctx.Tuning.Body.InventoryCapacity = 4
	ctx.Tuning.Fixtures.LockerCapacity = 4

	player := CreatePlayer(ctx, maps.TileCenter(lockerTile.Row, lockerTile.Col-1))
	first, _ := CreateCarriedObject(ctx, ObjectCase, player)
	second, _ := CreateCarriedObject(ctx, ObjectCharge, player)
	third, _ := CreateCarriedObject(ctx, ObjectCase, player)

	slots := ctx.LockerSlots(lockerTile)
	require.Len(t, slots, 4, "a slot for each, empty or not")
	for _, slot := range slots {
		assert.False(t, slot.Filled)
	}

	// An object goes in the slot that is chosen, and the others stay empty
	require.True(t, StowAt(ctx, player, lockerTile, second, 2))
	assert.Equal(t, []LockerSlot{{}, {}, {Object: second, Filled: true}, {}}, ctx.LockerSlots(lockerTile))
	assert.Equal(t, []entity.Entity{second}, ctx.LockerHolds(lockerTile))
	assert.Equal(t, 3, everyObjectInOnePlace(t, ctx, player))

	assert.False(t, StowAt(ctx, player, lockerTile, third, 2), "the slot is filled")
	assert.False(t, StowAt(ctx, player, lockerTile, third, 4), "there is no fifth slot")
	assert.False(t, StowAt(ctx, player, lockerTile, third, -1), "nor one before the first")
	assert.False(t, StowAt(ctx, player, lockerTile, second, 0), "it is not carried now")
	assert.False(t, StowAt(ctx, player, lockerTile, entity.Entity{ID: 99999}, 0), "it is no object")
	assert.False(t, StowAt(ctx, player, maps.Tile{Row: 1, Col: 1}, third, 0), "there is no locker there")
	assert.Equal(t, 3, everyObjectInOnePlace(t, ctx, player), "a refusal changes nothing")

	require.True(t, StowAt(ctx, player, lockerTile, first, 0))
	require.True(t, StowAt(ctx, player, lockerTile, third, 3))
	assert.Equal(t, []entity.Entity{first, {}, second, third}, slotted(ctx, lockerTile))
	assert.Equal(t, []entity.Entity{first, second, third}, ctx.LockerHolds(lockerTile), "in the order of the slots")

	// What a slot holds comes out of that slot alone
	require.True(t, RetrieveFrom(ctx, player, lockerTile, 2))
	assert.Equal(t, []entity.Entity{first, {}, {}, third}, slotted(ctx, lockerTile))
	inventory, _ := ctx.InventoryComponentManager.GetComponent(player)
	assert.Equal(t, []entity.Entity{second}, inventory.Items[len(inventory.Items)-1:], "carried now")
	assert.False(t, RetrieveFrom(ctx, player, lockerTile, 2), "the slot is empty now")
	assert.False(t, RetrieveFrom(ctx, player, lockerTile, 1), "it was never filled")
	assert.False(t, RetrieveFrom(ctx, player, lockerTile, 9), "it is not a slot")
	assert.Equal(t, 3, everyObjectInOnePlace(t, ctx, player))

	// A slot that was emptied is there to be filled again
	require.True(t, StowAt(ctx, player, lockerTile, second, 2))
	assert.Equal(t, []entity.Entity{first, {}, second, third}, slotted(ctx, lockerTile))
}

func TestPutInAndTakeOutWithNoSlotChosenActOnTheFirstSlotThatFits(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	require.NoError(t, ctx.AddLocker(lockerTile))
	ctx.Tuning.Fixtures.LockerCapacity = 4

	player := CreatePlayer(ctx, maps.TileCenter(lockerTile.Row, lockerTile.Col-1))
	a, _ := CreateCarriedObject(ctx, ObjectCase, player)
	b, _ := CreateCarriedObject(ctx, ObjectCharge, player)

	// The object picked up last goes in the first empty slot
	require.True(t, Stow(ctx, player, lockerTile))
	require.True(t, Stow(ctx, player, lockerTile))
	assert.Equal(t, []entity.Entity{b, a, {}, {}}, slotted(ctx, lockerTile))

	// A slot emptied under the first filled one is the first empty one again
	require.True(t, RetrieveFrom(ctx, player, lockerTile, 0))
	c, _ := CreateCarriedObject(ctx, ObjectCase, player)
	require.True(t, Stow(ctx, player, lockerTile))
	assert.Equal(t, []entity.Entity{c, a, {}, {}}, slotted(ctx, lockerTile), "c went where b was")

	// Take out gives what the first filled slot holds, and not the last that was put in
	require.True(t, RetrieveFrom(ctx, player, lockerTile, 0))
	require.True(t, Retrieve(ctx, player, lockerTile))
	assert.Equal(t, []entity.Entity{{}, {}, {}, {}}, slotted(ctx, lockerTile))
	inventory, _ := ctx.InventoryComponentManager.GetComponent(player)
	assert.Equal(t, []entity.Entity{b, c, a}, inventory.Items)
	assert.False(t, Retrieve(ctx, player, lockerTile), "nothing is left")
}

func TestAChosenSlotIsAnInteractionLikeAnyOther(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	require.NoError(t, ctx.AddLocker(lockerTile))

	player := CreatePlayer(ctx, maps.TileCenter(lockerTile.Row, lockerTile.Col-1))
	object, _ := CreateCarriedObject(ctx, ObjectCase, player)

	target, ok := InteractableFor(ctx, player)
	require.True(t, ok)
	require.Equal(t, InteractableLocker, target.Kind)
	ring := Choices(ctx, player, target)

	assert.False(t, InteractAtSlot(ctx, player, target, ActionStow, 8, object), "no such slot, so no cooldown")
	assert.False(t, InteractAtSlot(ctx, player, target, ActionOpenDoor, 0, object), "a locker offers no such action")
	assert.False(t, InteractAtSlot(ctx, player, Interactable{Kind: InteractableTerminal}, ActionStow, 0, object))
	interaction, _ := ctx.InteractionComponentManager.GetComponent(player)
	assert.Zero(t, interaction.CooldownTimer)

	require.True(t, InteractAtSlot(ctx, player, target, ActionStow, 5, object))
	assert.True(t, ctx.LockerSlots(lockerTile)[5].Filled)
	assert.Equal(t, ctx.Tuning.Body.InteractionCooldownMs, interaction.CooldownTimer)
	assert.Len(t, Choices(ctx, player, target), len(ring), "the ring keeps its length")

	// The cooldown holds a second one back, as it holds the ring back
	assert.False(t, InteractAtSlot(ctx, player, target, ActionRetrieve, 5, entity.Entity{}))
	interaction.CooldownTimer = 0
	require.True(t, InteractAtSlot(ctx, player, target, ActionRetrieve, 5, entity.Entity{}))
	inventory, _ := ctx.InventoryComponentManager.GetComponent(player)
	assert.Contains(t, inventory.Items, object)

	// Out of reach, or down, a chosen slot is refused like any action
	interaction.CooldownTimer = 0
	moveTo(t, ctx, player, maps.TileCenter(9, 3))
	assert.False(t, InteractAtSlot(ctx, player, target, ActionStow, 0, object))
	moveTo(t, ctx, player, maps.TileCenter(lockerTile.Row, lockerTile.Col-1))
	Damage(ctx, player, 1000)
	assert.False(t, InteractAtSlot(ctx, player, target, ActionStow, 0, object))
	assert.Equal(t, 1, everyObjectInOnePlace(t, ctx, player))
}

func TestStockAtFillsTheSlotThatIsNamed(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	require.NoError(t, ctx.AddLocker(lockerTile))
	ctx.Tuning.Fixtures.LockerCapacity = 3

	assert.True(t, ctx.StockAt(lockerTile, ObjectCase, 1))
	assert.False(t, ctx.StockAt(lockerTile, ObjectCase, 1), "filled")
	assert.False(t, ctx.StockAt(lockerTile, ObjectCase, 3), "not a slot")
	assert.False(t, ctx.StockAt(maps.Tile{Row: 1, Col: 1}, ObjectCase, 0), "no locker")
	assert.True(t, ctx.Stock(lockerTile, ObjectCharge), "the first empty slot")
	assert.True(t, ctx.Stock(lockerTile, ObjectCharge))
	assert.False(t, ctx.Stock(lockerTile, ObjectCharge), "full")

	slots := ctx.LockerSlots(lockerTile)
	require.Len(t, slots, 3)
	for i, kind := range []ObjectKind{ObjectCharge, ObjectCase, ObjectCharge} {
		component, _ := ctx.ObjectComponentManager.GetComponent(slots[i].Object)
		assert.Equal(t, kind, component.Kind, "slot %d", i)
	}
	assert.Equal(t, 3, everyObjectInOnePlace(t, ctx))
}

func TestLoweringTheSlotsLeavesWhatIsPastThemToBeTakenOut(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	require.NoError(t, ctx.AddLocker(lockerTile))
	ctx.Tuning.Fixtures.LockerCapacity = 4
	require.True(t, ctx.StockAt(lockerTile, ObjectCase, 3))

	ctx.Tuning.Fixtures.LockerCapacity = 2
	assert.Len(t, ctx.LockerSlots(lockerTile), 4, "the object past the tuned number is still shown")

	player := CreatePlayer(ctx, maps.TileCenter(lockerTile.Row, lockerTile.Col-1))
	object, _ := CreateCarriedObject(ctx, ObjectCharge, player)
	assert.False(t, StowAt(ctx, player, lockerTile, object, 3), "past the tuned number nothing goes in")
	assert.False(t, ctx.StockAt(lockerTile, ObjectCase, 2))
	require.True(t, RetrieveFrom(ctx, player, lockerTile, 3))
	assert.Len(t, ctx.LockerSlots(lockerTile), 2)

	ctx.Tuning.Fixtures.LockerCapacity = 0
	assert.False(t, CanStow(ctx, player, lockerTile))
	assert.Empty(t, ctx.LockerSlots(lockerTile))
}

// A scripted run of every way an object moves between the floor, an inventory, and the slots of
// two lockers, which asks where each object is after each step, and is run twice to say that the
// same steps leave the same slots.
func TestEveryObjectIsInExactlyOnePlaceAtEveryStepOfALockerRun(t *testing.T) {
	run := func() string {
		scene := newTestScene()
		ctx := scene.ctx
		other := maps.Tile{Row: 1, Col: 8}
		require.NoError(t, ctx.AddLocker(lockerTile))
		require.NoError(t, ctx.AddLocker(other))
		ctx.Tuning.Fixtures.LockerCapacity = 3
		ctx.Tuning.Body.InventoryCapacity = 3

		player := CreatePlayer(ctx, maps.TileCenter(lockerTile.Row, lockerTile.Col-1))
		tiles := []maps.Tile{lockerTile, other}

		// A generator of steps that is the same on every run
		state := uint32(2463534242)
		next := func(n int) int {
			state ^= state << 13
			state ^= state >> 17
			state ^= state << 5
			return int((state >> 8) % uint32(n))
		}

		var trace string
		for step := range 300 {
			tile := tiles[next(2)]
			inventory, _ := ctx.InventoryComponentManager.GetComponent(player)

			var done bool
			switch next(8) {
			case 0:
				if len(ctx.ObjectCollection.Entities()) < 5 {
					_, done = CreateCarriedObject(ctx, ObjectKind(next(2)), player)
				}
			case 1:
				if len(inventory.Items) > 0 {
					done = StowAt(ctx, player, tile, inventory.Items[next(len(inventory.Items))], next(5)-1)
				}
			case 2:
				done = RetrieveFrom(ctx, player, tile, next(5)-1)
			case 3:
				done = Stow(ctx, player, tile)
			case 4:
				done = Retrieve(ctx, player, tile)
			case 5:
				if len(ctx.ObjectCollection.Entities()) < 5 {
					done = ctx.StockAt(tile, ObjectKind(next(2)), next(4))
				}
			case 6:
				done = Drop(ctx, player)
			case 7:
				for _, object := range ctx.ObjectCollection.Entities() {
					if _, onFloor := ctx.PhysicsComponentManager.GetComponent(object); onFloor && PickUp(ctx, player, object) {
						done = true
						break
					}
				}
			}

			everyObjectInOnePlace(t, ctx, player)
			trace += fmt.Sprintf("%d:%v|", step, done)
			for _, tile := range tiles {
				trace += fmt.Sprintf("%v", ctx.LockerSlots(tile))
			}
		}

		return trace
	}

	first := run()
	assert.Equal(t, first, run(), "the same steps, the same slots")
	assert.Greater(t, strings.Count(first, ":true|"), 50, "most of the steps did something")
}
