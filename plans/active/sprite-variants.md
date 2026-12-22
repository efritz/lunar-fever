# Sprite variants: a scientist is drawn in a look of its own over one set of body animations

**Draft.** Written ahead at the owner's request (through the supervisor, 2026-12-22), from the code
at `2f073c8`, and not started. It names files and functions that will move before it is built, so it
is read against the code again before its first milestone ([README.md](../README.md)).

For: *Sprite variants*, in the table of [goals.md](../goals.md), added there for this plan, since the
work was only asked for: the owner asked for a styled look applied onto a base body animation (a
security guard's uniform over the human walk cycle, for example), and **decided to build it on a UV
lookup, with layered sprites as the fallback** (the owner, 2026-12-22).

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to. It is deleted in the commit that
finishes the work, after what it established is in [docs](../../docs/README.md).

## Goal

Every scientist is drawn from one set of body animations in a **look** of its own: a skin tone, a
hair color, a build, and the outfit of its role (a lab coat, a freight handler's coveralls, a security
guard's uniform, a medic's scrubs, an engineer's overalls). A new outfit, skin tone, or hair color is
one small image or palette and changes every frame of every animation at once, with no frame redrawn;
the role reads from the clothes and not from a tint, and the infection still reads as green over
whatever is worn. It is seen in the game (a crew of mixed skin, hair, and uniform walking the base),
in a headless test that holds the lookup to known pixels, and in screenshots.

## Context

Read [engine.md](../../docs/explanation/engine.md) (Drawing, and its Atlases),
[client.md](../../docs/explanation/client.md#drawing) (Drawing), and
[world.md](../../docs/explanation/world.md) (What is in it), and the plan
[every-npc-has-a-name-and-a-look.md](./every-npc-has-a-name-and-a-look.md), whose milestones 1 to 4
are built.

### The idea

From the Astortion devlog "Pixel Art Animation. Reinvented" by aarthificial. **Each pixel of an
animation frame stores a coordinate, not a color**: red is U and green is V, a place in a separate
**look texture** laid out like an unwrapped character (the top, sides, and back of the head, the
face, the clothes). A shader samples the look texture at that coordinate, so changing the look
texture changes every frame of every animation, and can be done at runtime, per character. The
frames are drawn by hand over a **colored map** (the look's layout painted with a distinct color per
spot), and an importer turns the map colors into coordinate frames.

### How a scientist is drawn today

- **The frames** are `assets/source/game/scientist/{walk,run,interact,idle,death,head}/<n>.png`
  (8, 10, 3, 8, 6, and 4 frames; 64 by 64, the fall 64 by 128), pale grey and white with a dark
  outline, listed under `frames` in `assets/source/game/pack.json`. `client/sprites`
  (`sprites.go`, `Scientist`) finds them in the atlas as groups.
- **The render system** (`internal/game/client/render/scientist_render_system.go`) draws, for each
  scientist, the suit outline (`drawSuit`, two `FillRect`s, when one is worn), the body frame that
  `scientistAnimation.bodyFrame` chose (`scientist_animation.go`), and the head (`head/1.png`, the
  hair seen from above) over it; a fallen body is the fall frame and the head that goes with it
  (`fallenHeads`). Everything is tinted by the sprite's color: the body by `tintOf` (white, or orange
  for a freight handler, `roleTint`, drawn toward green when infected, `infectedOr`), and the head by
  `headTintOf` (the identity's `crew.Color` hair, drawn toward green the same way). **There is no
  skin tone**: one pale body with a role tint, a head tinted to the hair color, and a green push when
  infected. `debt.md` (Objects) carries "a role is told apart by a color tint … and has no uniform".
- **The crew** (`internal/game/world/crew/crew.go`): `Draw(seed, n)` gives each `Identity` a
  `First`, `Surname`, and `Hair` (one of eight `crew.Hair` colors), and the hair is drawn by `look`
  from a source of the identity's own index (`lookSalt`), so a field drawn after it changes no name
  and no hair. `level.PlaceOccupants` puts the identity on the body (`world.IdentityComponent`).
  The role a body is drawn as is `world.RoleKept`. There are two roles, `RoleScientist` and
  `RoleFreightHandler` (`world/badge.go`); security, medic, and engineer are not roles yet.

### The drawing code

- **The sprite batch** (`internal/engine/window/rendering/spritebatch.go`) holds 24-byte vertices
  (`attributes.go`, `batchVertex`: position, texture coordinates, a color of four bytes, and `snap`,
  a `uint32` of which GL reads only the first byte). It binds one texture, on unit 0, and flushes on
  a change of texture, shader (`SetShader`), blend, or matrix. `End` puts the default shader back.
- **Shaders** (`shader.go`, `shaders/default_{vert,frag}.glsl`): `NewSpriteShader` takes a fragment
  shader of the caller's over the default vertex shader, which passes `vTexCoord`, `vColor`, and
  `vSnap`. A second texture is bound today by the caller with `rendering.BindTexture(unit, t)` and a
  sampler pointed at that unit (`client/effects/composite.go` does units 1 and 2); the batch knows
  nothing of it.
- **Textures** (`textures.go`): every texture is loaded with `FilterNearest`; `SetWrap(WrapClamp)`
  exists. **The image of an atlas is smooth** (linear, so that text can share it) and a sprite is
  drawn as nearest by the `Snap` attribute, which the default fragment shader reads to sample at the
  middle of the texel. A shader of the caller's reads no `Snap` unless it does so itself.
- **The atlas packer** (`dev/atlaspack`: `spec.go`, `pack.go`, `manifest.go`) is a standard-library
  module run by `scripts/generate.sh`. It copies the pixels of each file exactly, keeps a margin of
  two pixels of each sprite's own edge around it, is deterministic, and is held to
  `testdata/manifest.golden.json`. It has `sprites`, `grids`, `frames`, and `reserve` (space the
  engine writes into at init, as it does the glyphs).
- **Tests that draw** use `rendering/gltest`, which makes a 64 by 64 window and skips where the
  machine has no display (CI); `glScene.pixel` reads one back.

### Words of this plan

- A **coordinate frame** is an animation frame whose pixels are coordinates: red is U and green is V,
  each a whole texel of the look (0 to 31), blue is the **shade** (255 is the look's own color, less
  darkens it, so the shading of the art survives a change of look), and alpha is 0 or 255.
- A **map frame** is what an artist draws: the same frame painted in the colors of the **map**, an
  image the size of the look in which every texel has a distinct color. The importer turns a map
  frame into a coordinate frame.
- A **look** is a 32 by 32 image laid out as below. The **look page** is the texture of every look
  the game draws, in cells of 32 by 32, and a look is drawn by its cell's **look index** (0 is none).
- An **outfit** is the clothes of a theme, an image in the look's layout that is drawn over the
  **base look** (skin, hair, outline). A **palette** is a ramp of four colors, dark to light, that
  replaces the four **key** colors of its region.
- A **build** is a set of coordinate frames for a body shape (slight, medium, broad). Every build
  indexes the same look layout, so every outfit fits every build.

### The look layout

A look is 32 by 32 texels, its regions fixed so that every frame and every outfit agree. The camera
looks down, so the head and the shoulders take the most room. Proposed (the importer, the composer,
and the tests read it from one file, `layout.json` beside the map, which `looks.Layout` loads):

| Region                          | Texels (x, y, w, h) | Filled by                                        |
| ------------------------------- | ------------------- | ------------------------------------------------ |
| Crown of the head, from above   | 0, 0, 16, 12        | hair keys (base); an outfit may paint a cap      |
| Back and sides of the head      | 16, 0, 16, 6        | hair keys (base)                                 |
| Face, ears, and neck            | 16, 6, 16, 6        | skin keys (base)                                 |
| Shoulders and upper back        | 0, 12, 16, 8        | the outfit                                       |
| Chest and front                 | 16, 12, 16, 8       | the outfit                                       |
| Sleeves, left then right        | 0, 20, 16, 4        | the outfit (skin keys for bare arms)             |
| Hands and forearms              | 16, 20, 8, 4        | skin keys (base); an outfit may paint gloves     |
| Belt, pockets, badge, insignia  | 24, 20, 8, 4        | the outfit                                       |
| Legs and boots                  | 0, 24, 16, 6        | the outfit (seen in the run and the fall)        |
| Accessory (helmet ring, pack)   | 16, 24, 16, 6       | the outfit, or transparent                       |
| Outline and shadow              | 0, 30, 32, 2        | base: the dark outline and the drop shadow       |

**Skin and hair are regions painted in key colors**, four fixed greys for hair and four for skin,
in the base look. The composer swaps each key for the step of the identity's palette, so one base
look serves every skin and hair. An outfit may use the skin keys (bare forearms of a freight handler)
and they are swapped the same way.

## Plan of work

Every milestone leaves the game drawing as it did, or better, and `./scripts/check.sh` passing. No
world package is touched but `crew`, and no fixed scenario of the simulator, mesh hash, or `-random`
run changes, since nothing the update reads is drawn.

1. **The batch learns a look.** In `internal/engine/window/rendering`: `batchVertex.snap` becomes a
   byte, a byte of padding, and `look`, a `uint16`, so the vertex stays 24 bytes; a fifth attribute,
   `Look`, reads it as an integer (`VertexAttribIPointer`), and the default vertex shader passes it
   as `flat out uint vLook`, which the default fragment shader ignores. `DrawOptions.Look` and
   `WithLook(index)` set it. `SpriteBatch.SetLookTexture(t Texture)` binds a second texture on unit 1
   when what it holds is sent (in `bind`, with the program), flushes when it changes, and is put back
   by `End` as the shader is. `NewLookShader()` is a fragment shader (`shaders/look_frag.glsl`) that,
   for a vertex of look 0, draws as the default shader does, snap and all, so a `FillRect` (the suit)
   in the same pass is unchanged; and for any other look samples the coordinate frame **at the middle
   of its texel** (the snap, always, since the atlas is smooth and a blend of two coordinates is a
   coordinate of nothing), discards where alpha is under a half, and reads the look with
   **`texelFetch` at the look's cell plus `round(rg × 255)`**: an exact texel, with no filter and no
   reach past the cell, however the sprite is turned or scaled. The color is `vColor × (look.rgb ×
   shade, look.a)`, so a tint is applied after the lookup. The look page is made with `FilterNearest`
   and `WrapClamp` as well, for anything else that reads it. **The CPU reference**, `ApplyLook(frame,
   page *image.RGBA, look uint16) *image.RGBA`, does the same in Go, and is what the tests and the
   importer's checks compare against. Tests: the packing of `look` in a vertex (`spritebatch_test.go`);
   `ApplyLook` on a 4 by 4 frame against known pixels, with no window; and, where there is a display,
   a coordinate frame drawn through the shader matches `ApplyLook` pixel for pixel, look 0 matches the
   default shader, and a frame drawn turned by 0.3 and at half a pixel off has no pixel whose color is
   not a look color times a shade (or transparent), which is "no filtering at the edges". Nothing of
   the game uses it yet.
2. **The importer.** In `dev/atlaspack`: a `FrameSpec` gains `map` (the map image) and an optional
   `shade` (a pattern of grey frames beside the map frames, as `file` is); a group with a map is read
   as map frames and written to the atlas as coordinate frames: each opaque pixel's color is found in
   the map, which gives U and V, and blue is the shade frame's grey, or 255 where there is none. A
   color that is not in the map, a map that repeats a color, or an alpha other than 0 or 255 fails
   the pack with the file and the pixel, so a slip of the brush is caught by `generate.sh` and not
   seen in the game. The map itself is made by a command (`dev/atlaspack -map 32 out.png`, or a
   command of its own under `dev`), a hue for each region of the layout and a gradient inside it so that
   neighbors are told apart by eye, and is committed as source art with a guide image that labels the
   regions. The layout is a file, `layout.json` beside the map, which the importer and the game
   both read, so that the module, which imports nothing of the game, and the game have one table. Tests: a 4 by 4 map and a
   3 by 3 frame in `testdata` give known coordinates; each error above; the golden manifest is written
   again with a coordinate group in it; the same files give the same bytes. The game's art is
   unchanged.
3. **Looks are composed.** A new package, `looks` under `internal/game/client` (a row in
   [layering.md](../../docs/reference/layering.md) beside `client/sprites`), that imports neither GL
   nor the world: `Layout`, the regions; the key colors; `Look{Outfit, Skin, Hair}`; and `Compose(base,
   outfit, skin, hair Palette) *image.RGBA`, which draws the outfit over the base where the outfit is
   opaque and then swaps every key for its palette's step. `Page` lays out every combination the game
   can draw (outfits × skin palettes × hair colors: 5 × 8 × 8 = 320 cells, a 1024 by 320
   image) in a fixed order, so a look's index is a function of the look alone, and the page is
   made once at init and uploaded (`GameContext.Looks`, nil where there is no window, as `Sprites`
   is). The source art is a pack of its own that the game reads as images and not from the atlas
   (a directory `looks` under `assets/source`: `base.png`, `outfit/<name>.png`, `skin.png`, a ramp of four on each row);
   the hair palette is drawn from the identity's `crew.Color`, the base color as the third step and the
   others darkened and lightened by fixed amounts. This milestone ships **placeholder art made from
   today's colors**: a base whose skin keys are today's pale body and whose outline is today's, and a
   lab coat of today's white. Tests: a key swapped for each step; an outfit's transparent texel keeps
   the base; the page is the same bytes on every run (a hash held by the test); the index of a look is
   stable when an outfit is added at the end. Nothing is drawn with it yet.
4. **Scientists are drawn through the lookup, as they look today.** The current frames are turned
   into map frames once, by a converter in `dev/` that is run and deleted in the same commit: every
   body pixel goes to a texel of the lab coat's regions by a mask drawn by hand for each pose
   (shoulders, sleeves, hands), the head frames to the crown and the back of the head, and the outline
   to the outline, and each pixel's grey becomes its shade frame. The map frames and shade frames are
   committed in place of the old frames (git keeps them for the fallback), and `pack.json` names the
   map. `scientistRenderSystem` sets the look shader and the look page for its pass, and draws the
   body and the head with `WithLook(lookOf(…))`; the suit rectangles go on with look 0. Every role
   wears the lab coat for now, and the freight handler keeps its orange tint until milestone 6.
   `headTintOf` goes, the hair coming from the palette. **The screenshot of the default level (the
   `screenshot` skill) is compared with one taken before**: the same bodies, outline, shading, and
   hair colors, to the eye. The draws of a frame grow by the flush of the shader change at each end of
   the pass (3 to 5 on the default map), and no more with a crowd, which `engine-scale` shows; the
   page in [client.md](../../docs/explanation/client.md#drawing) that counts them says so. **This is
   the point at which the fallback is decided** (below).
5. **Skin tone and hair.** `crew.Identity` gains `Skin`, an index into the skin palettes, drawn from
   the identity's own source after `Hair`, so that every name and hair of the golden list of
   [every-npc-has-a-name-and-a-look.md](./every-npc-has-a-name-and-a-look.md) stays as it is (its
   test holds them, and a new golden list holds the skins). The skin palettes are eight, from deep to
   light, made with the owner (an open question). `npc.Spawn`'s `Identity` carries a skin as it carries
   hair. `lookOf` gives the identity's skin and hair, and a scientist with no identity draws in the
   first palette and today's pale hair. Tests: the golden lists; `lookOf` pure. A screenshot of the
   default level shows several skin tones and hair colors.
6. **Outfits per theme.** The five outfits: lab coat, freight handler, security guard, medic, and
   engineer, each an image in the layout (placeholder flat colors with a stripe or a mark until the
   artist's arrive). `outfitOf(role)` gives the lab coat to `RoleScientist` and the freight handler's to
   `RoleFreightHandler`; the other three are in the page and are given to a role when the role lands
   (security is wanted, `goals.md`, *How it is won and lost* and *Roles*). `roleTint` goes: the
   clothes tell the role, so the vertex color is white or the infection's green (`infectedOr`). A
   console command, `outfit <name>`, dresses the scientist at the mouse until the level is left, so the
   three outfits without a role are seen and screenshotted (an entry of `commandTable`,
   [client.md](../../docs/explanation/client.md#the-debug-overlay)). The line of `debt.md` on the role told by
   a tint is struck. Tests: `outfitOf` for each role; the console command; screenshots of each outfit
   on a walking scientist, infected and not.
7. **Body builds.** Waits on the artist's frames for a second build. `client/sprites` finds the
   frames of each build (`scientist/<build>/walk`, …), `crew.Identity` gains `Build`, drawn after
   `Skin` from the same source, and `lookOf` picks the frames. A build is the picture alone: the
   collider, the speed, and the reach are the same for every build, so nothing the world reads
   changes. The fallen heads' offsets (`fallenHeads`) become per build. Tests: the golden list of
   builds; every build has every pose with the same counts (`sprites_test.go`); a screenshot of three
   builds in one outfit.
8. **Bring the documentation up to date.** Read every page named under *Where it went in docs*, and
   search `docs`, the skills (`screenshot`, `add-a-system`), `AGENTS.md`, and the comments of the
   code for what this work touched (`roleTint`, `headTintOf`, the scientist frames, `Snap`, the
   vertex, the draws of a frame, `pack.json`), and make each say what is now true and nothing of what
   was or will be. The summary at the top of `goals.md` says the crew are drawn in uniforms and looks
   of their own.

### How the crew draw picks a look

`lookOf(identity *crew.Identity, role world.Role) looks.Look` in `client/render`, pure, beside
`tintOf`: the outfit is the role's (`outfitOf(world.RoleKept(…))`, so a body is dressed as the role it
keeps, the same rule the tint follows today), and the skin, the hair, and the build are the identity's.
The crew draw of the names plan is not changed in what it draws already: `Skin` and `Build` are new
fields drawn after `Hair` from the per-index source it was made for, so a seed gives the same names and
hair it gave before, and a scene that names a person with `Spawn.Identity` gives the whole look. Nothing
of the look is drawn from the world's random source, and the world never reads it.

### The infected tint and the role tint

Both are the sprite's color, multiplied after the lookup, as they are multiplied over the frame today.
The infection's green stays `infectedOr` of white (milestone 6 drops the role's color from it, since the
outfit shows the role through the green). Whether green should be a multiply, which darkens a dark
uniform toward black, or a mix toward green that a shader does, is an open question; the mix needs one
more value in the vertex (the color's alpha is free on a sprite that is opaque) and is a small change to
`look_frag.glsl` if the owner wants it.

### The fallback: layered sprites

If the lookup fails (the artist cannot draw the frames in map colors at a cost they accept, a machine
draws it wrong, or the look cannot hold what an outfit needs), the looks are drawn as **layers**: for
each build, a body layer (the skin, in grey, tinted by a step of the skin palette), an outfit layer of
every frame for each outfit (in its own colors), and the head layer (in grey, tinted by the hair), drawn
in that order with the default shader. What is kept: `crew`'s `Skin` and `Build`, `looks.Look`,
`lookOf`, `outfitOf`, the console command, the tests of them, and the batch's second texture (unused);
what is replaced: the importer's use (a group without a map packs as it does), the look page, and
milestone 4's frames. Its cost is the art (each of the 39 frames once for the body and once for each
outfit: 234 frames for five outfits and one build, against 39 map frames and five 32 by 32 outfits) and
three draws a scientist in place of two, in one flush still, since every layer is in the atlas. A skin
or hair is a tint of one grey, and loses the ramp a palette gives. **The decision is made at the end of
milestone 4**, or sooner if the artist's first walk cycle in map colors shows the method will not work
for them, and is written under Decisions with what showed it.

## Validation

- `./scripts/go.sh test ./internal/engine/window/rendering/ ./internal/game/client/... ./internal/game/world/crew/`
  holds the tests above: `ApplyLook` against known pixels with no window, which is the headless check
  of the lookup; the shader against `ApplyLook` and the edge check where there is a display; the
  composer and the page hash; `lookOf` and `outfitOf`; the golden crew lists, with every name and hair
  of today's unchanged.
- `./scripts/go.sh -C dev/atlaspack test .` holds the importer and its errors, and the golden manifest.
- `./scripts/check.sh` passes with **no change** to any fixed scenario of the simulator, to the mesh
  hashes, or to the `-random` runs.
- In the game: after milestone 4 the default level looks as it did (screenshots before and after); after
  milestone 6 the crew wear the lab coat and the freight handler's coveralls, skins and hair differ, an
  infected scientist is green over its clothes, and `outfit security_guard` dresses one in the guard's
  uniform. The frame time of the default level and of `engine-scale`'s largest crowd does not grow by
  more than the noise (the `profile-game` skill), and the draws of a frame grow by two and not with the
  crowd.

## Progress

- [ ] The batch learns a look.
- [ ] The importer.
- [ ] Looks are composed.
- [ ] Scientists are drawn through the lookup, as they look today.
- [ ] Skin tone and hair.
- [ ] Outfits per theme.
- [ ] Body builds.
- [ ] Documentation: every page of docs that the work touches says what is now true.

## Decisions

- 2026-12-22: **Decided by the owner**: a UV lookup, after the Astortion devlog, with layered sprites as
  the fallback. One set of frames serves every outfit and skin, and a look changes at runtime.
- 2026-12-22: Looks are composed on the CPU into one page at init, and the shader only looks up. A
  palette swap in the shader would need the skin and hair in every vertex and more branches for every
  pixel; the combinations are a few hundred cells of 32 by 32, made once, and the composing is pure Go
  that a test holds without a window.
- 2026-12-22: The look index goes in the spare bytes of the vertex, not in a uniform. A uniform is one
  look per flush, which is a draw per scientist and hundreds with a crowd; the vertex keeps the whole
  pass one flush. The vertex stays 24 bytes.
- 2026-12-22: The look page is a texture of its own on unit 1, as the brief asks, and not a `reserve`
  in the atlas. It keeps the look page's size and filter apart from the atlas's 2048 and its linear
  filter for text; a reserve would save the bind of unit 1 once a frame, which is nothing.
- 2026-12-22: Blue is the shade. Without it a change of look would lose the shading of the art, and
  milestone 4 could not look as today does.
- 2026-12-22: The importer is part of `dev/atlaspack`, run by `generate.sh`, so the coordinate frames
  are generated and not committed, and a bad map frame fails the generate step with its pixel.
- 2026-12-22: Milestone 4 converts today's art and draws it the same, before any new look, so the
  pipeline is proven in the game at no change to what the player sees, and the fallback is weighed on
  the real frames.

## Discoveries

- 2026-12-22: The vertex already has three unused bytes: `snap` is a `uint32` of which GL reads only
  the first (`rendering/attributes.go`).
- 2026-12-22: Only two roles exist (`world/badge.go`), so three of the five outfits have no one to wear
  them until roles are added; the console command shows them.

## Where it went in docs

- [ ] `docs/explanation/engine.md`: the look attribute of the vertex, `SetLookTexture`, the look
  shader, its exact fetch and snap, and `ApplyLook`; the importer under Atlases (`map`, `shade`, and
  its errors); in Decisions, why a lookup, why a vertex index, and why the shader only looks up.
- [ ] `docs/explanation/client.md`: how a scientist is drawn (the look, `lookOf`, `outfitOf`, the tints
  after the lookup, builds), the look page in `GameContext`, the draws of a frame, and the `outfit`
  command; in Decisions, the fallback that was not taken and why.
- [ ] `docs/explanation/world.md`: the identity's `Skin` and `Build`, and that the world reads neither.
- [ ] `docs/reference/layering.md`: `client/looks` and what it may import.
- [ ] `docs/reference/conventions.md` or a new how-to (`draw-a-look.md` under `docs/how-to`, with its row in
  `docs/README.md`): how an artist draws a map frame and an outfit, and what the importer checks.

## Open questions for the owner

- Who draws the art: you, an artist you hire, or placeholders until later, and by when is the first walk cycle in map colors wanted?
- Is a 32 by 32 look enough detail for a 64-pixel body, or should it be 64 by 64 (four times the outfit art, no other cost)?
- Do the regions of the look layout suit what you want shown from above, or is a region missing (a back pack, a name tag, a visor)?
- Which skin tones, and how many (eight is proposed), and should they be drawn with you or an artist?
- Should hair stay the eight colors of `crew.Hair` with a ramp made from each, or become hand-made palettes, and should hair styles (not only colors) vary?
- Are the five outfits the right ones, and should security, medic, and engineer become roles now, or wait for the plans that need them?
- How many builds (three is proposed), and should a build be drawn at random or follow the role?
- Should the infection stay a multiply of green over the look, or become a mix toward green that keeps a dark uniform readable?
- Should a body carrying another role's badge keep its own clothes (as proposed: the role it keeps), or could a player change clothes as a disguise?
- What should make us give up the lookup for layered sprites, beyond the artist's word after the first walk cycle?
