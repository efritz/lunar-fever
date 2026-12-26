package debug

import (
	"strings"
	"testing"

	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTuningCommandsReadAndChangeTheNumbers(t *testing.T) {
	numbers := world.DefaultTuning()

	reply, ok := tuningCommand(&numbers, "get motes.dust_density")
	require.True(t, ok)
	assert.Equal(t, "motes.dust_density = 0", reply)

	reply, ok = tuningCommand(&numbers, "set motes.wind_speed 260")
	require.True(t, ok)
	assert.Equal(t, "motes.wind_speed = 260", reply)
	assert.Equal(t, float32(260), numbers.Motes.WindSpeed, "the number the world runs on is the one changed")

	reply, _ = tuningCommand(&numbers, "get motes.wind_speed motes.dust_cap")
	assert.Equal(t, "motes.wind_speed = 260\nmotes.dust_cap = 8192", reply)

	reply, _ = tuningCommand(&numbers, "  SET   Motes.Dust_Cap   100 ")
	assert.Equal(t, "motes.dust_cap = 100", reply, "case and space do not matter")
	assert.Equal(t, 100, numbers.Motes.DustCap)
}

func TestTuningGetListsEveryNumberInOrder(t *testing.T) {
	numbers := world.DefaultTuning()

	reply, ok := tuningCommand(&numbers, "get")
	require.True(t, ok)

	lines := strings.Split(reply, "\n")
	assert.Len(t, lines, 157, "every number of the motes, of the body, of the rover, of the air, of the fixtures, of the blast of a charge, of how an npc moves, of the rover door, of the suit, of suspicion, of strangeness, of routines, of the robots, and of the answer to an alarm")

	// The numbers from the end of those of how an npc moves are counted back from the end of the robots'
	end := len(lines) - 5
	assert.Equal(t, "motes.dust_density = 0", lines[0])
	assert.Equal(t, "motes.max_step_sec = 0.05", lines[20])
	assert.Equal(t, "motes.vent_exit_speed = 50", lines[24])
	assert.Equal(t, "rover.straighten_rate = 3", lines[36])
	assert.Equal(t, "rover.load_reach = 40", lines[38])
	assert.Equal(t, "air.refill_per_second = 0.05", lines[39])
	assert.Equal(t, "air.min_burst_strength = 0.02", lines[47])
	assert.Equal(t, "air.cycle_ms = 4000", lines[50])
	assert.Equal(t, "fixtures.locker_capacity = 8", lines[51])
	assert.Equal(t, "fixtures.rack_capacity = 4", lines[52])
	assert.Equal(t, "charge.blast_radius = 160", lines[53])
	assert.Equal(t, "charge.chain_fuse_ms = 150", lines[57])
	assert.Equal(t, "steering.desired_speed = 0.15", lines[58])
	assert.Equal(t, "destinations.walk_cost = 0.2", lines[end-45])
	assert.Equal(t, "rover_door.closing_ms = 1000", lines[end-43])
	assert.Equal(t, "suit.oxygen_ms = 120000", lines[end-42])
	assert.Equal(t, "suspicion.wary_at = 200", lines[end-41])
	assert.Equal(t, "suspicion.answer_at = 200", lines[end-38])
	assert.Equal(t, "suspicion.out_of_place_per_second = 150", lines[end-25])
	assert.Equal(t, "suspicion.fall_per_second = 130", lines[end-24])
	assert.Equal(t, "suspicion.keep_away = 128", lines[end-23])
	assert.Equal(t, "suspicion.back_away_factor = 0.75", lines[end-22])
	assert.Equal(t, "suspicion.back_away_probe = 32", lines[end-21])
	assert.Equal(t, "strangeness.drift_per_second = 10", lines[end-14-6])
	assert.Equal(t, "strangeness.strange_at = 600", lines[end-14-1])
	assert.Equal(t, "routines.at_stop_radius = 48", lines[end-14])
	assert.Equal(t, "routines.give_up_ms = 120000", lines[end-12])
	assert.Equal(t, "routines.resume_ms = 3000", lines[end-11])
	assert.Equal(t, "routines.settle_retries = 3", lines[end-10])
	assert.Equal(t, "robot.travel_give_up_ms = 60000", lines[end-9])
	assert.Equal(t, "robot.flee_reach = 192", lines[end-8])
	assert.Equal(t, "robot.flee_factor = 1", lines[end-6])
	assert.Equal(t, "robot.clean_reach = 22", lines[end-5])
	assert.Equal(t, "robot.max_health = 50", lines[end-4])
	assert.Equal(t, "robot.cornered_ms = 1500", lines[end-3])
	assert.Equal(t, "robot.pass_radius = 12", lines[end-2])
	assert.Equal(t, "robot.skip_stuck_ms = 1000", lines[end-1])
	assert.Equal(t, "answer.reach = 1024", lines[end])
	assert.Equal(t, "answer.give_up_ms = 30000", lines[end+2])
	assert.Equal(t, "answer.look_ms = 8000", lines[end+3])
}

func TestTuningCommandsReadAndChangeTheNumbersOfNpcMovement(t *testing.T) {
	numbers := world.DefaultTuning()

	reply, _ := tuningCommand(&numbers, "get steering.gain avoidance.horizon_ms patience.default_ms lanes.standoff step_aside.cooldown_ms destinations.detour_factor")
	assert.Equal(t, "steering.gain = 8\navoidance.horizon_ms = 1200\npatience.default_ms = 1500\nlanes.standoff = 96\nstep_aside.cooldown_ms = 1000\ndestinations.detour_factor = 1.5", reply)

	reply, _ = tuningCommand(&numbers, "set steering.max_turn_rate 3")
	assert.Equal(t, "steering.max_turn_rate = 3", reply)
	assert.Equal(t, float32(3), numbers.Steering.MaxTurnRate)

	reply, _ = tuningCommand(&numbers, "set patience.default_ms 900")
	assert.Equal(t, "patience.default_ms = 900", reply)
	assert.Equal(t, int64(900), numbers.Patience.DefaultMs)

	reply, _ = tuningCommand(&numbers, "set patience.default_ms 1.5")
	assert.Contains(t, reply, "is a whole number")
}

func TestTuningCommandsReadAndChangeTheNumbersOfTheBody(t *testing.T) {
	numbers := world.DefaultTuning()

	reply, _ := tuningCommand(&numbers, "get body.interaction_reach body.infection_ms")
	assert.Equal(t, "body.interaction_reach = 72\nbody.infection_ms = 3000", reply)

	reply, _ = tuningCommand(&numbers, "set body.infection_ms 1500")
	assert.Equal(t, "body.infection_ms = 1500", reply)
	assert.Equal(t, int64(1500), numbers.Body.InfectionMs)

	reply, _ = tuningCommand(&numbers, "set body.inventory_capacity 2.5")
	assert.Contains(t, reply, "is a whole number")
}

func TestTuningCommandsReadAndChangeTheNumbersOfTheAir(t *testing.T) {
	numbers := world.DefaultTuning()

	reply, _ := tuningCommand(&numbers, "get air.door_ms_per_tile")
	assert.Equal(t, "air.door_ms_per_tile = 60", reply)

	reply, _ = tuningCommand(&numbers, "set air.burst_force 3")
	assert.Equal(t, "air.burst_force = 3", reply)
	assert.Equal(t, float32(3), numbers.Air.BurstForce)
}

func TestTuningCommandsReadAndChangeTheEmissionAndVentsOfTheMotes(t *testing.T) {
	numbers := world.DefaultTuning()

	reply, _ := tuningCommand(&numbers, "get motes.emit_speed motes.vent_reach")
	assert.Equal(t, "motes.emit_speed = 100\nmotes.vent_reach = 24", reply)

	reply, _ = tuningCommand(&numbers, "set motes.vent_suction 2")
	assert.Equal(t, "motes.vent_suction = 2", reply)
	assert.Equal(t, float32(2), numbers.Motes.VentSuction)
}

func TestTuningCommandsAnswerWhatIsWrong(t *testing.T) {
	numbers := world.DefaultTuning()
	before := numbers

	for name, attempt := range map[string]struct{ line, reply string }{
		"a path with a typo":     {"set motes.dust_densty 3", `no number is called "motes.dust_densty": nearest are motes.dust_density`},
		"a path for get":         {"get motes.wnd_speed", `no number is called "motes.wnd_speed": nearest are motes.wind_speed`},
		"a group, not a number":  {"get motes", `no number is called "motes"`},
		"not a number":           {"set motes.dust_density lots", `"lots" is not a number`},
		"no number at all":       {"set motes.dust_density", "set what? set <path> <number>: get lists the paths"},
		"nothing":                {"set", "set what? set <path> <number>: get lists the paths"},
		"too many":               {"set motes.dust_density 1 2", "set what? set <path> <number>: get lists the paths"},
		"a whole number's field": {"set motes.dust_cap 1.5", `"motes.dust_cap" is a whole number, and cannot be 1.5`},
		"not finite":             {"set motes.dust_density NaN", `"motes.dust_density" cannot be NaN`},
		"too large":              {"set motes.dust_density 1e300", `"motes.dust_density" cannot be 1e+300: it is out of range`},
	} {
		reply, ok := tuningCommand(&numbers, attempt.line)
		assert.True(t, ok, name)
		assert.Contains(t, reply, attempt.reply, name)
	}

	assert.Equal(t, before, numbers, "nothing was changed")
}

func TestTuningCommandsLeaveOtherLinesAlone(t *testing.T) {
	numbers := world.DefaultTuning()

	for _, line := range []string{"", "   ", "on collision", "list", "help", "getter", "settle"} {
		reply, ok := tuningCommand(&numbers, line)
		assert.False(t, ok, line)
		assert.Empty(t, reply, line)
	}

	assert.Contains(t, consoleHelp, "get [path]")
	assert.Contains(t, consoleHelp, "set <path> <n>")
}
