# How to take a screenshot of the game

**Kind:** how-to guide

This guide shows you how to see what the real game draws, from a script, when there is no
person at a window. The `screenshot` skill (`.agents/skills/screenshot/SKILL.md`) is the same
route for an agent, with the rules for reading what it makes. What each verb and flag means is
in [the screenshot tool](../reference/screenshot-tool.md), and `./scripts/screenshot.sh -help`
lists the verbs, the screens, the keys, and the debug displays.

1. **For the default map from the start,** run
   `./scripts/screenshot.sh -out "$TMPDIR/game.png"`, then open the file. It prints the path it
   saved and exits 0.
2. **If you need to press something first,** give steps in milliseconds from the first frame:
   `./scripts/screenshot.sh -do '300 key escape' -do '700 shot /tmp/pause.png'`.
3. **If a step depends on the one before it,** leave time: 300 ms between steps is safe, and a
   screenshot of a menu wants 400 ms after it opens.
4. **If you need a screen other than the game,** pass `-screen main` or `-screen editor`.
5. **If you want to see the debug overlay,** add a `debug` step, for example
   `-do '200 debug pressure'`; `./scripts/screenshot.sh -help` lists the displays.
6. **If you want the map you saved in the editor,** pass `-map saved`; the default map is
   played otherwise, so a picture is the same on any machine.
7. **If it exits other than 0,** the script did not run to its end (2 is a mistake in the
   arguments); the output says which step.

Inside the Claude sandbox the window is not shown and needs no sandbox change; it takes about
two seconds. Read the PNG with the file reader.

## Steps for what you want to see

Steps are `-do "TIME_MS VERB ARGS"`, in order, with a `shot` at each place you want a picture:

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
| the controls panel             | escape, `key down` three times 200 ms apart, `key enter`, `shot`   |
| the objective panel            | `100 press tab`, `600 shot ...`                                    |
| a breach and the air going out | `breach X,Y` at a wall of the window, then shots 100 to 3000 ms on |
| the debug overlay              | `debug pressure`, `debug decompression`, `debug all`               |
| the editor                     | `-screen editor`, `mouse 600,300` first so no tile is hovered      |

## If it fails

- `a step ... needs a game`: `breach` and `debug` need `-screen gameplay` (the default).
- `no wall or door is at`: the point is in the middle of a room. Move it to a wall.
- `did not finish in 1m0s`: a step replaced every view (the pause menu's "Main menu" does),
  which ends the script.
- A black image: the screen was not drawn yet. Wait longer before the shot.
