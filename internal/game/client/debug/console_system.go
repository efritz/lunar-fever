package debug

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/go-gl/glfw/v3.3/glfw"
)

// consoleScrollLines is how many lines of the log page up and page down move.
const consoleScrollLines = 5

// consoleWelcome is the first line of the log of a console that was never used.
const consoleWelcome = "Escape or the backtick closes the console. help lists what it takes."

// consoleSystem opens and closes the console on the backtick and types in it. While it is open
// it holds the keyboard (input.KeyboardState.Capture), so that no other system sees a key
// that is meant for the console, and the world goes on running, since what the overlays show
// is the world moving.
//
// It runs among the controllers, on the game's thread, so nothing a command changes is
// changed under a system that is reading it.
type consoleSystem struct {
	*client.GameContext
	console *Console
}

func NewConsoleSystem(ctx *client.GameContext, console *Console) system.System {
	return &consoleSystem{GameContext: ctx, console: console}
}

func (s *consoleSystem) Process(elapsedMs int64) {
	if !s.console.Open() {
		if s.Keyboard.IsKeyNewlyDown(glfw.KeyGraveAccent) {
			// The backtick is in what the keyboard captures, and typed nothing here: the
			// console reads the keys of the updates after this one.
			s.console.SetOpen(true)
			s.Keyboard.Capture()

			// A console opened for the first time says how to leave it and what to type
			if len(s.console.Log(1)) == 0 {
				s.console.Answer(consoleWelcome)
			}
		}

		return
	}

	keys := s.Keyboard.Captured()
	if keys.IsKeyNewlyDown(glfw.KeyGraveAccent) || keys.IsKeyNewlyDown(glfw.KeyEscape) {
		s.close()
		return
	}

	for _, char := range keys.Typed() {
		s.console.Type(char)
	}

	for _, edit := range []struct {
		key glfw.Key
		do  func()
	}{
		{glfw.KeyBackspace, s.console.Backspace},
		{glfw.KeyDelete, s.console.Delete},
		{glfw.KeyLeft, s.console.Left},
		{glfw.KeyRight, s.console.Right},
		{glfw.KeyUp, s.console.Older},
		{glfw.KeyDown, s.console.Newer},
		{glfw.KeyPageUp, func() { s.console.Scroll(consoleScrollLines) }},
		{glfw.KeyPageDown, func() { s.console.Scroll(-consoleScrollLines) }},
	} {
		if keys.IsKeyStruck(edit.key) {
			edit.do()
		}
	}

	if keys.IsKeyNewlyDown(glfw.KeyHome) {
		s.console.Home()
	}
	if keys.IsKeyNewlyDown(glfw.KeyEnd) {
		s.console.End()
	}

	if keys.IsKeyNewlyDown(glfw.KeyEnter) || keys.IsKeyNewlyDown(glfw.KeyKPEnter) {
		if line := s.console.Enter(); line != "" {
			s.console.Answer(s.run(line))
		}
	}
}

// run runs a line of the console: the numbers that tune the world are read and changed by the
// lines that begin with get or set, the commands of the table by the lines that begin with
// one, and every other line is the displays'.
func (s *consoleSystem) run(line string) string {
	if reply, ok := tuningCommand(&s.World.Tuning, line); ok {
		return reply
	}

	commands := &commandContext{World: s.World, Overlay: &s.Debug, Mouse: s.Camera.Unproject(s.Mouse.Position()), Stats: s.console.stats}
	if reply, ok := runCommand(commands, line); ok {
		return reply
	}

	return execute(&s.Debug, line)
}

// close closes the console and gives the keyboard back, which is silent for the rest of the
// update so that the key that closed it is not also pressed for the game.
func (s *consoleSystem) close() {
	s.console.SetOpen(false)
	s.Keyboard.Release()
}

// Exit gives the keyboard back, for a game that ends with the console open.
func (s *consoleSystem) Exit() {
	if s.console.Open() {
		s.close()
	}
}
