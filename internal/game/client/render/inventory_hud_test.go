package render

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/game/client/clienttest"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/crew"
	"github.com/stretchr/testify/assert"
)

func TestInventorySlotsAreARowAboveTheHealth(t *testing.T) {
	plate, _, _ := healthHud(1)

	for i := range world.DefaultTuning().Body.InventoryCapacity {
		slot := inventorySlot(i)

		assert.Equal(t, inventorySlotSize, slot.Width(), "slot %d", i)
		assert.Equal(t, inventorySlotSize, slot.Height(), "slot %d", i)
		assert.Less(t, slot.Max.Y, plate.Min.Y, "slot %d is above the health", i)
		assert.GreaterOrEqual(t, slot.Min.X, healthHudMargin, "slot %d is in the window", i)
		assert.Less(t, slot.Max.X, float32(constants.DisplayWidth), "slot %d is in the window", i)

		if i > 0 {
			before := inventorySlot(i - 1)
			assert.Equal(t, before.Min.Y, slot.Min.Y, "the slots are a row")
			assert.InDelta(t, inventorySlotGap, slot.Min.X-before.Max.X, 0.001, "with a gap between them")
		}
	}

	assert.Equal(t, plate.Min.X, inventorySlot(0).Min.X, "the first is over the left of the health")
}

func TestObjectLetterAndColor(t *testing.T) {
	assert.Equal(t, "C", objectLetter(world.ObjectCharge))
	assert.Equal(t, "?", objectLetter(world.ObjectKind(42)), "a kind with no name")

	assert.Equal(t, float32(1), objectColor(world.ObjectCharge).A)
	assert.NotEqual(t, objectColor(world.ObjectCharge), objectColor(world.ObjectKind(42)))
}

func TestTheCargoLineSaysHowManySlotsAreFull(t *testing.T) {
	assert.Equal(t, "Cargo 1/2", cargoLine(1, 2))
	assert.Equal(t, "Cargo 0/2", cargoLine(0, 2))
}

func TestTheCrateOfACargoAreaAreARowDownTheRoverCenteredOnIt(t *testing.T) {
	assert.Equal(t, float32(0), cargoOffset(0, 1))

	front, back := cargoOffset(0, 2), cargoOffset(1, 2)
	assert.Less(t, front, float32(0), "the first is at the front, which is up for a rover facing up")
	assert.Equal(t, -front, back)
	assert.Greater(t, back-front, 2*world.CrateHalfSize, "two crates do not overlap")
}

func TestTheSuitLineSaysWhetherTheHelmetIsSealed(t *testing.T) {
	assert.Equal(t, "Suit sealed", suitLine(true))
	assert.Equal(t, "Suit open", suitLine(false))
}

// Two kinds that share a letter (the case and the charge are both C) are told apart by a sprite
// each, and every kind has one.
func TestKindsThatShareALetterHaveASpriteEach(t *testing.T) {
	assert.Equal(t, objectLetter(world.ObjectCase), objectLetter(world.ObjectCharge), "the letter does not tell them apart")

	charge, ok := objectItem(world.ObjectCharge)
	assert.True(t, ok)
	boxed, ok := objectItem(world.ObjectCase)
	assert.True(t, ok)
	assert.NotEqual(t, charge, boxed, "each has an item of its own, and so a sprite")

	for _, kind := range world.ObjectKinds() {
		_, ok := objectItem(kind)
		assert.True(t, ok, "%s has a sprite", kind.Name())
	}
}

func TestWithoutAnAtlasAnObjectIsASquareAndALetter(t *testing.T) {
	assert.False(t, drawObjectSprite(nil, nil, world.ObjectCase, inventorySlot(0)), "no atlas, no sprite, and nothing drawn")
	assert.False(t, drawObjectSprite(nil, nil, world.ObjectKind(-1), inventorySlot(0)), "a kind with no item")
}

func TestTheHostLabelIsTheTitledNameAndNothingForAnUnnamedBody(t *testing.T) {
	ctx, player := clienttest.GameContext(t)

	_, ok := hostLabel(ctx.World, player)
	assert.False(t, ok)

	world.GiveIdentity(ctx.World, player, crew.Identity{First: "Ines", Surname: "Varga"}, world.TitlePatientZero)
	label, ok := hostLabel(ctx.World, player)
	assert.True(t, ok)
	assert.Equal(t, "Patient Zero Ines Varga", label)
}
