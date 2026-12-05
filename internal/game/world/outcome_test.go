package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
	"github.com/stretchr/testify/assert"
)

func TestOutcomeOfAWorldWithNoScientistIsWon(t *testing.T) {
	tileMap := maps.NewTileMap(4, 4)
	ctx := New(tileMap, navmesh.Construct(tileMap))

	assert.Equal(t, Won, ctx.Outcome(), "there is no one to infect, as soon as it starts")
}

func TestOutcomeIsLostWithNoLivingInfectedBody(t *testing.T) {
	ctx, player := testWorld(t)
	newHealthSystem(ctx).Init()
	other := addTestNpc(ctx)

	assert.Equal(t, Lost, ctx.Outcome(), "nobody is infected")

	Infect(ctx, player)
	assert.Equal(t, Playing, ctx.Outcome())

	Damage(ctx, player, 100)
	assert.Equal(t, Lost, ctx.Outcome(), "the only infected body has fallen, and one that is not is left")

	Infect(ctx, other)
	assert.Equal(t, Playing, ctx.Outcome(), "another body can be entered")
}

func TestOutcomeIsWonWhenNoLivingHostIsUninfectedAndTheControlledBodyIsInfected(t *testing.T) {
	ctx, player := testWorld(t)
	newHealthSystem(ctx).Init()
	first, second := addTestNpc(ctx), addTestNpc(ctx)
	Infect(ctx, player)
	Infect(ctx, first)
	assert.Equal(t, Playing, ctx.Outcome(), "one host is left")

	Damage(ctx, second, 100)
	assert.Equal(t, Won, ctx.Outcome(), "a host that has died is not left to infect")
}

func TestOutcomeIsNotWonWhileTheControlledBodyHasFallen(t *testing.T) {
	ctx, player := testWorld(t)
	newHealthSystem(ctx).Init()
	other := addTestNpc(ctx)
	Infect(ctx, player)
	Infect(ctx, other)
	assert.Equal(t, Won, ctx.Outcome())

	Damage(ctx, player, 100)
	assert.Equal(t, Playing, ctx.Outcome(), "the player has to move into the body that is up")

	assert.True(t, Possess(ctx, player, other), "a body that has fallen can be left")
	assert.Equal(t, Won, ctx.Outcome(), "and the one entered is up and infected")
}

func TestOutcomeIsTheSameAfterASwitch(t *testing.T) {
	ctx, player := testWorld(t)
	other := addTestNpc(ctx)
	Infect(ctx, player)
	Infect(ctx, other)
	assert.Equal(t, Won, ctx.Outcome())

	assert.True(t, Possess(ctx, player, other))
	assert.Equal(t, Won, ctx.Outcome(), "the count is of scientists, and not of the npc group")
}

func TestOutcomeStringsSayWhatTheyAre(t *testing.T) {
	assert.Equal(t, "Playing", Playing.String())
	assert.Equal(t, "Won", Won.String())
	assert.Equal(t, "Lost", Lost.String())
}
