package systems_test

import (
	stdmath "math"
	"slices"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/level"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// garageDriver drives a rover of the default level from the seat, by what a player does: it
// works the switches from the radial menu of the rover, and steers and throttles.
type garageDriver struct {
	t       *testing.T
	ctx     *world.World
	manager *system.Manager
	player  entity.Entity
	rover   entity.Entity
	state   *world.RoverComponent
	body    *physics.Body

	// southmost is the furthest south the tail of the rover has been, in the drives so far.
	southmost float32
}

func (d *garageDriver) run(ms int64) {
	for elapsed := int64(0); elapsed < ms; elapsed += constants.StepMs {
		d.manager.Process(constants.StepMs)
	}
}

// operate asks of the rover from its seat, as the radial menu does.
func (d *garageDriver) operate(action world.Action) {
	d.t.Helper()

	target, ok := world.InteractableInReachOf(d.ctx, d.player)
	require.True(d.t, ok, "something is in reach of the driver")
	require.Equal(d.t, world.InteractableRover, target.Kind)

	if interaction, ok := d.ctx.InteractionComponentManager.GetComponent(d.player); ok {
		interaction.CooldownTimer = 0
	}

	require.True(d.t, world.Interact(d.ctx, d.player, target, action), "the rover offers %v here, from a switch in reach", action)
}

// heading is where the nose points, as an angle that grows clockwise on the screen.
func (d *garageDriver) heading() float64 {
	return float64(d.body.Orient)
}

// drive runs with a throttle and a steering chosen by a function of the rover until a condition
// holds, and fails the test if it takes longer than a minute.
func (d *garageDriver) drive(throttle float32, steer func() float32, done func() bool) {
	d.t.Helper()

	for elapsed := int64(0); elapsed < 60000; elapsed += constants.StepMs {
		if done() {
			d.state.Throttle, d.state.Steer = 0, 0
			return
		}

		d.state.Throttle, d.state.Steer = throttle, steer()
		d.manager.Process(constants.StepMs)
		d.southmost = max(d.southmost, d.body.Position.Y+constants.RoverHalfLength)
	}

	require.Fail(d.t, "the rover did not get there", "at %v facing %.2f", d.body.Position, d.heading())
}

func (d *garageDriver) fixed(steer float32) func() float32 {
	return func() float32 { return steer }
}

// stop brakes the rover and lets it come to rest.
func (d *garageDriver) stop() {
	d.state.Throttle, d.state.Steer, d.state.Brake = 0, 0, true
	d.run(800)
	d.state.Brake = false
}

// toward returns the steering that points the rover at a point, ahead of it or, in reverse,
// with its tail.
func (d *garageDriver) toward(point math.Vector, reverse bool) func() float32 {
	return func() float32 {
		nose := float64(d.body.Orient)
		facing := stdmath.Atan2(float64(-stdmath.Cos(nose)), float64(stdmath.Sin(nose)))
		if reverse {
			facing += stdmath.Pi
		}

		delta := point.Sub(d.body.Position)
		error := stdmath.Atan2(float64(delta.Y), float64(delta.X)) - facing
		for error > stdmath.Pi {
			error -= 2 * stdmath.Pi
		}
		for error < -stdmath.Pi {
			error += 2 * stdmath.Pi
		}

		steer := float32(2 * error)
		if reverse {
			steer = -steer
		}

		return max(-1, min(1, steer))
	}
}

// bay of the rovers, by the column of the middle of its doors, and the line its doors are on.
func bayDoorLine() float32 { return float32((defaultBayDoorRowForTest + 1) * constants.TileSize) }

const defaultBayDoorRowForTest = 44

func newGarageDriver(t *testing.T) (*garageDriver, level.Level) {
	t.Helper()

	ctx, manager, defaultLevel := populatedDefaultLevel(t)
	players := ctx.PlayerCollection.Entities()
	require.Len(t, players, 1)

	return &garageDriver{t: t, ctx: ctx, manager: manager, player: players[0]}, defaultLevel
}

// sit puts the player at the wheel of a rover.
func (d *garageDriver) sit(rover entity.Entity) {
	d.t.Helper()

	require.True(d.t, world.EnterRover(d.ctx, d.player, rover))
	d.rover = rover
	d.state, _ = d.ctx.RoverComponentManager.GetComponent(rover)
	d.state.Brake = false
	physicsComponent, _ := d.ctx.PhysicsComponentManager.GetComponent(rover)
	d.body = physicsComponent.Body
}

func (d *garageDriver) bodyOf(rover entity.Entity) *physics.Body {
	component, ok := d.ctx.PhysicsComponentManager.GetComponent(rover)
	require.True(d.t, ok)

	return component.Body
}

// Each rover of the default map is driven out of its bay and parked in it again, with the other
// three where they were: the driver opens the doors from the seat, backs out without touching a
// jamb, shuts them from the switch outside, turns round on the apron, opens them again, backs
// in, and shuts them from the switch inside. The switch worked is the one of the bay, and no
// other bay's doors move.
func TestEachRoverDrivesOutOfItsBayAndParksAgain(t *testing.T) {
	d, defaultLevel := newGarageDriver(t)
	rovers := d.ctx.RoverCollection.Entities()
	require.Len(t, rovers, len(defaultLevel.Rovers))
	require.Len(t, d.ctx.RoverDoors(), len(rovers), "a rover door for every bay")

	garage := d.ctx.Rooms.AtPoint(defaultLevel.Rovers[0])
	parked := slices.Clone(defaultLevel.Rovers)

	for i, rover := range rovers {
		d.sit(rover)

		spawn := defaultLevel.Rovers[i]
		doorX := spawn.X
		line := bayDoorLine()

		shut := func(state world.RoverDoorState) {
			for j, door := range d.ctx.RoverDoors() {
				want := world.RoverDoorShut
				if j == i {
					want = state
				}
				require.Equal(t, want, door.State, "rover %d: the doors of bay %d", i, j)
			}
		}
		shut(world.RoverDoorShut)

		// Out: open from the switch inside, back out until the nose is past the doors
		d.operate(world.ActionOpenDoor)
		d.run(d.ctx.Tuning.RoverDoor.OpeningMs + 100)
		shut(world.RoverDoorOpen)

		d.drive(-1, d.fixed(0), func() bool { return d.body.Position.Y > line+constants.RoverHalfLength+4 })
		d.stop()
		assert.InDelta(t, doorX, d.body.Position.X, 12, "rover %d backed out straight", i)

		// Shut from the switch outside, reached from where it stopped
		d.operate(world.ActionCloseDoor)
		d.run(d.ctx.Tuning.RoverDoor.ClosingMs + 100)
		shut(world.RoverDoorShut)

		// Turn round on the apron: back to the left until it is across the way, then forward to the right
		d.drive(-1, d.fixed(-1), func() bool { return d.heading() > stdmath.Pi/2 })
		d.drive(1, d.fixed(1), func() bool { return d.heading() > stdmath.Pi-0.05 })
		d.stop()
		mapEdge := float32(d.ctx.TileMap.Height() * constants.TileSize)
		assert.Less(t, d.southmost, mapEdge-constants.TileSize/2, "rover %d turned without reaching the edge of the map", i)

		// Back in: to a point three tiles from the doors, square to them, where the switch
		// outside is in reach, and open them from there
		front := math.Vector{X: doorX, Y: line + 3*constants.TileSize}
		d.drive(-1, d.toward(front, true), func() bool { return d.body.Position.Y < front.Y })
		d.stop()
		d.operate(world.ActionOpenDoor)
		d.run(d.ctx.Tuning.RoverDoor.OpeningMs + 100)
		shut(world.RoverDoorOpen)

		d.drive(-1, d.toward(spawn, true), func() bool { return d.body.Position.Y < spawn.Y })
		d.stop()

		d.operate(world.ActionCloseDoor)
		d.run(d.ctx.Tuning.RoverDoor.ClosingMs + 100)
		shut(world.RoverDoorShut)

		// It is in the bay, to its corners, and the others never moved
		bounds := d.body.CoverBound()
		assert.Equal(t, garage, d.ctx.Rooms.AtPoint(bounds.Min), "rover %d is in the garage", i)
		assert.Equal(t, garage, d.ctx.Rooms.AtPoint(bounds.Max), "rover %d is in the garage", i)
		for j, other := range rovers {
			if j != i {
				assert.Less(t, parked[j].Sub(d.bodyOf(other).Position).Len(), float32(0.5), "rover %d was left where it was parked by the drive of rover %d", j, i)
			}
		}

		parked[i] = d.body.Position
		require.True(t, world.ExitRover(d.ctx, rover), "the driver gets out beside the parked rover %d", i)
	}
}
