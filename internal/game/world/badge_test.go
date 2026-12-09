package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestABadgeNamesTheRoleOfWhoeverCarriesIt(t *testing.T) {
	ctx := newTestScene().ctx
	player, _ := carrier(t, ctx)

	_, ok := RoleOf(ctx, player)
	assert.False(t, ok, "nobody has a role without a badge")

	require.True(t, GiveBadge(ctx, player, RoleScientist))

	role, ok := RoleOf(ctx, player)
	require.True(t, ok)
	assert.Equal(t, RoleScientist, role)
	assert.Equal(t, "Scientist", role.Name())
}

func TestABadgeLyingOnTheFloorIsTakenAsAnyObjectIs(t *testing.T) {
	ctx := newTestScene().ctx
	player, inventory := carrier(t, ctx)

	badge := CreateObject(ctx, ObjectBadge, maps.TileCenter(4, 3))
	_, ok := RoleOf(ctx, player)
	require.False(t, ok, "it names nobody's role while it lies there")

	require.True(t, PickUp(ctx, player, badge))
	require.Equal(t, 1, len(inventory.Items()))

	_, ok = RoleOf(ctx, player)
	assert.True(t, ok)
}

func TestAKeycardIsHeldByWhoeverCarriesOne(t *testing.T) {
	ctx := newTestScene().ctx
	player, _ := carrier(t, ctx)

	assert.False(t, HasKeycard(ctx, player))

	keycard := CreateObject(ctx, ObjectKeycard, maps.TileCenter(4, 3))
	assert.False(t, HasKeycard(ctx, player), "not while it lies on the floor")

	require.True(t, PickUp(ctx, player, keycard))
	assert.True(t, HasKeycard(ctx, player))

	require.True(t, Drop(ctx, player))
	assert.False(t, HasKeycard(ctx, player), "nor once it is set down")
}

func TestACaseOffersTakeAndNotArm(t *testing.T) {
	ctx := newTestScene().ctx
	player, _ := carrier(t, ctx)

	object := CreateObject(ctx, ObjectCase, maps.TileCenter(4, 3))
	target, ok := InteractableFor(ctx, player)
	require.True(t, ok)
	require.Equal(t, object, target.Entity)

	choices := Choices(ctx, player, target)
	require.Len(t, choices, 3, "the ring of an object is whole")
	assert.Equal(t, ActionPickUp, choices[0].Action)
	assert.True(t, choices[0].Enabled)
	assert.Equal(t, ActionArm, choices[1].Action)
	assert.False(t, choices[1].Enabled)
}

func TestEveryKindOfObjectIsGivenAndNamed(t *testing.T) {
	ctx := newTestScene().ctx
	player, inventory := carrier(t, ctx)
	_ = player

	for _, kind := range []ObjectKind{ObjectCase, ObjectBadge, ObjectKeycard} {
		assert.Contains(t, ObjectKinds(), kind)
		named, ok := ObjectKindNamed(kind.Name())
		assert.True(t, ok)
		assert.Equal(t, kind, named)
		assert.True(t, ctx.Give(kind))
	}

	assert.Len(t, inventory.Items(), 3)
}
