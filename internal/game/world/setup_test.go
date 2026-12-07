package world_test

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/stretchr/testify/assert"
)

func TestObjectKindsAreEveryKindThatHasAName(t *testing.T) {
	assert.Contains(t, world.ObjectKinds(), world.ObjectCharge)
	assert.Contains(t, world.ObjectKinds(), world.ObjectBeacon)

	kind, ok := world.ObjectKindNamed("bEaCoN")
	assert.True(t, ok)
	assert.Equal(t, world.ObjectBeacon, kind)

	_, ok = world.ObjectKindNamed("nothing")
	assert.False(t, ok)
}
