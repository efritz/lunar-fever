package world

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseTuningTakesTheNumbersOfTheBody(t *testing.T) {
	parsed, err := ParseTuning([]byte(`{"body": {"interaction_reach": 100, "infection_ms": 1000, "inventory_capacity": 6}}`))
	require.NoError(t, err)

	assert.Equal(t, BodyTuning{InteractionReach: 100, InfectionMs: 1000, InventoryCapacity: 6}, parsed.Body)
	assert.Equal(t, DefaultTuning().Motes, parsed.Motes, "what is left out is the default")

	_, err = ParseTuning([]byte(`{"body": {"reach": 1}}`))
	assert.ErrorContains(t, err, "body.reach")
}

func TestInventoryFullFollowsTheCapacityOfTheTuning(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	player, inventory := carrier(t, ctx)

	_, ok := CreateCarriedObject(ctx, ObjectCharge, player)
	require.True(t, ok)
	assert.False(t, ctx.InventoryFull(inventory))

	ctx.Tuning.Body.InventoryCapacity = 1
	assert.True(t, ctx.InventoryFull(inventory), "a change is seen at once")
}
