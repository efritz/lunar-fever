---
name: screenshot
description: See Lunar Fever as a player does, by playing the real game by script and saving screenshots as PNGs to read. Use to check what a change looks like (a shader, a render system, a menu, the editor, an effect), to reproduce what a user describes seeing, to compare how a screen looked before and after, or to show a screen to the user. The window is not shown, and the game has no sound and no network.
---

# Skill: see the game

A change to what the game draws is not shown to work by a test that passes. Look at it. This plays
the real game by script and saves PNGs, which the file reader shows you as images.

`docs/reference/screenshot-tool.md` is the reference, and `docs/how-to/take-a-screenshot.md` the short guide. `./scripts/screenshot.sh -help` lists the verbs, the
screens, the keys, and the debug displays.

## The shortest use

```
./scripts/screenshot.sh -out "$TMPDIR/game.png"
```

then read `$TMPDIR/game.png`. That is the default map, from the start, after half a second.

## A script

Steps are `-do "TIME_MS VERB ARGS"`. Put what you want to see in order, with a `shot` at each place:

```
./scripts/screenshot.sh \
  -do '200 debug pressure' \
  -do '400 breach 640,400' \
  -do '800 shot /tmp/early.png' \
  -do '2500 shot /tmp/late.png'
```

| To see                         | Steps                                                              |
| ------------------------------ | ------------------------------------------------------------------ |
| the pause menu                 | `300 key escape`, `700 shot ...`                                   |
| the feedback box with text     | escape, `key down` twice 200 ms apart, `key enter`, `type ...`     |
| the objective panel            | `100 press tab`, `600 shot ...`                                    |
| a breach and the air going out | `breach X,Y` at a wall of the window, then shots 100 to 3000 ms on |
| the debug overlay              | `debug pressure`, `debug decompression`, `debug all`               |
| the editor                     | `-screen editor`, `mouse 600,300` first so no tile is hovered      |

## Rules that save an hour

- **Time is the frames' and the game is real time.** What moves is not the same twice. Give a menu
  400 ms to fade in before a shot, and 300 ms between steps that depend on each other. Compare a
  moving thing by looking, not by bytes. A still screen (a menu, the editor) is the same to the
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

## If it fails

- `a step ... needs a game`: `breach` and `debug` need `-screen gameplay` (the default).
- `no wall or door is at`: the point is in the middle of a room. Move it to a wall.
- `did not finish in 1m0s`: a step replaced the views, see above.
- A black image: the screen was not drawn yet. Wait longer before the shot.
