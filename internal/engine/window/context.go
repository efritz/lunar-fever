package window

import (
	"github.com/efritz/lunar-fever/internal/engine/window/input"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/engine/window/view"
)

// Context is what the engine hands to every view: the window and what draws to it, the
// keyboard and mouse, and the stack of views. A view that looks around a world makes a
// camera of its own (the camera package).
type Context struct {
	RenderingContext
	InputContext
	ViewManager *view.Manager

	// quit is set by Quit and read by the loop at the start of its next update.
	quit bool
}

type (
	RenderingContext = rendering.Context
	InputContext     = input.Context
)

func newContext(config rendering.Config) (*Context, error) {
	renderingCtx, err := rendering.InitContext(config)
	if err != nil {
		return nil, err
	}

	return &Context{
		RenderingContext: renderingCtx,
		InputContext:     input.InitContext(renderingCtx.Window),
		ViewManager:      view.NewManager(),
	}, nil
}

// Quit asks the game to end. The update that is running finishes, and the loop exits before
// the next one.
func (c *Context) Quit() {
	c.quit = true
}
