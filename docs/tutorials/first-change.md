# Your first change

**Kind:** tutorial

In this tutorial you will run the game's tools, make one small change to the game, watch a
test catch it, and see the result in a picture of the real game. It takes about twenty
minutes. You need a checkout of the repository, Go (the version in `go.mod`), and a shell
at its root. You do not need to know how the game is built: every step says what to type and
what you should see.

The change is small on purpose. The `b` key takes health from the player while the `cheats`
display of the debug overlay is up, so that a wound can be tried without finding a hazard. You will make it hurt more.

## 1. Make the files that are not committed

The game's sounds and texture atlases are made by programs and are not in git. Make them:

```
./scripts/generate.sh
```

It prints nothing and exits 0. `assets/sounds` now holds a few `.wav` files.

## 2. Run the simulator

The world runs without a window, and a program plays scripted scenarios of npcs walking
through it. Run one:

```
./scripts/go.sh run ./cmd/simulate -scenario corridor
```

You should see one line that begins `corridor  npc  arrived`, followed by how long the walk
took in milliseconds, then a summary, and last the directory that the PNG of the run was
written to. The same command prints the same text every time, because the world is
deterministic.

(`./scripts/go.sh` is the `go` command with a cache that can be written to in the Claude
sandbox and with external linking.)

## 3. Run a test

Test the part of the game that reads keys and turns them into calls on the world:

```
./scripts/go.sh test ./internal/game/client/controls
```

You should see `ok` and the package name. `go.sh` adds the flag that external linking needs, because this package links the
window library; the [reference](../reference/scripts-and-commands.md) says more.

## 4. Look at the game

Play the game by script and save what it draws. Put up the `cheats` display at 100
milliseconds, press `b` at 300, and take a picture at 700:

```
./scripts/screenshot.sh -do '100 debug cheats' -do '300 key b' -do '700 shot /tmp/before.png'
```

It prints `/tmp/before.png` and exits 0. Open the picture. The game is in the base, the
player is in the room, and at the bottom left a green bar reads **85**: `b` took 15 of the
player's 100.

## 5. Make the change

Open `internal/game/client/controls/damage_key_system.go`. In `Process`, change

```go
world.Damage(s.World, entity, 15)
```

to

```go
world.Damage(s.World, entity, 25)
```

## 6. See the test fail

Run the test of step 3 again. This time it fails, and says why:

```
--- FAIL: TestDamageKeySystem
    ...
        expected: 85
        actual  : 75
```

That is the test doing its work: it says a press leaves the player at 85, and you have made
it 75. Open `internal/game/client/controls/systems_test.go` and change the three numbers it
expects after a press to what they now are: `85` becomes `75` (twice), and `70` becomes `50`.
Run the test once more. It prints `ok`.

## 7. See the change

Take the picture again, to a new file:

```
./scripts/screenshot.sh -do '100 debug cheats' -do '300 key b' -do '700 shot /tmp/after.png'
```

The bar now reads **75** and is shorter than in `/tmp/before.png`.

## 8. Check it as the project does

Everything a change has to pass is one command. The `--short` flag skips the scenarios that
simulate several minutes. It takes about half a minute once Go has built the packages, and longer the first time:

```
./scripts/check.sh --short
```

It prints a line for each step with the seconds it took, and ends with a line that says the
exit code. Exit 0 is the only pass. (If a step cannot run at all, the exit code is 2, and
that says nothing about your change: it is not a pass.)

## 9. Put it back

You have made the game's tools do what you asked, and seen it in a picture. This was only a
change to learn with, so restore the two files:

```
git checkout -- internal/game/client/controls
```

Had it been a real change, the next step would be a commit: one terse sentence in the
imperative that ends with a period, such as `Take 25 health with the damage key.`

## Where to go next

- To add something that runs every update, follow
  [how to add a system or a component](../how-to/add-a-system-or-component.md).
- To see how the pieces fit before you change more, read [the world](../explanation/world.md)
  and [the engine](../explanation/engine.md).
- To know what a command accepts, look it up in
  [scripts and commands](../reference/scripts-and-commands.md).
