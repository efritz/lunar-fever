# Sprites are drawn from one packed atlas that the build makes

For: the item "A frame makes 38 draw calls for 14 batches" in [debt.md](../debt.md). The
owner asked for it on 2026-12-04, after an audit of sprite management and rendering: reorganize
the art, make a tool that packs it into an atlas with a manifest the game reads, make the build
pack and then compile, load everything at game init, and leave the render systems with
placement and not loading. The same audit's findings a to k, and indexed quads, are folded in
below so that nothing is done twice.

**The packer lands first, and the rest is staged after it** (the owner's order).

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to.

## Goal

A frame of the default map makes four or five draws to the graphics card where it makes 38:
the scene, the distortion, the composite, the overlay, and the interface each draw from the
one atlas, and a system that follows another with the same state costs no `Begin`, `End`, or
flush. A render system says where a sprite goes and which one, by a name a test checks, and
loads nothing. Art is added by putting a PNG in the source tree and running the build. It is
seen in the count of draws that the debug overlay shows, in screenshots of still screens that
are the same to the byte, and in tests that read pixels.

## Context

**Today** (`internal/engine/window/rendering/textures.go`, `texture_loader.go`,
`assets/embed.go`):

- 47 PNGs (before milestone 3 moved them), each its own GL texture, loaded by name on first
  use from a render system's `Init`. Frames of an animation are a file each (`LoadFrames`). `base.png`,
  `fixtures.png`, and `regolith.png` are sheets cut with `Region(x*64, y*64, ...)`, and those
  numbers are scattered through `maprender`, `door_render_system.go`, the menus, and the rover.
  Every image is exactly the size the code crops it to.
- `SpriteBatch` flushes at every `End` and at every change of texture. One frame of the
  default map: 14 `Begin`s, 38 flushes, 645 sprites. Scientists were 22 flushes (a body, then a
  head, for each of eleven), the rover 3, and each interface system 2 (a rectangle from the
  batch's white pixel, then text from the glyph atlas).
- Text is drawn from a glyph atlas the engine rasterizes from the font at init
  (`glyph_atlas.go`), a texture of its own.
- Generated files are not committed (the sounds, by `dev/soundgen` from `scripts/generate.sh`,
  which `check.sh`, `run.sh`, and a release run). Read [../../conventions.md](../../conventions.md)
  on generated files and the `# generates:` lines `harness-lint` reads. Drawing is in
  [../../engine.md](../../engine.md#drawing), the render systems in
  [../../client.md](../../client.md), and the measurements in
  [../../profiling.md](../../profiling.md#drawing).

**Words.** The *source tree* is the directory of committed art, and a *pack* is a directory of
it that is packed into one atlas (there is one pack, `game`). The *atlas output* is where the
build writes the atlas and the manifest, and nothing commits it. *atlaspack* is the packer,
a module under `dev` beside `soundgen`. A *sprite* is a named rectangle of an atlas, a *group*
an ordered list of sprites (the frames of a walk), and the *manifest* says where each is.
Until the files exist these are written without paths, because the paths a document names
are checked.

## Plan of work

### Phase A: the packer lands

1. **Count the draws, and keep the count.** The batch counts `Begin`s, flushes, and sprites
   (`SpriteBatch.TakeStats`), and the loop reports updates and frames a second and draws a
   frame once a second to the terminal the game was started in (`window.Config.OnRates`), which
   draws nothing in the window. Record the baseline (14, 38, 645) here.

2. **atlaspack.** A module of its own, standard library only, run as `soundgen` is (`go -C`
   the module, `run .`, the source tree and the atlas output as arguments). For each pack it
   reads `pack.json` and writes the atlas PNG and one manifest.
   - **`pack.json`**: `sprites` (a name, a file, and optionally a rectangle of it), `grids` (a
     sheet cut into cells of a size, each named from a pattern of its column and row),
     `frames` (a group, a file pattern, a count, optionally a rectangle: the frames are
     the sprites `group/1` to `group/count`), and `reserve` (a name and a size of space the
     game fills itself, for the glyphs).
   - **Deterministic**: sorted by height then name, shelf-packed, the same bytes on every run,
     never rotated. Every sprite has a margin of two pixels of its own edge pixels, so a
     neighbor does not show where a sprite is drawn off the pixel grid or scaled.
   - **The manifest** is JSON: the atlases (name, file, size), the sprites (name, atlas, x, y,
     w, h), and the groups (name, sprites in order). Its schema is written in
     [../../engine.md](../../engine.md#drawing) and held by a test on each side of it (the
     packer's, and the loader's, which read the same fixture).
   - `scripts/generate.sh` runs it after `soundgen`; its `# generates:` lines and `.gitignore`
     gain the atlas output. **Nothing it makes is committed.** A failing packer fails the
     `generate` step of `check.sh`, which is what holds `pack.json` to the files. That hook
     goes in with the art (milestone 3), since the packer has nothing to read before it; the
     packer's own tests run as the `atlaspack` step of `check.sh` from this milestone.
   - It is checked and run, and the game does not read its output yet.

3. **Reorganize the art.** `git mv` the textures into the source tree under one pack, named
   for what they are and not for the file they came from: the sheets under `world`, the
   rover's parts under `rover`, and the scientist's frames under `scientist` by group (`walk`,
   `run`, `interact`, `idle`, `death`, `head`), numbered from 1. `idle_1` and `explosion.png`
   are not loaded by anything and are dropped. `pack.json` lists it all, and `assets/embed.go`
   and the call sites that name a texture change to the new names, so the game works as
   before from single files. Still screens are the same to the byte.

   Phase A ends here. The owner sees the atlas it makes, and Phase B begins.

### Phase B: the game draws from the atlas

4. **The engine reads the atlas.** `rendering.Atlas`: `Sprite(name)` and `Group(name)`, which
   panic on a name that is not there, as `TextureLoader.Load` does, and `Names()` for tests.
   `Texture.Region` is made relative to the sprite it is called on, so that a sheet that is a
   sprite of an atlas is cut as it was when it was a texture. `rendering.Assets` gains
   `LoadAtlas`, which `assets/embed.go` implements. `InitContext` loads and uploads the atlas
   **once at game init, before the first frame**. The space the packer reserved is where the
   engine blits the glyph atlas at init, so text is drawn from the same texture (a test holds
   that it fits), and the atlas holds a white pixel that `FillRect` and `DrawLine` use, so a
   rectangle between sprites or before text is not a change of texture. `TextureLoader` goes.

5. **The sprites package.** Hand-written typed handles built once from the atlas
   (`Scientist{Walk, Run, ...}`, `Rover`, `Tiles`, `Fixtures`, `Door`, `Regolith`, `Icons`),
   and a test that loads the real manifest and holds that every name it asks for is in it.
   `client.GameContext` carries it. The render systems, the menus, the editor, and
   `maprender` take what they draw from it and keep only placement; the numbers of the sheets
   leave them. **(Finding a)** A scientist's animation holds the frame index, and the
   sprites say which texture it is, which retires `IndexFunc` and `ContainsFunc` on every
   scientist on every frame. **(Finding i)** What the inventory HUD works out for every slot on
   every frame (the layout, the width of a letter, the name of a kind) is worked out once.

6. **A flush is for a change, not for an `End`.** `End` stops flushing. The batch flushes
   when the texture, the shader, the blend, the target, or the view matrix changes, when
   it is full, and at the end of the frame, so a `Begin` that finds the state the last `End`
   left costs nothing and draws are in order as they were. This covers the lazy `Begin` of the
   audit, and the workarounds that draw every square and then every letter (finding f)
   are deleted from the badges, the inventory, `labelPlates`, and the radial menu.

7. **Indexed quads.** Four vertices and six indices (from one buffer made once) for each
   sprite, where six vertices are written now. The vertex is what it was, so no shader
   changes, and a sprite is 128 bytes and not 192.

### Phase C: what is left of the audit

8. **Finding e, and the static text (d).** The UVs of a glyph are stored in it when the
   atlas is made, where `DrawText` divides four times for each. A piece of text that never
   changes (the legend of the controls, the title of the objective) is laid out once into
   vertices that are replayed (`PreparedText`), where it is about 180 quads a frame now.
9. **Findings b, c, and the like in `scientistRenderSystem`.** A scientist's animation is
   found by a slice kept by entity and dropped on `EntityRemoved` (b). The drivers of the
   rovers are collected once a frame where each scientist asks every rover (c).
10. **Findings g and h.** What the player could work at is worked out once an update in the
    controls layer and kept on `GameContext`, with `AnyEnabled` in the place of the slice
    `Choices` builds to be asked whether it is empty (g). `Objective()` recounts the npcs at
    most once an update, behind a counter, so that nothing has to hear of a death (h).
11. **Findings j and k.** A menu entry is made upper case once and not on every frame (j). The
    badge and the health bar of an npc are drawn by one system in one pass (k).
12. **Color packed to four bytes.** The shockwave's three numbers move from the color to a
    uniform it is given, and the color of a vertex is four bytes, which takes a vertex
    from 32 bytes to 20.
13. **Documents, and the proof.** Update [../../engine.md](../../engine.md#drawing),
    [../../client.md](../../client.md), [../../conventions.md](../../conventions.md) on generated
    files, [../../profiling.md](../../profiling.md#drawing), the debt, and this plan's outcome.

Left out on the owner's word: the dust's squared-distance reject, the composite bypass when
there is nothing to distort, per-tile pressure for the dust, and the flow field. They stay in
the audit's report and in [debt.md](../debt.md).

## Validation

- `./scripts/check.sh` passes from a clean checkout, which has no atlas output: the build
  makes it, as it makes the sounds. Generating twice changes nothing.
- **The count of draws falls**, read from the debug overlay or `TakeStats` over 150 frames of the
  default map: flushes from 38 to five or fewer, sprites the same 645 (a body and a head are
  still two sprites). `BaseRenderer.Render` stays at 23 µs, and the frame rate is recorded at
  each step in Progress.
- **Still screens are the same to the byte**: the pause menu and the editor (the objective
  panel is laid over a game that is running, and is not still) by `./scripts/screenshot.sh`, before and after each milestone that changes drawing. A
  moving scene is compared by looking. `target_test.go` holds that a frame drawn into a target
  is the window's frame, and still must.
- A test of each: the packer places nothing over anything, keeps every margin, and writes the
  same bytes twice; the manifest reads back what the packer wrote; every name the sprites
  package asks for exists; no rectangle leaves its atlas; a flush happens exactly on a change
  of state; an indexed quad is the rectangle the six vertices drew.
- Not to change: the simulator and the headless packages, the mesh hashes, and what `-random`
  prints.

## Progress

One commit for each, to `main`, with the frame rate before and after in the line below it.

- [x] 2026-12-04: 1. The draws are counted, and shown on the terminal and not in the
  window. Baseline on the default map, before any of this: about 950 fps, 38 draws a frame.
- [x] 2026-12-04: 2. atlaspack, with its tests and its step of `check.sh`. The hook in
  `scripts/generate.sh` went in with the art, in 3, since the packer has nothing to read before.
- [x] 2026-12-04: 3. The art reorganized under the source tree, one pack (`game`), with the
  hook in `scripts/generate.sh`. The atlas it makes is 1024 by 764, 58 sprites, 72% sprite.
  The game still draws from the single files, by their new names.
- [x] 2026-12-04: 4. The engine reads the atlas, with the glyphs and a white pixel in it.
  Sprites are `Pixelated` and drawn as nearest by the default shader (a `Snap` vertex
  attribute); text stays smooth. Nothing but text and rectangles draws from it yet.
  Still screens (editor, pause) are the same to the byte. 38 draws a frame became 35, at
  about 1000 fps.
- [x] 2026-12-04: 5. The sprites package, with every system and menu placed on it, and
  `TextureLoader` gone; finding a (frames carry their pose and place) and finding i (the
  inventory HUD works out its slots and letters once). Still screens are the same to the
  byte. **38 draws a frame became 12** (scientists 22 to 1, rover 3 to 1, each HUD 2 to 1),
  and the rate stays at about 975 fps: the loop waits for a whole millisecond (engine.md,
  the loop), so the counter cannot rise above 1000 and a frame is never under 1 ms there.
- [x] 2026-12-04: 6. A flush is for a change. `End` defers in a frame (`SetDeferred`, set by
  the window loop around the views), a send happens on a change of texture, shader, blend,
  or matrix, on a change of target, and before the swap; `Begin` sets nothing in GL. Still
  screens are the same to the byte, and a breach (the custom shaders) draws as before. **12
  draws a frame became 3**, at about 975 fps (the loop is the limit, as before).
- [x] 2026-12-04: 7. Indexed quads: four vertices and six indices (one buffer, made once)
  for each sprite, and 144 bytes sent where 216 were. A render of 32 by 18 tiles went from
  25.2 µs to 21.7 µs, and `Draw` from 16.6 ns to 15.6 ns. Still screens are the same to the
  byte.
- [x] 2026-12-04: 8. Glyph textures worked out once (finding e) and prepared text
  (finding d): the legend of the controls, the title and progress of the objective, and the
  health number are laid out once and when they change. A 20 character line is 24 ns to
  replay and 302 ns to lay out. The pause screen (the game frozen, HUD and all) is the same
  to the byte.
- [x] 2026-12-04: 9. Findings b and c: a scientist's animation is found in a slice by its
  entity id and dropped when the entity is removed, and the drivers of the rovers are found
  once a frame where each scientist asked every rover.
- [x] 2026-12-04: 10. Findings g and h: what the player could work at is looked for once an
  update (`client.Reach`, 52 ns and no allocation) and `AppendChoices` writes into a list that
  is kept; the objective is counted at most once for each update (`GameContext.Updates`).
  The `e` prompt still shows.
- [x] 2026-12-04: 11. Findings j and k: a menu entry is made upper case once, and the
  badge and the health bar of an npc are drawn by one system in one pass
  (`npcOverlayRenderSystem`).
- [x] 2026-12-04: 12. Color in four bytes: a corner is 24 bytes where it was 36 (96 a
  sprite sent where it was 216 before indexing), and the shockwave takes its three numbers
  as a uniform, a draw for each ring. **No faster here**: a render of 32 by 18 tiles is 23.9 µs
  either way, and `Draw` 19.3 ns against 18.6 (it was 24.5 before the last color was
  remembered), so the gain is the bandwidth, which this machine does not show. Pixels
  differ from before by at most 1 of 255 in a channel, in 0.4% of the editor and 0.05% of
  the pause screen.
- [x] 2026-12-04: 13. Documents, and the proof: `engine.md`, `client.md`, `conventions.md`,
  `layering.md`, `profiling.md` (with the table of before and after), and the debt. The plan is
  finished.

## Decisions

- 2026-12-04: **One atlas, not three**, because with the flush moved to a change of state the
  scene is then one draw, where three would still switch between the world, the scientists, and
  the dust. The art is about 300 KB and fits 2048 by 2048. Heads are no longer drawn after
  bodies to save a flush, since both are in one atlas.
- 2026-12-04: **Nothing made by the build is committed**, the atlas and its manifest as the
  sounds. A bare `go build` needs `generate.sh` first, as it does today.
- 2026-12-04: **Names are hand-written handles checked by a test**, not generated constants:
  a second generated file would have to exist before anything could be compiled or opened.
- 2026-12-04: **Glyphs go in the atlas** at a space the packer reserves, which the engine
  fills at init, so the packer needs no font library.
- 2026-12-04: **The atlas image is smooth, and a sprite of it is snapped to its texel in the
  default shader**, because one image has one filter and text wants linear where sprites
  want nearest. The other way (a nearest image and text smoothed by four reads in the
  shader) would have changed the pixels of every piece of text. This costs a vertex attribute
  (`Snap`) that milestone 12 packs with the color.
- 2026-12-04: **The interactable and the objective are kept per update**, in the client and
  the world's accessor, so the headless world is unchanged. **Drivers are collected per frame**
  in the render system, with no change to the world.
- 2026-12-04: Dust and composite items are skipped for now.
- 2026-12-04: **The rate is read from the terminal, and there is no on-screen counter** (the
  owner's word): the `fps` display of the debug overlay is removed, and the loop, not
  gameplay, counts, so it covers menus too. A terminal that is not a panel prints nothing.

## Discoveries

- 2026-12-04: a frame of the default map: 14 `Begin`s, 38 flushes, 645 sprites. Scientists
  22 flushes, rover 3, controls, health, and objective interface 2 each. Two batches were
  empty. Counted with a temporary counter in `SpriteBatch`.
- 2026-12-04: every source image is exactly the size the code crops it to, so packing each
  whole loses nothing.

## Outcome

Finished the day it began, in thirteen commits.

**Against the goal.** A frame of the default map is 3 draws, where it was 38: the scene into its
target, the composite, and the interface (and an overlay of npcs and prompts when one is in
view). Everything but the picture of the world is drawn from one atlas that `dev/atlaspack`
packs from `assets/source` and `generate.sh` makes, which the game loads once at init; a render
system takes its sprites from `GameContext.Sprites`, and a test holds that every name it asks
for is in the atlas. The measurements are in [../../profiling.md](../../profiling.md#drawing):
the scene went from 0.074 ms to 0.035 ms, `scientistRenderSystem` from 0.023 ms to 0.001 ms,
and `render` from 0.487 ms to 0.422 ms. The loop holds the game under 1000 frames a second
whatever is drawn, so the rate stayed at about 930 to 975 and says nothing of this; the terminal
shows it anyway, with the draws a frame, because the owner asked for a count that draws
nothing.

**What went in that the plan did not say.** The rate on the terminal (milestone 1, after the owner
asked for it); a `Snap` attribute and a default shader that samples a sprite of the atlas
from the middle of its texel, which is what lets one smooth image hold sprites that are drawn
as nearest and text that is smooth (the other way would have changed every pixel of text);
`rendering.FrameQueue` made generic, so that a frame can carry its pose; `ReadAtlasManifest`,
which reads an atlas with no window, for the test of the sprites; and `Reach` and
`GameContext.Updates`.

**What the measurements did not support.** Packing a color into four bytes (milestone 12) is no
faster on this machine: it was 30% slower on the CPU until the last color was remembered, and
is level with six floats now, with a third of the data sent. It is kept for the bandwidth,
which nothing here shows, and it costs one level of 255 in a channel in a few pixels. Drawing a
rectangle as an index of four (milestone 7) was 14% on the render of the map. The deferral of a
flush (milestone 6) is what took the draws from 12 to 3, and it saves little time on this machine
because the cost of a frame is the swap.

**What was left out**, on the owner's word, is in [../debt.md](../debt.md): the dust against every
body, the air asked of the world for every mote, the composite when nothing moves the picture,
and the flow field. Heads were not drawn after bodies (the atlas made it unnecessary).

**For the next plan.** The harness found that `check.sh --short` does not catch a stale path in a
plan until `harness-lint` runs it, which it does; and that a frame can only be shown the same
to the byte where it is still, which the objective panel is not, so the pause menu and the
editor are the screens that say. A shader that takes a number outside of zero to one takes a
uniform and a `Flush`, and a test of drawing that reads pixels after a deferred batch has to call
`Flush` first.
