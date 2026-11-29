package engine

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestQuit(t *testing.T) {
	ctx := &Context{}
	assert.False(t, ctx.quit)

	ctx.Quit()
	assert.True(t, ctx.quit)
}
