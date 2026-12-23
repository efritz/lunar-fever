# The screenshot tool

**Kind:** reference

What `cmd/screenshot` does and what its script language accepts. To take one, follow
[how to take a screenshot](../how-to/take-a-screenshot.md). The client the tool plays is in
[the client](../explanation/client.md).

`cmd/screenshot` (run it with `./scripts/screenshot.sh`) plays the real game by script and saves
what it draws as PNGs, so that something that cannot sit at a window can see the game: an agent
that has changed how something looks, a test of a whole screen, a record of how it was.
`internal/game/client/screenshot` is what it is made of.

```
./scripts/screenshot.sh -out /tmp/game.png                    # the game, after half a second
./scripts/screenshot.sh -do '300 key escape' -do '700 shot /tmp/pause.png'
./scripts/screenshot.sh -help                                 # the verbs, screens, keys, displays
```

- **A script is steps** (`-do "TIME_MS VERB ARGS"`, as many as there are): `shot PATH`,
  `key NAME [HOLD_MS]`, `press` and `release`, `type TEXT`, `mouse X,Y`, `click X,Y`, `breach
  X,Y`, and `debug NAME[,NAME...]|none`. Points are in the window (1024 by 576) and a breach
  takes the wall or door nearest its point. `-help` lists them with the keys and the displays
  of the debug overlay, which are `client.DebugDisplayNames`.
- **A state is set up with the console.** `type` writes into it as it does into any box, so a
  script opens it, turns the cheats up, and runs the commands of
  [client.md](../explanation/client.md#the-debug-overlay) at the mouse. This puts an infected
  scientist at a point and moves into it: `-do '300 key backtick' -do '500 type on cheats' -do
  '600 key enter' -do '800 mouse 700,300' -do '900 type npc infected' -do '1000 key enter' -do
  '1200 type control' -do '1300 key enter' -do '1900 shot /tmp/handoff.png'`. Each line is
  entered by its own `key enter`, 100 ms or more after the text.
- **It begins at a screen** (`-screen`): `gameplay`, `newgame`, `main`, or `editor`. `newgame` is the
  game that the main menu's Play begins, which plays the opening and the tutorial (Play itself
  replaces every view, which ends a script); `gameplay` plays no scene. Everything else is
  reached as a player reaches it: escape opens the pause menu, whose third entry is the
  feedback box, tab held opens the objective, and escape in the editor opens its menu.
- **Times are milliseconds of the frames drawn since the first.** The game goes at its own
  speed, as it does for a player, so anything that moves is not the same to the pixel twice,
  and a step that depends on another (a menu has to have faded in before a key is read by it)
  is given time: 300 ms between steps is safe, and a screenshot of a menu wants 400 ms after
  it opens. A key is held for 80 ms unless a step says, and **a key pressed again while it is
  down is not a second press**, which `Script.Check` refuses before the game begins.
- **The game is the real one with three things off.** The window is not shown (`Hidden` in
  `rendering.Config`; `-visible` shows it), there is no sound, and nothing goes to the network:
  `Screens.Offline` has the feedback box say that it could not send, so no script posts to the
  release server whatever it types and enters. The default map is played (`-map saved` for
  the editor's), so a screenshot is of the same base on any machine.
- **What it saves is what a player would see**, with every pixel opaque. The window keeps an alpha
  channel that what is drawn leaves part way, which a viewer that honors it shows through.
  **A screenshot is taken by a view that moves itself above all the others** (`director`),
  so that a menu a key opened is in it.
- **A script that loses its views ends by the clock** (`-timeout`, a minute): "Main menu" in the
  pause menu replaces every view, the script's among them, and nothing else would end the
  game. Each path that was saved is printed, and the exit is 0 only if the script was done to
  its end.
- It runs inside the Claude sandbox, where a window that is not shown can be made, in about
  two seconds. Read what it saves with the file reader, which shows an image.
