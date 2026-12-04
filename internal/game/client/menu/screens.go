package menu

import (
	"errors"

	"github.com/efritz/lunar-fever/internal/engine/window"
	"github.com/efritz/lunar-fever/internal/engine/window/view"
	"github.com/efritz/lunar-fever/internal/game/client/editor"
	"github.com/efritz/lunar-fever/internal/updates"
)

// Screens makes the views the game moves between: the menus here, and the game and the
// editor they lead to. The menus lead to the game and the game opens menus, so the one
// value that knows how to make each is built where the program starts and handed to both.
type Screens struct {
	engineCtx   *window.Context
	newGameplay func(engineCtx *window.Context, screens *Screens) view.View

	// update is the newer binary the main menu offers, and nil when there is none or none
	// was looked for.
	update *updates.Updater

	// sendFeedback sends the release server what a player wrote in the feedback box. It
	// waits on the network.
	sendFeedback func(text string) error
}

// NewScreens returns the screens of a game whose gameplay view is made by newGameplay.
func NewScreens(engineCtx *window.Context, newGameplay func(engineCtx *window.Context, screens *Screens) view.View) *Screens {
	return &Screens{
		engineCtx:    engineCtx,
		newGameplay:  newGameplay,
		sendFeedback: updates.SendFeedback,
	}
}

// Offline makes the screens send nothing to the network: feedback that is written in the box is
// not sent, and the box says so. It is for a program that plays the game by script, which must
// not post to the release server whatever keys it presses.
func (s *Screens) Offline() *Screens {
	s.sendFeedback = func(string) error { return errOffline }
	return s
}

// errOffline is what a screen that is offline says of what it was asked to send.
var errOffline = errors.New("this game is offline")

// Gameplay returns a new game.
func (s *Screens) Gameplay() view.View {
	return s.newGameplay(s.engineCtx, s)
}

// Editor returns the tile editor, which opens the editor menu on escape.
func (s *Screens) Editor() view.View {
	return editor.NewEditor(s.engineCtx, s.EditorMenu)
}

// transition returns a view that fades in and out around the one build returns.
func (s *Screens) transition(build func(transition *view.Transition) view.View) view.View {
	return view.NewTransitionView(s.engineCtx.ViewManager, build)
}

// load returns what a menu entry does when it replaces every view with the one build
// returns.
func (s *Screens) load(build func() view.View) func() {
	return func() { Load(s.engineCtx, build) }
}
