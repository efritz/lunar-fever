package menu

import (
	"math"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/window"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/engine/window/view"
)

// Loading shows a spinner while the view that comes next is built, then gives way to it.
type Loading struct {
	*window.Context
	transition     *view.Transition
	build          func() view.View
	built          chan view.View
	totalElapsedMs int64
}

// Load replaces every view with the one build returns, with a spinner shown while it is
// built. build runs off the game's thread so that the spinner keeps turning: it may read
// files and compute, but whatever touches the window (loading a texture, drawing) belongs
// in the Init of the view it returns, which runs on the game's thread.
func Load(engineCtx *window.Context, build func() view.View) {
	loading := view.NewTransitionView(engineCtx.ViewManager, func(transition *view.Transition) view.View {
		return &Loading{
			Context:    engineCtx,
			transition: transition,
			build:      build,
		}
	})

	engineCtx.ViewManager.Clear()
	engineCtx.ViewManager.Add(loading)
}

func (l *Loading) Init() {}

func (l *Loading) Exit() {}

func (l *Loading) Update(elapsedMs int64, hasFocus bool) {
	if l.built == nil {
		// The channel holds the view until the next update takes it, so the build never
		// waits on the game.
		l.built = make(chan view.View, 1)
		go func() { l.built <- l.build() }()
	}

	select {
	case target := <-l.built:
		l.transition.Close()
		l.ViewManager.Add(target)
	default:
	}
}

func (l *Loading) Render(elapsedMs int64) {
	l.totalElapsedMs += elapsedMs
	rot := float32(l.totalElapsedMs/2%360) * math.Pi / 180

	l.SpriteBatch.Begin()
	l.SpriteBatch.FillRect(
		constants.DisplayWidth-96, constants.DisplayHeight-96, 64, 64,
		rendering.Color{1, 1, 1, l.transition.Alpha()},
		rendering.WithRotation(rot),
		rendering.WithOrigin(32, 32),
	)
	l.SpriteBatch.End()
}

func (l *Loading) IsOverlay() bool {
	return true
}
