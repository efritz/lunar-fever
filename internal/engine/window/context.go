package window

import (
	"github.com/efritz/lunar-fever/internal/engine/window/audio"
	"github.com/efritz/lunar-fever/internal/engine/window/input"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/engine/window/view"
)

// Context is what the engine hands to every view: the window and what draws to it, the
// keyboard and mouse, what plays sounds, and the stack of views. A view that looks around a
// world makes a camera of its own (the camera package).
type Context struct {
	RenderingContext
	InputContext
	AudioContext
	ViewManager *view.Manager

	// quit is set by Quit and read by the loop at the start of its next update.
	quit bool

	// err is set by Fail and returned by Run once the loop has stopped.
	err error
}

type (
	RenderingContext = rendering.Context
	InputContext     = input.Context
	AudioContext     = audio.Context
)

func newContext(config Config) (*Context, error) {
	audioCtx, err := audio.InitContext(config.Audio)
	if err != nil {
		return nil, err
	}

	renderingCtx, err := rendering.InitContext(config.Window)
	if err != nil {
		audioCtx.Close()
		return nil, err
	}

	return &Context{
		RenderingContext: renderingCtx,
		InputContext:     input.InitContext(renderingCtx.Window),
		AudioContext:     audioCtx,
		ViewManager:      view.NewManager(),
	}, nil
}

// Quit asks the game to end. The update that is running finishes, and the loop exits before
// the next one.
func (c *Context) Quit() {
	c.quit = true
}

// Fail ends the game with an error, which Run returns to the program once the views have
// exited. It is how a view says that something outside the game went wrong that leaves it
// nothing to show, such as a file it could not read: a view's Init and Update return
// nothing. The update that is running finishes, and nothing is updated or rendered after
// it. Of several failures the first is kept. It is called from the game's thread.
func (c *Context) Fail(err error) {
	if c.err == nil {
		c.err = err
	}

	c.quit = true
}

// Err returns the error the game was ended with, and nil if Fail was not called.
func (c *Context) Err() error {
	return c.err
}
