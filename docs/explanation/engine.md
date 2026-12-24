# The engine

**Kind:** explanation

What `internal/engine` gives the game: the loop, entities and their components, physics,
views, drawing, and input. Read this before changing anything under `internal/engine`, and
before writing game code that keeps an entity, steps a body, stacks a view, or draws, if
what it relies on is not plain from the call. Telemetry and profiling are in
[profiling.md](./profiling.md), and adding a system or a component is the `add-a-system`
skill.

The engine knows nothing of the game. `core` needs no window and is what the headless world
is built on; `window` opens one ([layering.md](../reference/layering.md)).

## The loop

`internal/engine/core/loop` calls a delegate's `Update` and then its `Render`, once each per
tick. `internal/engine/window/run.go` is the delegate of the game: `window.Run` takes a
`window.Config` and a function that makes the first view.

- **The game has no step.** An update begins as soon as the render before it is done, and
  is told the time since the update before it began. There is no accumulator and an update
  is never run twice to catch up. Nothing caps the time: an update after a hitch is told
  all of it. The first update and the first render are told zero.
- **Time is told in whole milliseconds, and no other update is told zero.** The loop waits
  for the first whole millisecond before it begins an update (the `sleep` span), which is
  the one wait in it and holds it to under a thousand updates a second. The leftover part
  of a millisecond is carried into the next update, and the renders carry one of their
  own, so that neither the game nor what is drawn runs slow.
- **Every update is rendered.** Nothing skips a render when updates are slow: with no step
  there is nothing for an update to be late for.
- **What a system does in an update follows the time it is told, never the count of
  updates.** A turn or a timer that moves by a fixed amount each update runs faster on a
  faster machine. The game may hand its systems an update of no time, while the
  interaction menu slows the world ([client.md](./client.md)), so a system divides by
  nothing it is told.
- The headless simulator and the tests do not use this loop. They call the same systems
  with `constants.StepMs`, 8 ms, every time, which is what makes a run repeatable. That
  step is theirs alone. Nothing in the world may depend on being told a whole step.
- Each update of the window: keyboard and mouse states advance, then the views update. Each
  render: clear, the views render, swap, then GLFW events are polled. Input is read after a
  render.
- `Context.Quit` only asks. The running update finishes, its frame is rendered, and the loop
  exits where the next update would begin. Closing the window and the end of a timed
  profiling run ([profiling.md](./profiling.md)) stop it the same way.
