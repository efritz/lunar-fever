# Layering (fixture)

The simulation_determinism linter finds the nearest `docs/reference/layering.md` above the package it
analyzes, so the fixtures under this directory read this one and not the game's.

## Layers

### The world

**Packages:** `internal/game/world`.
**Rule:** none
**Deterministic:** yes

### The client

**Packages:** `internal/game/client/editor`.
**Rule:** none
