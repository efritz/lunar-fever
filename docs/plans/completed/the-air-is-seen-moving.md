# The air is seen moving, with post-processing effects

For: the feature "The air is seen moving" in [goals.md](../goals.md). The owner asked for it
on 2026-12-04: animate wind rushing between rooms, with fullscreen distortion and heat haze
if the engine can be changed to allow it, and said that what exists in the rendering system
may be changed for something better.

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to.

## Goal

When a wall is breached or an open door lets two rooms even out, a player sees the air go:
a ripple in the picture along the way a body would be carried, strongest at the hole or the
doorway, thinning as the pressure evens out. The same machinery can later draw a shockwave
from a charge or a haze above the rover. Nothing about this reaches the world: the simulator
and the tests of the world are untouched.

## Context

Read [engine.md](../../engine.md#drawing) and [client.md](../../client.md#drawing) first.
`internal/engine/window/rendering` has one shader program (`ShaderProgram`), one
`SpriteBatch` that draws every sprite with it, one alpha blend function, and no framebuffer
objects: a frame is drawn straight to the window by `windowLoop.Render`
(`internal/engine/window/run.go`). The world already says which way the air goes:
`World.PressureForce(point)` is the flow field of every burst, and the debug overlay draws it
(`client/debug/pressure_render_system.go`, [rooms.md](../../rooms.md#seeing-it)).

Words that are this plan's own:

- **Target**: an offscreen image that a frame, or part of one, can be drawn into and then
  drawn from as a texture.
- **Distortion buffer**: a target the render systems draw displacements into, a vector for
  each pixel of how far to move what is under it. The composite pass reads it.
- **Composite pass**: the one fullscreen draw that turns the scene target, the distortion
  buffer, and the flow field into the picture of the window.
- **Flow field texture**: `PressureForce` sampled per tile into a small texture each frame,
  which a shader reads at the world position of each pixel.

## Plan of work

1. **Clean up the context.** Take the fixed-function calls that do nothing in a core profile
   out of `initOpenGL`, set the viewport from the size of the framebuffer (which is not the
   size of the window on a retina display), and give `Context` that size. Add
   `ReadPixels`/`Screenshot`, so that a later milestone can be shown to leave the picture as
   it was.
2. **A shader type, and the state a batch draws with.** `Shader` replaces `ShaderProgram`:
   uniforms by name, found once and kept, set without the program having to be in use.
   `SpriteBatch.SetShader` and `SetBlendMode` change what the batch draws with in the middle
   of a `Begin`, flushing first, and `End` puts both back. A test that opens a hidden window
   draws with them and reads the pixels back.
3. **Textures that can be filtered and clamped**, which a target or a data texture needs and
   which a sprite does not. `Texture.SetFilter`, `Texture.SetWrap`.
4. **Targets.** A `Target` over a framebuffer object, with a stack so that passes nest, and a
   fullscreen quad. Sized from the framebuffer.
5. **The frame in two halves.** The gameplay view draws layers up to the doors into the scene
   target, composites it to the window through a pass that changes nothing, and then draws
   the overlays and the interface over it. The picture must be pixel for pixel what it is
   today.
6. **The distortion buffer and the flow field.** Render systems draw displacement sprites
   from the bursts into the distortion buffer with the camera's matrix, the flow field is
   uploaded, and the composite shader moves the scene by the first and shows wind in the
   second.
7. **Ambient dust** that sits in a room and is disturbed. Motes hang in the air of every
   room in view, thinner as the pressure falls and gone from a room that has none, drift
   slowly, are carried by the wind of a burst out of the hull, are pushed aside by whatever
   walks or drives through them, and are blown outward by a breach. In steps, each a commit:
   7a the model, which asks the world only through functions and is tested without a window;
   7b the system that draws it, in a layer of the scene, looked at in the game; 7c the
   disturbances (bodies, breaches) and the tuning.
8. **Text through the batch.** `Font.Printf` and the `glfont` dependency go, and every piece
   of text in the game is drawn by `SpriteBatch.DrawText`, so that text is drawn like
   everything else: through the one batch, under the one shader and blend state, into
   whichever target is current, and so also through a post-processing pass where the frame
   calls for it. The menus, the editor's toolbar, and the debug panel are moved a screen at
   a time, each checked against a screenshot taken before the change
   (`Context.Screenshot`), since the layout of the two paths has to agree to the pixel or
   the difference is found and settled on purpose. This is part of what finishes the plan,
   and may be done after the effects above.

## Validation

- A test of the rendering package opens a hidden window where there is one, and skips where
  there is not (CI without a display, the Claude sandbox). It draws with each blend mode and
  with a custom shader and reads the pixels back.
- After milestone 5, a screenshot of the default map taken through the new path equals one
  taken through the old, and a frame costs no more than a few percent more
  (`telemetry` spans per pass, [profiling.md](../../profiling.md)).
- **Nothing draws text but the batch.** `Font.Printf`, `glfont`, and the rule about calling
  something outside `Begin` and `End` are gone from `internal/engine/window/rendering`, and
  `grep -rn "Font\.Printf(" internal` finds no call. The screenshots of the
  menus, the editor, and the pause and feedback screens before and after are the same, or
  differ where this plan says they do.
- Throughout: `./scripts/check.sh` passes, and the simulator's output does not change, since
  none of this is in the world.

## Progress

- [x] 2026-12-04: 1. Clean up the context.
- [x] 2026-12-04: 2. A shader type, and the state a batch draws with.
- [x] 2026-12-04: 3. Textures that can be filtered and clamped.
- [x] 2026-12-04: 4. Targets.
- [x] 2026-12-04: 5. The frame in two halves.
- [x] 2026-12-04: 6. The distortion buffer and the flow field.
- [x] 2026-12-04: 7. Ambient dust.
- [x] 2026-12-04: 8. Text through the batch.

## Decisions

- 2026-12-04: D (a shader that moves noise along the flow field) and E (a distortion buffer
  drawn into by sprites) are built together, over client-side streaks alone, because the
  engine work is the same and E is what a shockwave or a heat haze would reuse. Streak
  sprites (option A) stay as the fallback if the engine work is given up.
- 2026-12-04: `NewShader` returns an error where `NewShaderProgram` panicked, so that a
  shader that does not compile can be tested. `InitContext` is where that becomes the game's
  failure. Uniforms are set with `glProgramUniform*`, which GL 4.1 has, so a setter does not
  depend on which program is in use.
- 2026-12-04: `Font.Printf` is not retired in milestone 2. It is called from about twenty
  places that draw outside a `Begin`, and moving them onto the batch's text is a change to
  how every menu looks that wants its own check. The owner, the same day: it is deferred and
  not dropped. It is milestone 8 and part of what finishes this plan, so that the engine
  ends with one way to draw anything. Until then it is kept on its rule (call it outside
  `Begin` and `End`).

- 2026-12-04: milestone 7 is ambient dust and not debris carried by the wind, which the
  owner found far more interesting. Chosen over debris that is only thrown at a breach
  because it shows the state of the air all the time: a room's dust is thinner as its
  pressure falls and gone when it is empty, so the player can see a room lose and regain its
  air. **There is no stored per-room state**, which this plan first expected it would need:
  the dust of a room is whatever motes are in its tiles, and how much a room is to have
  comes from its pressure each frame (`RoomState`), so a room keeps its dust through a merge
  or a split without being told of either. Dust is only simulated where the camera looks,
  with a margin, and a tile that comes into that range is filled to the density it would
  have had, so panning does not show it growing in.
- 2026-12-04: 7a and 7b are done: the model, tested without a window (density by pressure,
  the room emptied and refilled, the wind, walls and doors, the view, the cap, a seed), and
  the system in layer 4 of the scene. Seen in the game with the throwaway program: specks
  over the floor of the room and none on the regolith, and after a hull breach the room
  that vented has lost most of its dust where the sealed room beside it keeps its own. The
  first density of 0.9 was invisible against the light floor and is 2.2 with larger, darker
  motes. How it looks in motion is not something a screenshot says.
- 2026-12-04: 7c is done: a body that moves drags dust along and pushes it aside, and a
  breach throws it outward (`disturb`, `blast`, tested without a window). Seen in the game
  after a breach between two rooms: short streaks of dust radiate from the wall on both
  sides, with the ring through the picture. A step of the dust of a map as large as the
  default, all in view, takes about 12 microseconds (`BenchmarkDustStep`).
- 2026-12-04: dust is the client's and not the world's. It pushes nothing, so the world's
  determinism and the simulator are untouched, and it draws on `math/rand` as the camera
  shake does, and counts its time in the frames.

## Discoveries

- 2026-12-04: milestone 8 is done. `Font.Printf` and `glfont` are gone, and every screen that
  printed draws through the batch: the main, editor, objective, and feedback menus, the
  editor's toolbar, and the debug rates. Each was captured before and after with a
  throwaway program that drove the real views and read the framebuffer back, and put side
  by side enlarged. The layout, the wrapping, and where every glyph is are the same, and
  between 0.01% and 0.05% of the pixels of a screen differ, by a shade of anti-aliasing:
  74 pixels of the main menu, 237 of the feedback box, 156 of the editor's bar. (The first
  capture of the editor showed a green square that the second did not, which was the tile
  under a mouse that the harness never moved, and not text.) `Font.Width` is the atlas's
  advances, which `glfont` truncated to whole pixels, and the hinted face has none that are
  not, so no width changed.
- 2026-12-04: `gl.Strs` copies the bytes of a string and adds no terminator after them,
  though its documentation says it takes strings with or without one. `compileShader` handed
  its result to GL with no length, so a compile read whatever followed the source in memory,
  and a source that was long enough failed one run in four with a syntax error on a line
  past the end of the file. The default shaders had survived it by luck. It showed as a
  test that failed under `check.sh` and not alone, and was found by running the GL tests
  forty times in parallel. `ShaderSource` is now given the length.
- 2026-12-04: a hidden window and a GL 4.1 core context can be made inside the Claude
  sandbox, so the tests that draw run there and need no skip in practice. The main goroutine
  has to be the one that makes the window (a locked main thread), which `TestMain` does.

- 2026-12-04: milestone 6 goes in steps, each a commit. 6a is engine support: textures on
  more than one unit (`BindTexture`), a two-float `FloatTexture` for the flow field, a
  `vec4` uniform, and the GL test harness moved out to `rendering/gltest` so that the game's
  packages can test their shaders. 6b is the composite pass with the distortion buffer and
  the shockwave of a breach drawn into it. 6c is the flow field and the wind it moves.
  6d is the door and the hull, tuning, and looking at it.
- 2026-12-04: 6b is done: `client/effects` has the composite pass, the distortion buffer (a
  float target at half the window), and the ring that a breach sends through the picture.
  Seen in the game with the throwaway screenshot program: the tile grid bends in a ring
  around a breached wall, the ring spreads over the next 400 ms, and the HUD is untouched.
- 2026-12-04: 6c and 6d are done together: the flow grid and its texture, the wind in the
  composite shader, and the share of the force on the tile across a hole, which carries the
  wind through a doorway and out of the hull. A hull breach seen in the game with the
  throwaway program: the wind streaks converge on the hole across the room, strongest at it,
  and the HUD is not moved. The constants are chosen by eye, and wanted a second look from
  the owner (`wind` and `streaks` in the composite shader).
- 2026-12-04: the frame through a target is the frame drawn directly, to the byte: in a test
  of the rendering package with translucent, turned sprites off the pixel grid, and in the
  game, where a screenshot of the default level after ten frames is byte-identical before
  and after (taken with a throwaway program that wrapped the gameplay view, not committed).
  Three thousand frames took 3.2 to 3.7 seconds on the old path and 3.2 to 3.5 on the new,
  which is inside the run-to-run noise.

## Outcome

Finished 2026-12-04, the day it began. A player sees the air go: a ring goes through the
picture of the base from a breached wall, streaks of wind run along the way the air goes
toward a hole or through an open door, dust hangs over every room in view and thins and goes
with the room's air, and a body that moves stirs it and a breach throws it. All of it is in
the client, so the world, the simulator, and the mesh hashes are as they were.

What the engine gained, in the order it was built: a shader type, blend modes, and textures
that are filtered and clamped; render targets on a stack; the frame in two halves with a
composite pass between them, which is the frame to the byte until an effect says otherwise;
textures read on more than one unit and a field of floats for a shader; a GL test harness
that the game's packages use too, which skips where there is no window; and all text through
the one sprite batch, with `Font.Printf` and the font library gone. What the client gained
is `client/effects`.

What was not done as planned, and where it is: the constants of the wind and the dust are
chosen by eye and want the owner's eye (debt.md, under Effects). The wind through an open
door was tested in its parts and was not watched in the running game. The dust is seen as
stills only. Debris thrown at a breach, which was the first form of milestone 7, was given up
for ambient dust at the owner's word.

What to do differently: the screenshot program that this plan used four times (a view that
wraps the real one, adds a transparent view above all others to take the picture last, and
injects keys) cost an hour to get right each time it was made again, and the layering check
had nowhere to let it live. It should be a committed tool, `dev/`, with the check told of it
(the struggle log has the entry). Two bugs that were already in the code came out of the
work and are fixed: `gl.Strs` adds no terminator and the shader compiler was given none, and
a hull burst was worked out again on every update that a door passed air on.

