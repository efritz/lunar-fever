# A debug console opens in the window on the backtick, in place of the terminal panel

For: "The debug console" in [debt.md](../debt.md#the-debug-console), which the owner asked for
on 2026-12-05, in these words: open a debug console when the backtick is pressed, to turn
debugging views on and off at first, with other debugging commands sent through it later, in
the place of the TUI there is now, keeping a frames-per-second counter.

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to. It is deleted in the commit that
finishes the work, after what it established is in [docs](../../docs/README.md).

## Goal

Press the backtick in the game, and a line to type in opens at the top of the window. Typing
`on pressure` shows the pressure overlay, `off pressure` hides it, and `list` says which are up,
the same lines that the terminal takes today. The backtick closes it again. The terminal the
game was started in is left alone: nothing is put in raw mode, and nothing is drawn in it. A
frames-per-second counter is on the window all the time.

## Context

This is a sketch. Read the code again before the first milestone: the names are from the
documents and a skim.

- **The terminal panel is what is replaced** ([client.md](../../docs/explanation/client.md#the-debug-overlay)).
  `debug.Terminal` (`internal/game/client/debug/console.go`) is opened over stdin and stdout by
  `main` (`cmd/lunar-fever/main.go`) and handed to every game. On a real terminal it is a panel
  in raw mode (`internal/game/client/debug/panel.go`, 285 lines of keys, ANSI, and drawing),
  with the rates on its last line (`Terminal.Rates`, from `window.Config.OnRates`); on a pipe
  or the Windows build it reads lines and answers on stdout. A goroutine reads, and the console
  system takes the lines on the game's thread, among the controllers.
- **What to keep is `execute`**: the one parser of a line (`on`, `off`, `toggle`, `only`, `list`,
  `help`, and a name alone) over `client.DebugOverlay` (`internal/game/client/debug_overlay.go`).
  A new display is a constant and a row there, and a new command is a case in `execute`.
- **The keyboard** is `input.KeyboardState` (`internal/engine/window/input/keyboard.go`). It has
  `Typed()`, the characters typed since the last update (`OnChar`), which the pause menu's
  feedback box already uses for text, so text entry is not new. The backtick is
  `glfw.KeyGraveAccent`. Controllers read keys from the same state, so a console that is open
  has to keep the keys it is typed with from reaching them.
- **Drawing text** is `rendering.PreparedText` and the sprite batch, as the objective HUD does
  (`internal/game/client/render/objective_hud_render_system.go`).
- **The rate is read from the engine** (`window.Rates`: updates and frames a second, ms a
  frame, draws a frame) and counted for every view, menus included. The panel was the place for
  it so that nothing in the window affected the number
  ([client.md](../../docs/explanation/client.md#the-debug-overlay)).
- **Debt this removes.** `main` closes the terminal only after a normal return, so a panic
  leaves the player's shell in raw mode, and an update restarts the game without restoring it
  ([debt.md](../debt.md#releases-and-updates)). With no raw mode there is nothing to restore.

## Plan of work

1. **Keys do not reach the game while the console is open.** Decide how, in this milestone,
   and write it in the decisions. The choices are a flag on the `GameContext` that every
   controller checks (easy to miss one), or the console taking the keyboard from the input
   context for the update so that nothing else sees a key. The second is the one to try first,
   since it holds for a controller added later. The world goes on running while the console is
   open, since what the overlays show is the world moving. A test: with the console open, `w`
   does not walk the player and a typed letter is not a command key.
2. **The console, headless.** A `console` in `internal/game/client/debug` holding the line being
   typed, the cursor, a history of lines (up and down), and the answers to the last few. It
   takes `Typed()` and the keys (backspace, enter, up, down, escape) and returns a line when
   enter is pressed. It knows nothing of drawing. `execute` is run on that line, and the answer
   goes back to it. Tests of the editing and the history.
3. **The window.** A render system draws the console over the world when it is open: a bar at
   the top with the line and the cursor, and under it the answers, over a dark translucent
   backing. The backtick and escape close it. It is drawn last, above the overlay it controls.
4. **The counter.** The rates reach the render system through the `GameContext`, written by the
   callback `main` already gives the engine, and drawn in a corner as one line of text that
   is made again once a second. The drawing costs a draw of text, which the counter itself
   reports, so measure the draws a frame with and without it and say in the document what it
   adds. Whether it is up all the time or only with the console open is the owner's to say
   (see the decisions).
5. **Take the terminal out.** Remove `Terminal`, the panel, the raw mode, and the lines mode,
   and the `terminal` argument that `gameplay.New`, the screenshot tool
   (`internal/game/client/screenshot`), and `main` pass. `main` no longer closes anything.
   Commands that a script sent in on stdin go with it: check what uses them before removing
   (`docs/reference/controls.md`, the screenshot skill's scripted keys) and say in the
   decisions what replaced each.
6. **Commands that do more than a display.** Not yet. The console is the place: a command is a
   case in `execute`, and `help` lists them.

## Validation

- Tests: the console's editing, history, and the commands as `execute` has them; the game
  with the console open takes no key from the player; a line typed in the window turns a
  display on and another turns it off.
- In the game: press the backtick, type `on pressure`, and see the overlay; close it and the
  overlay stays; play with it closed and nothing in the window has changed but the counter.
- The terminal is as it was before the game started, even when the game panics.
- What must not change: a game that never opens the console draws what it drew, apart from the
  counter, and the simulator.

## Progress

- [ ] Keys do not reach the game while the console is open.
- [ ] The console, headless.
- [ ] The window.
- [ ] The counter.
- [ ] Take the terminal out.
- [ ] Commands that do more than a display. Not yet: left for later.

## Decisions

- 2026-12-05: The counter is drawn in the window and the terminal is left alone. The owner said
  to keep a counter in the place of the TUI; the window is the only place there is. Open
  question for the owner: up all the time, or only while the console is open? The count it
  shows is a little less true for being drawn, which is why the panel held it.
- 2026-12-05: The lines mode goes with the panel, as the Windows build, which had no console,
  now has one. Chosen over keeping it for scripts, if nothing uses it. Check in milestone 5.

## Discoveries

## Where it went in docs

- [ ] `docs/explanation/client.md`: the debug overlay section, from the panel to the console and
      the counter, and what keys the game ignores while it is open.
- [ ] `docs/reference/controls.md`: the backtick and the keys of the console, in place of the
      panel's.
