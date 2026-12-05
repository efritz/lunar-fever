---
name: screenshot
description: See Lunar Fever as a player does, by playing the real game by script and saving screenshots as PNGs to read. Use to check what a change looks like (a shader, a render system, a menu, the editor, an effect), to reproduce what a user describes seeing, to compare how a screen looked before and after, or to show a screen to the user. The window is not shown, and the game has no sound and no network.
---

# Skill: see the game

A change to what the game draws is not shown to work by a test that passes. Look at it. This plays
the real game by script and saves PNGs, which the file reader shows you as images.

`docs/reference/screenshot-tool.md` is the reference.

The steps, with what to type for the pause menu, the feedback box, a breach, the debug overlay,
and the editor, and what to do when the script fails, are in `docs/how-to/take-a-screenshot.md`.
The shortest use is `./scripts/screenshot.sh -out "$TMPDIR/game.png"`, then read the file.

## Rules that save an hour

- **Time is the frames' and the game is real time.** What moves is not the same twice (the guide says
  how long to wait between steps). Compare a moving thing by looking, not by bytes. A still screen (a menu, the editor) is the same to the
  byte between runs, and is the way to show that a change left a screen as it was.
- **A key pressed while it is down is not a second press.** Space presses of one key further apart
  than 80 ms; the tool refuses a script that does not.
- **Points are in the window, 1024 by 576**, and `breach` takes the wall nearest its point, which is
  not always the one you meant. Shoot first, read the picture, and then choose a point.
- **"Main menu" in the pause menu, and anything else that replaces every view, ends the script.**
  The clock ends it after a minute with a message that says so.
- **Nothing here sends feedback or plays a sound.** Do not work around that.
- **Write images to `$TMPDIR` or the scratchpad, never the repo.** Delete what you made.

## Showing a before and after

Build the old code in a worktree (`git worktree add /tmp/old HEAD`, then `./scripts/generate.sh`
there), run the same script in both, and read the two images. A tool that diffs two PNGs is a
twenty line Go program over `image/png`: write it in the scratchpad, not the repo.
