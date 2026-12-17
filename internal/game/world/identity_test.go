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
