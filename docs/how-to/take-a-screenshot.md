# How to take a screenshot of the game

**Kind:** how-to guide

This guide shows you how to see what the real game draws, from a script, when there is no
person at a window. The `screenshot` skill (`.agents/skills/screenshot/SKILL.md`) is the same
route for an agent. What each verb and flag means is in
[the screenshot tool](../reference/screenshot-tool.md).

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
   arguments); the output says which step. A key pressed again while it is still held is
   refused before the game begins.

Inside the Claude sandbox the window is not shown and needs no sandbox change; it takes about
two seconds. Read the PNG with the file reader.
