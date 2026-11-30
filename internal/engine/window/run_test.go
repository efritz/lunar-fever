package window

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestQuit(t *testing.T) {
	ctx := &Context{}
	assert.False(t, ctx.quit)

	ctx.Quit()
	assert.True(t, ctx.quit)
	assert.NoError(t, ctx.Err())
}

func TestFailQuitsWithTheFirstError(t *testing.T) {
	ctx := &Context{}
	first := errors.New("first")

	ctx.Fail(first)
	ctx.Fail(errors.New("second"))

	assert.True(t, ctx.quit)
	assert.Same(t, first, ctx.Err())
}
