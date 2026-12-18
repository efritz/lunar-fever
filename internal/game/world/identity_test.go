package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/world/crew"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAScientistWithAnIdentityHasAFullNameAndOneWithoutHasNone(t *testing.T) {
	ctx := newTestScene().ctx
	player, _ := carrier(t, ctx)

	_, ok := FullName(ctx, player)
	assert.False(t, ok)

	GiveIdentity(ctx, player, crew.Identity{First: "Ines", Surname: "Varga"}, "")

	name, ok := FullName(ctx, player)
	require.True(t, ok)
	assert.Equal(t, "Ines Varga", name)

	GiveIdentity(ctx, player, crew.Identity{First: "Ines", Surname: "Varga"}, TitlePatientZero)

	name, ok = TitledName(ctx, player)
	require.True(t, ok)
	assert.Equal(t, "Patient Zero Ines Varga", name)
}

func TestTheWorldKeepsItsSeed(t *testing.T) {
	assert.Equal(t, DefaultSeed, newTestScene().ctx.Seed())
}

func TestNameOfSaysWhoAScientistIsAndWhatBecameOfThem(t *testing.T) {
	ctx := newTestScene().ctx
	scientist, _ := carrier(t, ctx)

	of := func(kind InteractableKind) string {
		return NameOf(ctx, Interactable{Kind: kind, Entity: scientist})
	}

	// With no identity they are called what they are
	assert.Equal(t, "Scientist", of(InteractableScientist))
	assert.Equal(t, "Infected scientist", of(InteractableInfected))
	assert.Equal(t, "Fallen scientist", of(InteractableFallen))

	GiveIdentity(ctx, scientist, crew.Identity{First: "Ines", Surname: "Varga"}, "")
	assert.Equal(t, "Ines Varga", of(InteractableScientist))
	assert.Equal(t, "Ines Varga, infected", of(InteractableInfected))
	assert.Equal(t, "Ines Varga, dead", of(InteractableFallen))

	GiveIdentity(ctx, scientist, crew.Identity{First: "Ines", Surname: "Varga"}, TitlePatientZero)
	assert.Equal(t, "Patient Zero Ines Varga", of(InteractableScientist))
	assert.Equal(t, "Patient Zero Ines Varga, dead", of(InteractableFallen))

	name, ok := PatientZero(ctx)
	require.True(t, ok)
	assert.Equal(t, "Patient Zero Ines Varga", name)
}

func TestABadgeSaysWhoseItWasWhoeverCarriesIt(t *testing.T) {
	ctx := newTestScene().ctx
	owner, _ := carrier(t, ctx)
	GiveIdentity(ctx, owner, crew.Identity{First: "Ines", Surname: "Varga"}, "")
	require.True(t, GiveBadge(ctx, owner, RoleFreightHandler))

	badge := carriedBy(t, ctx, owner)[0]
	assert.Equal(t, "Badge: freight handler, I. Varga", NameOf(ctx, Interactable{Kind: InteractableCarried, Entity: badge}))

	// It still says it when it lies on the floor
	require.True(t, DropObject(ctx, owner, badge))
	assert.Equal(t, "Badge: freight handler, I. Varga", NameOf(ctx, Interactable{Kind: InteractableObject, Entity: badge}))
}

func TestABadgeIssuedToNobodyNamedIsJustABadge(t *testing.T) {
	ctx := newTestScene().ctx
	owner, _ := carrier(t, ctx)
	require.True(t, GiveBadge(ctx, owner, RoleScientist))

	badge := carriedBy(t, ctx, owner)[0]
	assert.Equal(t, "Badge", NameOf(ctx, Interactable{Kind: InteractableCarried, Entity: badge}))
}
