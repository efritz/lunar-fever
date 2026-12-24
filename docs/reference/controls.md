# Controls

**Kind:** reference

Every key and mouse button the game reads, by screen. Where each is read is the file named.
Why controls are built the way they are is in [the client](../explanation/client.md#controls);
the lines the debug console takes are under
[the debug overlay](../explanation/client.md#the-debug-overlay).

The player sees the playing table as the Controls panel of the pause and main menus. Its one
table is `controlsTable` in `internal/game/client/menu/controls_table.go`, and a test fails
when the first column of Playing below and the table differ, so change both.

## Playing

| Input                    | Does                                                                                   | Read in                                                  |
| ------------------------ | -------------------------------------------------------------------------------------- | -------------------------------------------------------- |
| `w` `a` `s` `d`          | walk; the player faces the mouse                                                       | `internal/game/client/controls/player_movement_system.go` |
| left shift               | held, walks half again as fast (the direction is scaled by 1.5)                        | the same                                                 |
| `w` `s`, `a` `d`         | in the rover: throttle, and steering of the tires                                      | `controls/rover_movement_system.go`                      |
| arrow keys               | in the panel of a locker or of a rover's cargo, choose a slot; they do not pan the camera | `controls/locker_panel_system.go`                        |
| `u`                      | in the panel of a suit rack, takes the suit of the selected slot and puts it on        | `controls/locker_panel_system.go`                        |
| mouse wheel              | zooms; the camera follows the player, and does not pan                                 | `controls/camera_movement_system.go`, `controls/camera_follow_system.go` |
| `e`                      | held, opens the radial menu on what is in reach; letting go chooses                    | `controls/interaction_system.go`                         |
| `1` to `4`               | held, opens the radial menu on what the inventory holds in that place (the number is in its slot); letting go chooses | `controls/interaction_system.go`                         |
| `q`                      | moves the player into the next infected host after the held body, in the order of the entity ids and wrapping, wherever it is; the body left stands where it was left, and does nothing with one host | `controls/host_switch_system.go`                         |
| `b`                      | takes 15 health from the player, while the `cheats` display is up                      | `controls/damage_key_system.go`                          |
| `v`                      | releases a puff of poison (40 motes) at the mouse, while the `cheats` display is up    | `controls/poison_key_system.go`                          |
| left click               | sends the npcs to that point, while the `cheats` display is up; otherwise does nothing in the game | `controls/npc_command_system.go`              |
| `x`                      | breaches the wall or door under the mouse, while the `breach` display is up            | `internal/game/client/debug/breach_key_system.go`        |
| `p`                      | hides the debug overlay, or shows what of it was last up                               | `gameplay/gameplay.go`                                   |
| backtick                 | opens the debug console, and closes it; escape closes it too, and does not also open the pause menu | `internal/game/client/debug/console_system.go`              |
| tab                      | held, shows the objective                                                              | `gameplay/gameplay.go`, `menu/menu_objectives.go`        |
| escape                   | opens the pause menu, which has Skip scene while a cutscene or the tutorial runs, and resumes from it; shuts the locker panel instead, while it is open | `gameplay/gameplay.go`                                   |

While a cutscene runs, the keys of the table do nothing but escape, the backtick, `p`, and tab; a prompt of a scene can take some of them while it is shown ([world.md](../explanation/world.md)).

## The locker panel

Open with `Open`, the one place of the ring (`e`) of a receiving locker, or with `Unload` on the ring of a rover, which shows its cargo. The game goes on while it is open, and walking out of reach
or falling shuts it.

| Input                | Does                                                                          | Read in                                      |
| -------------------- | ----------------------------------------------------------------------------- | -------------------------------------------- |
| left, right          | select a box, along its row and on to the next (wraps)                        | `controls/locker_panel_system.go`            |
| up, down             | select the box a row up or down (wraps)                                       | the same                                     |
| enter                | takes out what the selected slot holds, or puts the object carried last in an empty slot | the same                                |
| mouse                | onto a slot, selects it; a mouse at rest does not take the selection from the keys | the same                                |
| left click           | on a slot, selects it and does what enter does; held and dragged from a place of the inventory or of the panel to another, moves the object there | the same, `controls/inventory_drag_system.go` |
| escape               | shuts it; escape does not also open the pause menu                            | the same, `gameplay/gameplay.go`             |

## The debug console

Open with the backtick. It holds every key of the game while it is open.

| Input                         | Does                                                      | Read in                                             |
| ----------------------------- | --------------------------------------------------------- | --------------------------------------------------- |
| typing, backspace, delete     | write, delete before the cursor, delete after it          | `internal/game/client/debug/console_system.go`         |
| left, right, home, end        | move the cursor                                           | the same                                            |
| up, down                      | an older line, a newer line                               | the same                                            |
| page up, page down            | scroll the log                                            | the same                                            |
| enter                         | runs the line; [the commands](../explanation/client.md#the-debug-overlay) | the same                            |
| backtick, escape              | close it, whatever is typed or scrolled; the bar says `esc closes`, and the first line of the log says how to leave | the same |

## Menus

| Input                | Does                                     | Read in                                                |
| -------------------- | ---------------------------------------- | ------------------------------------------------------ |
| up, down, enter      | move through the entries, choose one     | `internal/game/client/menu/menu.go`                    |
| mouse                | over an entry, selects it                | the same                                               |
| left click           | on a slot, selects it and does what enter does; held and dragged from a place of the inventory or of the panel to another, moves the object there | the same, `controls/inventory_drag_system.go` |
| space                | in the pause menu, closes it             | `menu/menu_pause.go`                                   |
| escape               | in the Controls panel, goes back         | `menu/menu_controls.go`                                |
| typing, backspace, enter, escape | in the feedback box: write, delete, send, leave | `menu/menu_feedback.go`                         |

## The editor

| Input                          | Does                                                      | Read in                                             |
| ------------------------------ | --------------------------------------------------------- | --------------------------------------------------- |
| `1` to `9`, `0`                | select the tool at that place of the toolbar              | `internal/game/client/editor/toolbar.go`            |
| left button                    | use the selected tool                                     | `editor/editor.go`                                  |
| arrow keys, mouse wheel        | pan, zoom                                                 | `internal/engine/window/camera/controller.go`       |
| left command + `z`, `y`, `s`   | undo, redo, save                                          | `editor/editor.go`                                  |
| escape                         | opens the editor's menu (Save, Cancel, Main menu)         | `editor/editor.go`, `menu/menu_editor.go`           |

The mouse position is in window coordinates, 1024 by 576. The engine follows the left and
right buttons and the turn of the wheel ([the engine](../explanation/engine.md#input-and-the-camera)).
