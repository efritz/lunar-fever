package engine

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/engine/view"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWithInitialView(t *testing.T) {
	var called *Context
	ctx := &Context{}
	opt := WithInitialView(func(engineCtx *Context) view.View {
		called = engineCtx
		return nil
	})

	d := &delegate{}
	opt(d)
	require.NotNil(t, d.initialView)

	d.initialView(ctx)
	assert.Same(t, ctx, called)
}

func TestDelegateActive(t *testing.T) {
	assert.True(t, (&delegate{}).Active())
}
