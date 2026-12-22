// Package playstats counts what a game is like, as play stats: a sample of the world's state at a
// moment of its clock, with the counts of what happened since the sample before. It reads the world
// and changes nothing of it, so the simulator and the game take the same samples of the same play.
// It holds counts only: no position, no entity, and no name.
package playstats

import "github.com/efritz/lunar-fever/internal/game/world"

// Sample is what the game is like at one moment of the world's clock. The fields up to
// AlarmsRaisedNow are the state at the moment; the rest are counts of what happened since the
// sample before it. Its JSON names are what the release server is sent and keeps.
type Sample struct {
	// ClockMs is the world's clock at the sample (World.Clock).
	ClockMs int64 `json:"clock_ms"`

	// Outcome is "playing", "won", or "lost" (World.Outcome).
	Outcome string `json:"outcome"`

	// Infected, Uninfected, and Dead are the objective's progress, as the player is shown it
	// (World.Hosts).
	Infected   int `json:"infected"`
	Uninfected int `json:"uninfected"`
	Dead       int `json:"dead"`

	// Npcs is how many npcs keep suspicion, Wary how many of them are wary, and Watching how
	// many watch the body the player controls.
	Npcs     int `json:"npcs"`
	Wary     int `json:"wary"`
	Watching int `json:"watching"`

	// SuspicionMax and SuspicionMean are the highest and the mean suspicion of those npcs, in
	// whole points as world.Suspicion gives them. The mean is rounded down, and zero with no npc.
	SuspicionMax  int64 `json:"suspicion_max"`
	SuspicionMean int64 `json:"suspicion_mean"`

	// AlarmsRaisedNow is how many alarms are ringing at the sample.
	AlarmsRaisedNow int `json:"alarms_raised_now"`

	// AlarmsRaised is how many alarms were raised, AlarmsAnswered how many answers ended, and
	// AlarmsCleared how many of those answers called the alarm off.
	AlarmsRaised   int `json:"alarms_raised"`
	AlarmsAnswered int `json:"alarms_answered"`
	AlarmsCleared  int `json:"alarms_cleared"`

	// NpcsWary is how many times an npc became wary, and NpcsAlerted how many times one began to
	// watch the player's body.
	NpcsWary    int `json:"npcs_wary"`
	NpcsAlerted int `json:"npcs_alerted"`

	// InfectionsStarted and InfectionsCompleted count the infections the player began and
	// finished, Switches the times the player moved to another body, Deaths the entities that ran
	// out of health, and Breaches the walls and doors that went.
	InfectionsStarted   int `json:"infections_started"`
	InfectionsCompleted int `json:"infections_completed"`
	Switches            int `json:"switches"`
	Deaths              int `json:"deaths"`
	Breaches            int `json:"breaches"`
}

// outcomeName is how an outcome is written in a sample.
func outcomeName(outcome world.Outcome) string {
	switch outcome {
	case world.Won:
		return "won"
	case world.Lost:
		return "lost"
	default:
		return "playing"
	}
}
