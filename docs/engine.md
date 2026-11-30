# The engine

What `internal/engine` gives the game: the loop, entities and their components, physics,
views, drawing, and input. Read this before changing anything under `internal/engine`, and
before writing game code that keeps an entity, steps a body, stacks a view, or draws, if
what it relies on is not plain from the call. Telemetry and profiling are in
[profiling.md](./profiling.md), and adding a system or a component is the `add-a-system`
skill.

The engine knows nothing of the game. `core` needs no window and is what the headless world
is built on; `window` opens one ([layering.md](./layering.md)).

## The loop

`internal/engine/core/loop` calls a delegate's `Update` and then its `Render`, once each per
tick. `internal/engine/window/run.go` is the delegate of the game: `window.Run` takes a
`window.Config` and a function that makes the first view.

- **An update is told the time that has passed, not the step.** There is no accumulator and
  an update is never run twice to catch up. `StepMs` only says when the next update is due.
  The leftover part of a millisecond is carried into the next update, so that the game does
  not run slow.
- **Updates are due on a fixed schedule**, one step apart, and not one step after the last
  one began: a late wake-up makes the next wait shorter. A loop that has fallen a whole
  step behind starts the schedule again from now.
- **Rendering is what gives way.** After 20 updates in a row that took longer than a step,
  the loop stops rendering until an update is on time again.
- The headless simulator and the tests do not use this loop. They call the same systems
  with `constants.StepMs` every time, which is what makes a run repeatable. Nothing in the
  world may depend on being told a whole step.
- Each update of the window: keyboard and mouse states advance, then the views update. Each
  render: clear, the views render, swap, then GLFW events are polled. Input is read after a
  render, so a stretch without rendering is a stretch without input.
- `Context.Quit` lets the running update finish, and the loop exits before the next one.
- Vsync is off. The loop paces frames itself.

## Entities, components, and systems

`internal/engine/core/ecs`.

- An entity is an id (`entity.Entity`), never reused. `entity.Manager` publishes `Created`,
  `Changed`, and `Removed`. Removing an entity only publishes: each other manager forgets
  the entity in its own subscriber.
- **Nothing is deferred.** A removal, a component change, and every event take effect
  before the call returns, in the middle of whatever system made it.
- A component is keyed by a type of its own: an empty struct, returned by the component's
  `ComponentType`. `component.TypedManager` is the typed way to read and write one kind.
  `internal/engine/core/physics/physics_component.go` is the pattern.
- **Adding a component an entity already has does nothing.** It does not replace the one
  that is there. Remove it first.
- A group is a named set of entities. A tag is a group that holds at most one entity, and
  an entity has at most one tag. Setting a tag that another entity holds panics.
- A `entity.Collection` is the entities that match a matcher (has these components, is in
  this group, has this tag), kept up to date on every `Changed`. It is how a system finds
  what it works on.
  - It is sorted by id, so that a system meets entities in the same order on every update
    and every run. The world's determinism rests on this.
  - `Entities()` returns a copy, so the collection may change while it is walked. It
    allocates on every call.
  - `Version()` changes when membership does, for a system that caches something derived
    from the members.
- A system is anything with `Process(elapsedMs)`, and may also have `Init` and `Exit`.
  `system.Manager.Add(system, layer)` runs layers in ascending order and, within a layer, in
  the order added. The manager does not know update from render: the game keeps one manager
  for each and decides when each is processed.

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
- `NewBasicFixture` takes the centre of a box and its half-extents.
- **Velocity is in world units per millisecond.** The movement system integrates per
  millisecond (velocity from force, then position from velocity), then damps linear and
  angular velocity by `exp(-2t)` with `t` in seconds. A body steered toward a speed settles
  below it.
- The movement system publishes `EntityMovedEvent` for every body that is not static, on
  every step, whether or not it moved.
- The collision system finds pairs through the `BodyIndex` (a grid), builds contacts by
  separating axes and clipping, and resolves them with ten passes of sequential impulses
  and then a positional correction. Two static bodies are never tested.
- **Contacts are resolved in the order of the entities' ids**, and not the order the index
  returns them, so that a step does not depend on how the grid is laid out.
- The bounce of a contact is fixed before the passes begin. Deriving it from the velocity
  during them would scale it down with every pass.
- **The `BodyIndex` knows where a body was at the last step.** A body moved by anything
  else is found where it was until the next step or a call to `Refresh`. The index may not
  be refreshed while it is being queried.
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

- **The origin is the top left and y points down**, in window space and in the world.
- A sprite is placed by its top left corner and rotated about `Origin`, which is relative
  to that corner.
- Drawing is `Begin`, then draws, then `End`. A draw outside of those panics.
- The batch is sent to the GPU when the texture changes, when it holds 1024 rectangles, when
  the view matrix is set, and on `End`. Draws that share a texture are kept together.
- `SpriteBatch.DrawText` draws through the batch, in the camera's space. `Font.Printf` draws
  in window space whatever the batch is doing, and is for the interface. Only printable
  ASCII is drawn.
- Options to a draw are functions over values and not pointers, so that a draw allocates
  nothing.
- Textures and fonts come from a `rendering.Assets`, which the game implements over files
  embedded in the binary (`assets/embed.go`). `TextureLoader.Load` caches by name and
  panics on a name that is not there.
- The engine's objects on the GPU are made on first use, the first point at which a context
  is known to exist. This is also why a view can be constructed and updated in a test
  without a window, as long as it is not rendered.

## Input and the camera

- `internal/engine/window/input`: a key or button is newly down when it is down in this
  update and was not in the last. The loop advances the states once per update, before the
  views. A key pressed and released between two updates is never seen.
- The mouse position is in window pixels. `Camera.Unproject` turns it into a point of the
  world.
- `internal/engine/window/camera`: a camera is a position and a zoom, clamped between 0.25
  and 1.25. `ViewMatrix` is given to `SpriteBatch.SetViewMatrix`, and `Bounds` is the part of
  the world in view, for drawing only what is.
- The engine context holds no camera. A view that looks around a world makes its own, and
  what shakes or steers it belongs to the game.
