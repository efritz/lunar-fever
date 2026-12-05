# A debug console opens in the window on the backtick, in place of the terminal panel

For: "The debug console" in [debt.md](../debt.md#the-debug-console), which the owner asked for
on 2026-12-05, in these words: open a debug console when the backtick is pressed, to turn
debugging views on and off at first, with other debugging commands sent through it later, in
the place of the TUI there is now. Also the owner, the same day: stdout stays as output only,
for what should not affect drawing, such as the frames-per-second counter, and the console is
a REPL.

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to. It is deleted in the commit that
finishes the work, after what it established is in [docs](../../docs/README.md).

## Goal

Press the backtick in the game, and a REPL opens at the top of the window: a line to type in,
and above it what was typed and what each line answered. Typing `on pressure` shows the
pressure overlay, `off pressure` hides it, and `list` says which are up, the same lines that
the terminal takes today. The backtick closes it again. The terminal the game was started in
takes no input and is not put in raw mode: stdout is for output that nothing draws, which is
the frames-per-second counter, one line written over itself once a second as it is today.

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
  frame, draws a frame) and counted for every view, menus included. It is written to the
  terminal and not drawn, so that nothing in the window affects the number
  ([client.md](../../docs/explanation/client.md#the-debug-overlay)). That stays: only the
  panel around it and the input go.
- **Debt this removes.** `main` closes the terminal only after a normal return, so a panic
  leaves the player's shell in raw mode, and an update restarts the game without restoring it
  (once a line of [debt.md](../debt.md), now in this plan). With no raw mode there is nothing to restore.

## Plan of work

**The documentation is kept true as the work goes.** `docs` describes the code as it is, so the commit that finishes a
milestone also changes every page of `docs` that the milestone makes untrue, and a page is not left to say what the code no
longer does until the end. What a page says of work that is not built yet is nothing: it is written when the work lands.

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
3. **The window.** A render system draws the REPL over the world when it is open: a bar at the
   bottom of the line with the cursor, and above it the lines typed and their answers
   (as many as fit, the rest kept to scroll back to), over a dark translucent backing. The
   backtick and escape close it. It is drawn last, above the overlay it controls. It is the
   one place an answer is printed: nothing is written to stdout for a command.
4. **The counter stays on stdout.** `Terminal.Rates` is the one thing of the terminal that is
   kept, as a small writer that takes the callback `main` already gives the engine
   (`window.Config.OnRates`) and writes the line over itself once a second, only where stdout
   is a terminal (nothing is written to a pipe, where a line a second would bury the rest).
   It reads no input, and the terminal is never put in raw mode, so there is nothing to
   restore. Nothing is drawn in the window for it, so the rate it reports is the true one.
5. **Take the rest of the terminal out.** Remove the panel, the raw mode, the reader of keys
   and lines, the lines mode, and the console system's use of them, and the `terminal`
   argument that `gameplay.New`, the screenshot tool (`internal/game/client/screenshot`), and
   `main` pass (they are handed the rates writer, or nothing, in its place). `main` no longer
   closes anything. Commands that a script sent in on stdin go with it: check what uses them
   before removing (`docs/reference/controls.md`, the screenshot skill's scripted keys) and say
   in the decisions what replaced each.
6. **Commands that do more than a display.** Not yet. The console is the place: a command is a
   case in `execute`, and `help` lists them.
7. **Bring the documentation up to date.** Read every page named under *Where it went in docs*, and search `docs`, the skills,
   `AGENTS.md`, and the comments of the code for what this work touched (a name, a path, a command, a number), and make each say
   what is now true and nothing of what was or will be. The checks of `./scripts/harness-lint.sh` hold paths, links, and the
   references pages; the rest is read.

## Validation

- Tests: the console's editing, history, and the commands as `execute` has them; the game
  with the console open takes no key from the player; a line typed in the window turns a
  display on and another turns it off.
- In the game: press the backtick, type `on pressure`, and see the overlay and the answer
  in the REPL; close it and the overlay stays; play with it closed and the window draws what
  it did.
- The counter is still written to the terminal once a second, and the terminal is as it was
  before the game started even when the game panics, since it was never changed.
- What must not change: what the window draws with the console closed, the rate the counter
  reports (no draw is added), and the simulator.

## Progress

- [x] 2026-12-05: Keys do not reach the game while the console is open (`KeyboardState.Capture`; the console and the test of the player are in the milestones below).
- [x] 2026-12-05: The console, headless (`debug.Console`, `debug/repl.go`).
- [x] 2026-12-05: The window (`replSystem`, `replRenderSystem`, seen with the screenshot tool; the tool's keys gain `backtick`).
- [x] 2026-12-05: The counter stays on stdout (`debug.RatesLine`).
- [x] 2026-12-05: Take the rest of the terminal out.
- [ ] Commands that do more than a display. Not yet: left for later.
- [ ] Documentation: every page of docs that the work touches says what is now true.

## Decisions

- 2026-12-05: stdout is output only, and input is the window's. The owner said so: what should
  not affect drawing, such as the counter, is written to stdout, and the console is a REPL.
  Chosen over drawing the counter in the window, which adds a draw to the frame it measures.
- 2026-12-05: The lines mode goes with the panel, since the window now takes the lines, and the
  Windows build, which had no console, has one. Chosen over keeping it for scripts, if nothing
  uses it. Checked in milestone 5: no script, skill, or document sends commands on stdin, and
  the screenshot tool builds its games with no terminal, so nothing needed a replacement. The
  tool types into the window as a player does, and gained the key names `backtick` and `grave`
  to open the console: `key backtick`, `type on pressure`, `key enter`.
- 2026-12-05: `main` clears the rate line after the game ends (`RatesLine.Clear`), which the
  plan did not name: a line written over itself with no end would leave the shell's prompt
  printed after it. It restores nothing, so a panic that skips it leaves a line and no more.
- 2026-12-05: Keys are kept from the game by `KeyboardState.Capture` in the engine's input
  package, the second choice of milestone 1: the keyboard reports nothing and `Captured`
  reports the keys. Chosen over a flag, and over swapping `GameContext.Keyboard`, because the
  camera controller holds the keyboard it was made with, so a swapped one would be missed. A
  console that is closed by escape releases, and the keyboard stays silent for the rest of
  that update so that escape does not also open the pause menu.

## Discoveries

- 2026-12-05: A key held on is newly down on every update of a captured keyboard if the
  previous state is taken from the muted keyboard, which is empty. The captured keyboard keeps
  its own previous state (`take`). A test that holds the backtick for several updates shows it,
  and so did a script of the screenshot tool, where `key` holds a key for 80 ms.

## Where it went in docs

- [ ] `docs/explanation/client.md`: the debug overlay section, from the panel to the REPL and
      the counter on stdout, and what keys the game ignores while it is open.
- [ ] `docs/reference/controls.md`: the backtick and the keys of the console, in place of the
      panel's.
