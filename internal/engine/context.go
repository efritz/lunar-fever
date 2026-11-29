package engine

import (
	"github.com/efritz/lunar-fever/internal/engine/camera"
	"github.com/efritz/lunar-fever/internal/engine/input"
	"github.com/efritz/lunar-fever/internal/engine/rendering"
	"github.com/efritz/lunar-fever/internal/engine/view"
)

// Context is what the engine hands to every view: the window and what draws to it, the
// keyboard and mouse, the stack of views, and the camera.
type Context struct {
	RenderingContext
	InputContext
	ViewManager *view.Manager
	Camera      *camera.Camera // TODO - extract from engine completely?

	// quit is set by Quit and read by the loop at the start of its next update.
	quit bool
}

type (
	RenderingContext = rendering.Context
	InputContext     = input.Context
)

func newContext() (*Context, error) {
	renderingCtx, err := rendering.InitContext()
	if err != nil {
		return nil, err
	}

	return &Context{
		RenderingContext: renderingCtx,
		InputContext:     input.InitContext(renderingCtx.Window),
		ViewManager:      view.NewManager(),
		Camera:           camera.NewCamera(),
	}, nil
}

// Quit asks the game to end. The update that is running finishes, and the loop exits before
// the next one.
func (c *Context) Quit() {
	c.quit = true
}
