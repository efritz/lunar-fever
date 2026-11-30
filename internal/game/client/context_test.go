package client_test

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/client/clienttest"
	"github.com/stretchr/testify/assert"
)

// A new game starts with the overlay off, whatever the last one was left doing.
func TestGameStateIsNotSharedBetweenGames(t *testing.T) {
	first, _ := clienttest.GameContext(t)
	first.Debug.Show(client.DebugAll)

	second, _ := clienttest.GameContext(t)
	assert.False(t, second.Debug.Shows(client.DebugAll))
}