- **`window.Config.OnRates`, if set, is told how fast the game went once for each second of frames**: updates and frames a second, the times the sprite batch sent what it held to the graphics card for each frame (`rendering.BatchStats`), the spread of the time of an update and of a frame (`Spread`: median, 99th percentile, longest, in milliseconds, kept in `spreadSamples` and sorted once a second), the time a frame took the CPU and the GPU, and how many collections of the garbage collector finished in the second and the longest pause of one (`GCs`, `GCPauseMs`, from `runtime.MemStats` once a second, which holds the last 256 pauses). The CPU time is the updates since the last frame and the drawing of this one, not the swap and the wait. **The GPU time is a `GL_TIME_ELAPSED` query** (`window/gpu_timer.go`) around the drawing of the frame, of a ring of three that is read when it comes round again, so that nothing waits for it; a frame whose query is not back is not timed, and `GPUMs` is negative in a second that read none. It is counted by the loop for whatever view is up and draws nothing, so it is how the true rate is read. The game points it at a line of the terminal ([client.md](./client.md#the-debug-overlay)).
- **`Context.Fail(err)` is how a view ends the game over something outside it**, such as a
  file it cannot read. A view's `Init` and `Update` return nothing, so the error is left on
  the context: the running update finishes, nothing is rendered after it, the views exit,
  and `window.Run` returns the error to `main`, which prints it and exits 1. It is called on
  the game's thread. What `menu.Load` builds runs off it, so a build that fails returns a
  view whose `Init` calls `Fail` (`unplayable` in `client/gameplay`).
- Vsync is off, so a swap does not wait for the display.
- GLFW and OpenGL are called only from the thread the program started on, which
  `internal/engine/window/init.go` locks the loop to. Work done on another goroutine, such
  as building a view behind the loading spinner ([client.md](./client.md)), touches neither.

## Entities, components, and systems

`internal/engine/core/ecs`.

- An entity is an id (`entity.Entity`), counted up from one and never reused.
  `entity.Manager` holds the topics `Created`, `Changed`, and `Removed`. It publishes the
  first and last itself, and whatever attaches something to an entity (the component and
  group managers) publishes `Changed`. Removing an entity only publishes: each other manager
  forgets the entity in its own subscriber.
- **Nothing is deferred.** A removal, a component change, and every event take effect
  before the call returns, in the middle of whatever system made it.
- A component is keyed by a type of its own: an empty struct, returned by the component's
  `ComponentType`. `component.TypedManager` is the typed way to read and write one kind.
  `internal/engine/core/physics/physics_component.go` is the pattern.
- **The components of one type are a slice by the id of their entity**
  (`component/manager.go`), so reading one is reading an element, with no map looked into.
  It rests on ids being handed out from one, in order, and never used again. A
  `TypedManager` keeps the slice of its type, and two made for one type hold the same
  components.
- **Adding a component an entity already has does nothing.** It does not replace the one
  that is there. Remove it first.
- A group is a named set of entities. A tag is a group that holds at most one entity, and
  an entity has at most one tag. Setting a tag that another entity holds panics, and giving
  an entity a second tag releases its first.
- A `entity.Collection` is the entities that match a matcher (has these components, is in
  this group, has this tag), kept up to date on every `Changed`. It is how a system finds
  what it works on.
  - **A collection hears only of changes made after it was made.** It does not look for the
    entities that already match, so collections are made with the world, before any entity.
  - It is sorted by id, so that a system meets entities in the same order on every update
    and every run. The world's determinism rests on this.
  - `Entities()` hands out the collection's own slice and copies nothing. The collection
    may still change while it is walked: a change after the slice was handed out writes
    another one, so the caller goes on over what the collection held when it asked. The
    caller does not write to it.
  - `Version()` changes when membership does, for a system that caches something derived
    from the members.
- A system is anything with `Process(elapsedMs)`, and may also have `Init` and `Exit`.
  `system.Manager.Add(system, layer)` runs layers in ascending order and, within a layer, in
  the order added. The manager does not know update from render: the game keeps one manager
  for each and decides when each is processed. A system added after the manager's `Init` is
  initialized as it is added.

## Events

`internal/engine/core/event`. A `Topic[E]` calls its subscribers in the order they
subscribed, before `Publish` returns. There is no unsubscribing.

- Hold a topic by pointer or as a field. Copying one copies its subscribers.
- A subscriber added while an event is being published first hears the next one.
- The game's topics are fields of the `World` (`internal/game/world/world.go`).

## Physics

`internal/engine/core/physics`. A body is a set of convex polygon fixtures with a position,
an orientation, and velocities. There are no circles: round things are octagons
(`NewOctagonFixture`).

- A body with no mass is static. `NewBody` finds mass and centroid from area and density and
  moves the fixtures' vertices to be about the centroid, changing the slices it was given.
- `NewBasicFixture` takes the center of a box and its half-extents.
- **A fixture knows its body** (`Fixture.Body`), from when `NewBody` is given it, and is
  part of that one body. Its place in the world (`VertexInWorldSpace`,
  `NormalInWorldSpace`) and a contact between two (`NewContact`) are asked of the fixture
  alone, so a fixture cannot be held against a body that is not its own. A fixture that
  no body was made of has no place in the world, and asking for one panics.
- **Velocity is in world units per millisecond.** The movement system integrates per
  millisecond (velocity from force, then position from velocity), then damps linear and
  angular velocity by `exp(-2t)` with `t` in seconds (`LinearDamping`). A body steered
  toward a speed with gain `g` settles at `g / (g + LinearDamping)` of it.
- **No body is moved further in a step than half its narrower side** (`Body.maxStep`),
  however fast it is going and however long the update. Collisions are found only where
  bodies overlap at the end of a step, and a body that went further could pass the middle
  of a thin one it had not yet touched and be pushed out of its far side: a wall is 4
  units thick. A body that is held back keeps its velocity and covers the ground over
  more steps, so a very fast body is slower on long updates. Only something small and
  fast meets the limit, which today is an object in a burst of air on an update of 16 ms
  or more: a scientist would have to go 3 units a millisecond in the simulator's step.
- **A force lasts one step.** `ApplyForce` pushes a body at its middle and
  `ApplyForceAt` at a point in the world, which also turns it by the cross product of
  the arm from its middle and the force; `ApplyTorque` only turns it. Each adds to what
  the next step of the movement system turns into velocity and then clears, so a push
  that lasts is applied on every update, and one applied after the movement system has
  run is felt on the next update. A static body takes none. Nothing in the game applies
  a force at a point.
- An orientation is in radians ([units and coordinates](../reference/units-and-coordinates.md)).
- The movement system publishes `EntityMovedEvent` for each body that a step moved or
  turned, and not for one it left as it was. A body that the collision system pushes is
  not announced. Nothing subscribes to the topic today.
- The collision system finds pairs through the `BodyIndex` (a grid), builds contacts by
  separating axes and clipping, and resolves them with ten passes of sequential impulses
  and then a positional correction. Two static bodies are never tested, and neither is a
  body whose component has `CollisionsDisabled` set. That flag is the only filter there is:
  no categories, no sensors. Such a body stays in the index, for whatever looks for what is
  near a point.
- **Contacts are resolved in the order of the entities' ids**, and not the order the index
  returns them, so that a step does not depend on how the grid is laid out.
- The collision system publishes `EntitiesCollidedEvent` for each pair of bodies it pushed
  apart, on every step that they overlap, with the direction they touch in and the
  velocities they met with. Bodies that rest against one another are announced on each
  step, and `ClosingSpeed` is what tells a blow from a touch. **They are published after
  the whole step is resolved**, so a subscriber may change a body, as the health system
  does when a blow kills.
- **The positional correction removes a share of an overlap that depends on the time that
  passed**, `1 - exp(-rt)` with `t` in seconds and `r` of `ln(5) / 0.008`, about 201
  (`penetrationCorrectionRate`): four fifths in 8 ms, exactly, which is what the simulator
  and the tests step by. It never passes the whole overlap, so a long update pushes bodies
  to where they touch and no further, and an update of no time moves nothing. An overlap
  of less than 0.01 (`penetrationAllowance`) is left alone. A share that did not depend on
  the time would leave resting bodies deeper the longer the updates were, so this one is
  held by tests that step by 1 to 32 ms:
  - Two boxes at rest, half a unit into one another, are left 0.100 deep after an 8 ms
    update and 0.020 after a 16 ms one, whatever updates of 1, 2, 4, or 8 ms came before.
  - A box pushed into a wall by a force that would walk it (0.0007 units per millisecond
    squared) rests 0.010, 0.010, 0.009, 0.011, 0.008, and 0.001 deep after each update of
    1, 2, 4, 8, 16, and 32 ms. How deep it is before the correction grows with the update
    (0.011 at 1 ms, 0.056 at 8 ms, 0.19 at 16 ms), since that is how far the force moves
    it in one.
- The bounce of a contact is fixed before the passes begin. Deriving it from the velocity
  during them would scale it down with every pass.
- **The `BodyIndex` knows where a body was at the last step.** A body moved by anything
  else is found where it was until the next step or a call to `Refresh`. The index may not
  be refreshed while it is being queried.
  - **A body without mass is looked at once**, when its entity joins the collection. Moving
    one, or giving its component another body, is found when the collection's members next
    change. The movement and collision systems likewise run over the bodies that had mass
    when their entity joined, and not over the walls.
- A world makes one collection of bodies (`physics.NewCollection`) and hands it to both
  systems and the index.
- A static body must not be given a force.

## Views

`internal/engine/window/view`. The `Manager` is a stack of views, the last one on top.

- Update runs from the top down, and every view is updated. A view is told whether it has
  focus: the top view has it, and focus passes to the view beneath only through an overlay
  (`IsOverlay`). A view that should stop while something is over it checks `hasFocus`.
- Render runs from the bottom up, over every view.
- `Add` and `Remove` take effect at once. A view removed during an update is not updated
  later in it.
- `NewTransitionView` wraps a view so that it fades in and out over 150 ms each way.
  **The view is not faded for it**: it multiplies `Transition.Alpha()` into what it draws.
  `Close` fades it out and then removes it. While closing it is an overlay and its inner
  view is not updated, so that the game beneath a pause menu resumes as the menu fades.
- `Manager.Clear` closes the views that can close and removes the rest.

## Drawing

`internal/engine/window/rendering`. One shader, one `SpriteBatch`, no framebuffers.

- Window space and the world share their axes ([units and coordinates](../reference/units-and-coordinates.md)).
- A sprite is placed by its top left corner and rotated about `Origin`, which is relative
  to that corner.
- Drawing is `Begin`, then draws, then `End`. A draw outside of those panics.
- **The batch is sent to the GPU when something about how it draws changes**: the texture
  (sprites of one atlas share one), the shader, the blend mode, or the view matrix, and when
  it holds 1024 rectangles, and on `Flush`. It draws in the order it is told and sorts
  nothing. `End` sends what is held only when the batch is not deferred: a batch is
  deferred for the frame of the window, which `windowLoop.Render` sets with `SetDeferred`
  around the views and ends with a `Flush` before it counts and swaps. In a frame, then, a
  system that follows another with the same state costs no send, and `Begin` and `End` are
  bookkeeping: `Begin` sets nothing in GL, and what a send needs (the program, its matrix,
  the blend) is set then, and only if it is not set already. A frame of a base at rest is the
  scene, the overlay, and the interface, drawn over the window with no target between them
  ([client.md](./client.md#the-gameplay-view)); one in which a ring moves the picture or the wind
  crosses it is the scene into its target, the composite, and the rest.
- **Whatever changes where drawing goes, or reads what was drawn, sends what is held first.**
  `TargetStack.Push` and `Pop` and `Context.Screenshot` do. Code that reads the framebuffer
  by `ReadPixels`, or clears it with `Clear`, outside a frame is not deferred and has nothing
  held; one that does so within a frame calls `SpriteBatch.Flush` first. A uniform of a
  shader is read when what is held is sent, and not when it was drawn, so one that changes
  between two draws with the same shader is followed by a `Flush` before it changes (the
  composite and the shockwave set theirs before they draw, and a shader that is not the
  default is sent at the `End` of the stretch that used it).
- **A rectangle is four vertices and six indices.** `Draw` writes the corners from the top left
  and clockwise, and one buffer of 16-bit indices, made once, draws each as the two triangles
  of its first, second, and fourth corner and its second, third, and fourth
  (`quadIndices`), so a sprite is 96 bytes sent to the card where it was 216. **A vertex is 24
  bytes** (`batchVertex`): position and texture coordinate as floats, a color as four bytes
  that GL reads as from zero to one, and `Snap`. The color of a draw is converted once for a
  run of sprites of one color, and each part is held to the nearest 256th, so a color is
  as much as one level of 255 off what it was asked to be, and nothing is brighter than one
  or below zero. That is no place for a number outside of that: **the shockwave's three
  numbers are a uniform** (`u_ring`) and each ring is sent on its own, since a uniform is read
  when what is held is sent.
- `FillRect` and `DrawLine` draw with a white pixel, which is a sprite of the atlas in the
  game (`SetWhite`) and a texture of the batch's own where there is none.
- **A `Shader` is a program the batch can draw with.** `rendering.NewShader` returns the
  compiler's log as an error. Its vertices are the batch's, so a shader reads `Position`,
  `TexCoord`, and `Color` and, if it declares them, `u_texture` (unit 0) and `u_projView`,
  which the batch sets. Other uniforms are the caller's (`SetFloat`, `SetVec2`, `SetColor`,
  `SetInt`), by name, found once and kept, and set whether or not the shader is in use. A
  name the program does not have is ignored, so ask `HasUniform` when it matters. A source is
  given to GL with its length, since `gl.Strs` puts no terminator after a string.
- **`SetShader` and `SetBlendMode` change what the batch draws with, between `Begin` and
  `End` only,** after sending what is drawn so far, and `End` puts the default shader and
  `BlendAlpha` back (sending what was drawn with them first), so one system's choice never
  reaches the next. The blend modes are alpha, additive, and opaque. The blend function is applied to alpha as well, so
  alpha over alpha is not alpha.
- **A `Target` is an image that is drawn into instead of the window**: a framebuffer object
  and its texture, in `TargetRGBA8` or `TargetRGBA16F` (which keeps what is above one or
  below zero, for what is summed or points either way). `Context.Targets` is the stack of
  where drawing goes: `Push` makes a target current, with a viewport of its size, and `Pop`
  puts back what was. **Targets change between a batch's `End` and its next `Begin`**, which
  both check, and `Clear` sets the current one to a color. A target's pixels are the
  framebuffer's and not the window's, so a target the size of the window is
  `Context.FramebufferWidth` across, and the batch's matrices, which are in units, fill it
  whatever its size.
- **`SpriteBatch.DrawFullscreen` draws a texture over the whole of what is drawn into,** in
  the space of the window whatever the view matrix is, and puts the matrix back. It is how a
  target is drawn from, with `BlendOpaque` to copy it and with `SetShader` to pass it
  through a shader. A frame drawn into a target and copied over the window comes out byte
  for byte as it would drawn to the window (`target_test.go` holds that, with translucent
  and turned sprites off the pixel grid).
- **`Target.Texture()` is the right way up.** GL stores an image bottom row first, so the
  texture has its vertical coordinates turned over and drawing it through the batch shows
  what was drawn. That is why it is drawn whole: a `Region` of it counts from the wrong edge.
  Drawing a target's texture while it is current reads what is being written, and GL does
  not define what comes of that.
- **Text is drawn through the batch, like anything else.** `SpriteBatch.DrawText` draws from
  an atlas of the one font's glyphs, between `Begin` and `End`, in the space the batch is
  drawing in: the world under a camera's matrix, the window under the identity. It takes the
  batch's shader and blend and goes into the current target, and is batched with the sprites
  around it, so text on the interface is drawn the way a sprite there is. `Font.Width` is how
  far drawing a piece of text moves the pen, and needs no window, as loading the font does
  not either. Only printable ASCII is drawn.
- **Text that stays as it is is laid out once.** `Font.Prepare(x, y, text, options...)` returns a
  `PreparedText`, the vertices of every letter as `DrawText` would write them, and
  `SpriteBatch.DrawPrepared` adds them to the batch as they are between `Begin` and `End`.
  The vertices are in the space the batch draws in, so text prepared for the window is drawn
  with the window's matrix. A 20 character line is 24 ns to replay and 302 ns to lay out. It
  is for the title of the objective, and a number or a count that
  changes once in a while and is prepared again when it does. The glyphs of the font have
  their part of the atlas worked out once, when the atlas is made, and not for each letter.
- Sprites are sampled to the nearest pixel and text is smoothed. That is `Texture.SetFilter`
  (`FilterNearest`, `FilterLinear`), and `SetWrap` says what a point past the edge gives
  (`WrapRepeat`, which is GL's own, or `WrapClamp`). Both are set on the image in the graphics
  card and so hold for every region and copy of the `Texture` value.
- Options to a draw are functions over values and not pointers, so that a draw allocates
  nothing.
- The atlas, the manifest of it, and the font come from a `rendering.Assets`, which the game
  implements over files embedded in the binary (`assets/embed.go`). There is no loader of
  single textures: a sprite is a name in the atlas, and `Context.Atlas.Sprite` panics on one
  that is not there.
- **The viewport is in pixels of the framebuffer, and a window is in units.** On a retina
  display the framebuffer is twice the window (`Context.FramebufferWidth`), so whatever is
  the size of the window on the screen, such as a target, is sized from the first. The
  batch's matrices are in units and do not care.
- `Context.Screenshot` and `ReadPixels` read the pixels back, top row first, and
  `ReadPixelsFloat` as floats, for a target that holds them. They wait for
  the card, so they are for a test and a screenshot, and not for a frame.
- **The tests that draw open a hidden window** (`rendering/gltest`, which a package calls
  from its `TestMain` and its tests draw inside `gltest.Run`), run on the main thread, and
  skip where there is no GL context. Inside one, fail with `assert`: `require` ends the
  goroutine that every such test runs on. `gltest` knows nothing of `rendering`, so the tests
  of both and of the game's render code use it.
- **A shader may read more than one texture.** `BindTexture(unit, texture)` puts a texture on
  a unit above zero, which is what the batch leaves alone (it binds each sprite's texture on
  unit 0 as `u_texture`), and `Shader.SetInt` points a sampler of the shader's own at the
  unit. Bind before the draw that is sent to GL, which is at the latest `End` of a stretch that
  uses a shader of the caller's.
- **A `FloatTexture` is a field of numbers for a shader**: two 32-bit floats a pixel, made
  all zero and replaced whole by `Update` (rows from the top, a vertical coordinate of zero
  at the first), sampled linearly and clamped at its edge. A map of vectors, one for each
  tile, is one.
- The sprite batch's buffers, its white texture, and the glyph atlas's texture are made on
  first use, the first point at which a context is known to exist. The shader program and
  the font are made with the window (`rendering.InitContext`). A test never calls that, so
  a view can be constructed and updated without a window as long as it is not rendered.

### Atlases

`dev/atlaspack` packs the art into a few large images and a manifest that says where each
sprite is, so that a frame can draw from one image and not change texture between sprites. It
is a module of its own that uses only the standard library, as `dev/soundgen` does, and it is
a generator in the sense of [conventions.md](../reference/conventions.md#generated-files): what it writes
is not committed. Run by hand, from the root of the repository, with the source tree and the
directory to write to:

    ./scripts/go.sh -C dev/atlaspack run . ../../assets/source ../../assets/atlases

- **A pack is a directory of the source tree with a `pack.json` in it**, and each pack is
  one atlas (or more than one, `<pack>-2`, if it does not fit in `maxSize`, 2048 by
  default). Its files are relative to the pack. `pack.json` has four lists, all optional:
  `sprites` (a `name`, a `file`, and an optional `rect` of `[x, y, width, height]` that cuts
  part of the file), `grids` (a sheet cut into cells of `cell`, `[width, height]`, from the
  top left, each named by `name` given its column and then its row, as `tile/%d_%d`, and a
  cell with nothing in it left out unless `keepEmpty`), `frames` (a `group`, a `file`
  with one `%d`, a `count`, and an optional `rect` for every file: the sprites are
  `group/1` to `group/count`, and the group is them in order), and `reserve` (a `name`
  and a size `w` and `h` of space left empty for the game to write into, such as the glyphs
  of the font). A sprite name is unique across every pack.
- **Every sprite is kept two pixels (`margin`) from every other, with its own edge pixels
  repeated in that space**, so that a neighbor does not show where a sprite is drawn off the
  pixel grid or scaled. The pixels inside are copied exactly as the file has them, and not
  blended or scaled. Sprites are never turned.
- **The same files give the same bytes**: sprites are placed in rows, tallest first and then
  by name, whatever order `pack.json` lists them in, and written the same way each time.
  `atlaspack`'s tests hold that, and that nothing overlaps and nothing leaves its image.
- **`manifest.json` is the whole of what the game reads besides the images**:

  ```json
  {
    "version": 1,
    "atlases": [{ "name": "game", "file": "game.png", "width": 512, "height": 512 }],
    "sprites": { "scientist/walk/1": { "atlas": "game", "x": 2, "y": 2, "w": 64, "h": 64 } },
    "groups": { "scientist/walk": ["scientist/walk/1", "scientist/walk/2"] }
  }
  ```

  A sprite's rectangle is in pixels of its atlas and does not include the margin. The
  version changes when the format does.
  `dev/atlaspack/testdata/manifest.golden.json` is a manifest as it is written, and a test
  holds the packer to it (`./scripts/go.sh -C dev/atlaspack test . -update` writes it again), and the
  engine's tests read the same file.
- **The engine reads it once, at game init** (`rendering.InitContext`, `LoadAtlas`): the
  images of `assets/atlases` go to the graphics card, and `Context.Atlas` has `Sprite(name)`
  and `Group(name)`, which panic on a name that is not there, `Has`, and `Names`. The game's
  `rendering.Assets` gives it `LoadManifest` and `LoadAtlasImage`. A sprite is a `Texture`
  that is part of an image, and `Texture.Region` is relative to the texture it is called
  on, so a sheet that is a sprite is cut as it was when it was a file. There is no `atlas`
  without `generate.sh`, as there is no sound.
- **The image of an atlas is smooth and a sprite is drawn as nearest.** Text is drawn from
  the same image as sprites, so that they do not change texture, and text wants a linear
  filter where a sprite wants a nearest one. A sprite is `Texture.Pixelated`, which puts
  one in the `Snap` attribute of each of its vertices, and the default fragment shader
  samples such a sprite at the middle of the texel it is over, where a linear filter gives
  that texel alone. A texture that is not an atlas's sprite is sampled as its image is set
  to, as it always was. A shader of the caller's, which has its own fragment shader, reads
  no `Snap`.
- **The atlas also holds two things the engine asks of it**: the sprite `white`, a pixel
  that `FillRect` and `DrawLine` draw from (`SpriteBatch.SetWhite`), and the space `glyphs`,
  which the engine writes the glyphs of the font into at init (`glyphAtlas.placeIn`), so
  that a rectangle and the text on it are one texture.

## Input and the camera

- `internal/engine/window/input`: a key or button is newly down when it is down in this
  update and was not in the last. The loop advances the states once per update, before the
  views. A key pressed and released between two updates is never seen, but a mouse button that was is down for the one update that follows, so a click is never lost.
- A key that the system repeats while it is held is down once. `IsKeyStruck` is the
  exception, for a key that edits text: it answers for the press and for each repeat.
- **Text is read as characters and not as keys.** `Keyboard.Typed` is what was typed
  since the last update, as the player's layout and shift make it. Nothing but a text box
  reads it, and what is typed with none open is dropped.
- **A keyboard can be captured.** `Capture` has the keyboard report no key and no character
  from then on, including the rest of the update, and `Captured` is a second keyboard that
  reports them. Keys are still followed, so what is held is down again after `Release`,
  which keeps the keyboard silent until the next update so that the key that released it
  reaches nothing. Whatever reads text from a game that goes on running, such as the debug
  console, captures, and so a control added later needs no check.
- Only the left and right mouse buttons are followed. What the wheel turns between two
  updates is added up and read as `ScrollDelta`.
- The mouse position is in the window's coordinates, which are the world's units at a zoom
  of one. `Camera.Unproject` turns it into a point of the world.
- `internal/engine/window/camera`: a camera is a position and a zoom, clamped between 0.25
  and 1.25. `Zoom` adds to the zoom and does not set it, and the zoom is about the middle of
  the window. `ViewMatrix` is given to `SpriteBatch.SetViewMatrix`, and `Bounds` is the part
  of the world in view, for drawing only what is.
- `Camera.SetOffset` displaces what a camera shows without moving it: `Translate` and
  `LookAt` go on moving the position beneath, and setting the offset back to zero leaves
  nothing of it. It is for an effect over the camera, such as the game's shake
  ([client.md](./client.md#the-camera)).
- The window cannot be resized. Its size is both what is drawn to and what a camera shows
  of the world at a zoom of one, so a world unit is a pixel there.
- `camera.Controller` pans with the arrow keys, a unit for each millisecond, and zooms with
  the wheel. The editor updates one. The game's camera follows the player and uses only its `Zoom`.
- The engine context holds no camera. A view that looks around a world makes its own, and
  what shakes or steers it belongs to the game.

## Decisions

Choices that were made between alternatives, with what each was chosen over and what it
costs. [README.md](../how-to/write-a-document.md#where-a-fact-goes) says what belongs here.

- **The game updates as fast as it can, and vsync is off.** Chosen over waiting out a step
  of 8 ms between updates, a number nothing had chosen for a reason, which holds the game to
  120 updates a second. Nothing paces it: the less time between updates, the sooner a key is
  acted on and the smaller the move each update makes. Left to the display, the swap of
  buffers would wait for it and hold the loop to the display's rate. On the default map the
  game runs at about 940 updates a second, each of 0.09 ms with a render of 0.39 ms. The cost
  is a core that is never left idle for longer than the wait for a whole millisecond, which
  was 54% of that run and falls to nothing as a frame comes to take a millisecond: the
  game uses as much of one core as it can get, and a laptop on its battery pays for it.
  The other cost is that the rate differs from machine to machine, so anything that
  counts updates instead of time shows it.
- **An update is not begun until a whole millisecond has passed**, where it could have
  been told zero. Chosen over handing out updates of no time, which most would be on a
  machine faster than a thousand updates a second: such an update moves nothing and still
  costs a pass over every system, the collisions included. No system fails on one (none
  divides by the time), and the game makes them itself while the interaction menu is
  open. The cost is the ceiling of a thousand updates a second that whole milliseconds
  bring, and a sleep that may wake late.
- **Bodies that may collide are found through an index, not by testing every pair.** Most
  bodies are walls that never move: on the default map 1,111 of 1,160, which made finding
  pairs most of a step. Each body that can be pushed asks the index what its bounds touch,
  so two walls are never a pair. The pairs are then put in the order of their ids, the
  order that testing every pair met them in, so a step comes out the same. The cost is
  the index's rule: it knows where a body was at the last step.
- **Round things are octagons.** Chosen over a box, whose reach changes a great deal as
  it turns where an octagon's hardly does. The navigation mesh is inset by the one radius
  that an octagon nearly has ([navigation.md](./navigation.md)). Every shape is still a
  convex polygon, the one kind the collision code knows.
- **A tag is a group that holds one entity.** Membership, the events that announce a
  change, and forgetting an entity that is removed are then the group manager's alone. The
  groups that hold tags are named apart (`tag:`), so a tag and a group may share a name.
- **Nothing is deferred.** An event is heard, and an entity or a component is gone,
  before the call returns. There is no queue to drain and no frame in which something is
  half removed. The cost is that a subscriber runs in the middle of whatever published, and
  that a collection which changes after it was handed out is copied once by that change.
- **Text is drawn by the batch alone.** The font library's own drawing (`Font.Printf`, a
  texture for each glyph and a program of its own, called outside `Begin` and `End`) is
  gone, and with it the dependency. Chosen over keeping it for the interface because it
  left its program bound for the next draw, could not be drawn into a target or through a
  pass, and was a second way to draw everything that was drawn. The cost was that every
  screen that printed moved onto the batch, which draws the same glyphs from the same face
  at the same size and differs only in the anti-aliasing of a few pixels in a thousand.
- **The engine is handed what it needs of the game** (`window.Config`: the title and size
  of the window, the font, the art) and imports nothing of it. The one place it
  knows the game's name is the `LUNAR_FEVER_` variables that `core/profiling` reads.
- **A reader of text takes the keyboard, and the game is not asked to look away.** While
  the debug console is open, `KeyboardState.Capture` has the keyboard report nothing, so a
  control that is added later is kept from the typing without a line of its own. Chosen over
  a flag on the game's context that every control checks, which is missed by the one that
  forgets, and over handing the game another keyboard, since the camera controller keeps
  the one it was made with. The cost is a second keyboard to read from for whatever took
  the first, and that a key held when the capture ends is newly down again for the game.
