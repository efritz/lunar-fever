package maprender

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/efritz/lunar-fever/internal/game/maps"
)

func TestEveryKindOfItemHasAColor(t *testing.T) {
	for kind := maps.ItemKind(0); kind < maps.ItemKinds; kind++ {
		color := ItemColor(kind)
		assert.NotEqual(t, itemFallbackColor, color, "kind %d has no row in itemColors", kind)
		assert.Equal(t, float32(1), color.A, "kind %d", kind)
	}

	assert.Equal(t, itemFallbackColor, ItemColor(maps.ItemKinds))
	assert.Equal(t, itemFallbackColor, ItemColor(-1))
}
