package world

import (
	"github.com/efritz/lunar-fever/internal/game/world/air"
	"github.com/efritz/lunar-fever/internal/game/world/motes"
	"github.com/efritz/lunar-fever/internal/game/world/tuning"
)

// Tuning is the numbers that tune the game, in groups. It is handed to the world when it is
// made (WithTuning), so two worlds made with the same one, the same seed, and the same updates
// are the same. What changes one while the world runs is the windowed game's, which is not run
// twice: a file it reloads and the debug console. The paths of the numbers, which those and
// the simulator's -tuning name them by, are those of package tuning over this struct.
//
// A number that tunes the world is a field of a group of this struct, and a feature that adds
// one adds it here. The groups so far are the motes, which are the package motes' own, the
// body's, the rover's (RoverTuning, in rover.go), the air's, which is the package air's own,
// the fixtures' (FixtureTuning, in locker.go), and those of how an npc moves (npc_tuning.go), the rover door's (RoverDoorTuning). The rest of the world's numbers are constants
// that are moved here in turn.
type Tuning struct {
	Motes motes.Tuning
	Body  BodyTuning
	Rover RoverTuning
	Air   air.Tuning

	// Fixtures is the numbers of the fixtures that are worked at (locker.go).
	Fixtures FixtureTuning

	// Charge is the blast of a charge that goes off (charge.go).
	Charge ChargeTuning

	// The numbers of how an npc moves (npc_tuning.go), which package npc reads.
	Steering     SteeringTuning
	Avoidance    AvoidanceTuning
	Patience     PatienceTuning
	Lanes        LanesTuning
	StepAside    StepAsideTuning
	Destinations DestinationsTuning

	// RoverDoor is how long a rover door takes from one state to the next (rover_door.go).
	RoverDoor RoverDoorTuning

	// Suit is the air in a space suit (suit.go).
	Suit SuitTuning

	// Suspicion is what makes an npc suspect a body, and watch it (suspicion.go).
	Suspicion SuspicionTuning

	// Strangeness is how a host that the player has left grows strange (strange.go).
	Strangeness StrangenessTuning

	// Routines is how an npc keeps its routine (routine.go).
	Routines RoutineTuning

	// Robot is what a robot vacuum does (robot.go).
	Robot RobotTuning

	// Answer is how an npc answers a raised alarm (answer.go).
	Answer AnswerTuning
}

// BodyTuning is the numbers of what a body does with the world and with another body: how far
// it reaches, how long it takes to infect, and how much it carries. They are read through the
// world's Tuning, so a change is seen in the next update. How long a scientist waits between one
// thing it works at and the next is a number of the same kind.
type BodyTuning struct {
	// InteractionReach is how far a scientist can be from something and still work at it, in
	// units.
	InteractionReach float32

	// InfectionMs is how long the controlled body has to be within reach of the same
	// scientist, with nothing between them, to infect them, in milliseconds.
	InfectionMs int64

	// InventoryCapacity is how many objects a scientist can carry at once.
	InventoryCapacity int

	// InteractionCooldownMs is how long a scientist has to wait after working at something
	// before it can work at the next, in milliseconds.
	InteractionCooldownMs int64
}

// DefaultBodyTuning returns the numbers of a body that the game was tuned to by hand.
func DefaultBodyTuning() BodyTuning {
	return BodyTuning{
		InteractionReach:  72,
		InfectionMs:       3000,
		InventoryCapacity: 4,

		InteractionCooldownMs: 500,
	}
}

// DefaultTuning returns the numbers the game was tuned to by hand, and so what a world has
// unless it is given others.
func DefaultTuning() Tuning {
	return Tuning{
		Motes: motes.DefaultTuning(), Body: DefaultBodyTuning(), Rover: DefaultRoverTuning(), Air: air.DefaultTuning(), Fixtures: DefaultFixtureTuning(),
		Charge:   DefaultChargeTuning(),
		Steering: DefaultSteeringTuning(), Avoidance: DefaultAvoidanceTuning(), Patience: DefaultPatienceTuning(),
		Lanes: DefaultLanesTuning(), StepAside: DefaultStepAsideTuning(), Destinations: DefaultDestinationsTuning(),
		RoverDoor: DefaultRoverDoorTuning(), Suit: DefaultSuitTuning(), Suspicion: DefaultSuspicionTuning(), Strangeness: DefaultStrangenessTuning(), Routines: DefaultRoutineTuning(),
		Robot: DefaultRobotTuning(), Answer: DefaultAnswerTuning(),
	}
}

// ParseTuning returns the default tuning with the numbers that a JSON object names laid over
// it, by their paths: {"motes": {"dust_density": 3}}. A number it leaves out is the default,
// so what is left out of a file that was changed is put back. It is an error for a name that is
// no number or a value that is not one the number can have, and then no tuning is returned
// (package tuning says what is refused).
func ParseTuning(data []byte) (Tuning, error) {
	result := DefaultTuning()
	if err := tuning.Overlay(&result, data); err != nil {
		return Tuning{}, err
	}

	return result, nil
}
