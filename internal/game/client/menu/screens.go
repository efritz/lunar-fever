package menu

import (
	"errors"

	"github.com/efritz/lunar-fever/internal/engine/window"
	"github.com/efritz/lunar-fever/internal/engine/window/view"
	"github.com/efritz/lunar-fever/internal/game/client/editor"
	"github.com/efritz/lunar-fever/internal/game/client/playstats"
	"github.com/efritz/lunar-fever/internal/game/client/settings"
	"github.com/efritz/lunar-fever/internal/updates"
)

// Screens makes the views the game moves between: the menus here, and the game and the
// editor they lead to. The menus lead to the game and the game opens menus, so the one
// value that knows how to make each is built where the program starts and handed to both.
type Screens struct {
	engineCtx   *window.Context
	newGameplay NewGameplay

	// update is the newer binary the main menu offers, and nil when there is none or none
	// was looked for.
	update updateOffer

	// check is how the release server is asked whether there is an update, and checked is
	// where the check that is under way leaves its answer, nil when none is. They are read
	// and written on the game's thread only: the goroutine of a check touches the channel.
	check   func(notify func(string)) (updateOffer, error)
	checked chan checkResult

	// notices is what the menus say of what went wrong, from any thread.
	notices notices

	// sendFeedback sends the release server what a player wrote in the feedback box. It
	// waits on the network.
	sendFeedback func(text string) error

	// playStats is the play stats of this run of the binary, which every game played in it
	// takes its samples for. settings is where the player's choice of them is kept, which
	// keeps nothing until StartPlayStats names it, and statsForced says why the menus cannot
	// change them, empty when they can.
	playStats   *playstats.Session
	settings    settings.Store
	statsForced string
}

// NewGameplay makes the view of a game, which opens its menus from screens. newGame is true for
// the new game that the main menu's Play begins, which plays the scenes of its level.
type NewGameplay func(engineCtx *window.Context, screens *Screens, newGame bool) view.View

// NewScreens returns the screens of a game whose gameplay view is made by newGameplay.
func NewScreens(engineCtx *window.Context, newGameplay NewGameplay) *Screens {
	return &Screens{
		engineCtx:    engineCtx,
		newGameplay:  newGameplay,
		sendFeedback: updates.SendFeedback,
		check:        checkRelease,
		playStats:    playstats.NewSession(updates.SendStats),
	}
}

// PlayStats returns the play stats of this run of the binary.
func (s *Screens) PlayStats() *playstats.Session {
	return s.playStats
}

// Report puts an error in the notices of the menus, from any thread.
func (s *Screens) Report(err error) {
	s.notices.add(Notice{Text: err.Error(), Error: true})
}

// Note puts a line the player should know in the notices of the menus, from any thread.
func (s *Screens) Note(text string) {
	s.notices.add(Notice{Text: text})
}

// Notices returns what the menus have said so far, oldest first.
func (s *Screens) Notices() []Notice {
	return s.notices.all()
}

// Offline makes the screens send nothing to the network: feedback that is written in the box is
// not sent, and the box says so, no update is looked for, and no play stats are sent. It is for a program that plays
// the game by script, which must not post to the release server whatever keys it presses.
func (s *Screens) Offline() *Screens {
	s.sendFeedback = func(string) error { return errOffline }
	s.check = func(func(string)) (updateOffer, error) { return nil, errOffline }
	if s.playStats != nil {
		s.playStats.SetOn(false)
	}
	s.playStats = playstats.NewSession(func([]byte) error { return errOffline })
	s.statsForced = "play stats are off: " + errOffline.Error()
	return s
}

// errOffline is what a screen that is offline says of what it was asked to send.
var errOffline = errors.New("this game is offline")

// Gameplay returns a game, which plays no scene: Play again, and a game begun without the menu.
func (s *Screens) Gameplay() view.View {
	return s.newGameplay(s.engineCtx, s, false)
}

// NewGame returns the new game that the main menu's Play begins, which plays the scenes of its
// level.
func (s *Screens) NewGame() view.View {
	return s.newGameplay(s.engineCtx, s, true)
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
