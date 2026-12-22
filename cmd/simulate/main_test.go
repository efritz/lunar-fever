package main

import (
	"bytes"
	"encoding/json"
	"image/png"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world/simulation"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// simulate runs the command with the given flags, writing its images to a directory of the
// test's own. It returns what the command printed without the last line, which names that
// directory, and the directory.
func simulate(t *testing.T, args ...string) (text, outDir string) {
	t.Helper()

	outDir = t.TempDir()
	var stdout bytes.Buffer
	require.NoError(t, run(append([]string{"-out", outDir}, args...), &stdout))

	text, last, ok := strings.Cut(stdout.String(), "images written to ")
	require.True(t, ok, "the command says where the images went")
	assert.Equal(t, outDir+"\n", last)

	return text, outDir
}

// images returns the names of the images in a directory, in order.
func images(t *testing.T, dir string) []string {
	t.Helper()

	entries, err := os.ReadDir(dir)
	require.NoError(t, err)

	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}

	return names
}

// npcLine is a line of the text that says how one npc of a scenario got on. The first npc
// of a scenario has the scenario's name before its own.
var npcLine = regexp.MustCompile(`^(\S*) +(\S+) +(arrived \d+ms|never arrived \(ended \d+ away\)) \| obstacle contact \d+ frames in \d+ episodes \| body contact \d+ frames in \d+ episodes \| stuck \d+ms \| blocked up to \d+ms, rerouted \d+ times \| \d+ off-mesh frames \(max [\d.]+\) \| traveled \d+, planned \d+( \| ended with \d+ health)?$`)

// A change to npc movement is checked by comparing the text of two runs, which means
// nothing unless the same flags print the same text.
func TestRunPrintsTheSameTextForTheSameFlags(t *testing.T) {
	flags := []string{"-fixed=false", "-random", "3", "-crowd", "2", "-seed", "7", "-mixed"}

	text, outDir := simulate(t, flags...)
	again, _ := simulate(t, flags...)
	assert.Equal(t, text, again)

	otherSeed, _ := simulate(t, "-fixed=false", "-random", "3", "-crowd", "2", "-seed", "8", "-mixed")
	assert.NotEqual(t, text, otherSeed, "the seed chooses where the npcs walk")

	// Three scenarios of three npcs each, and then the totals
	lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	require.Greater(t, len(lines), 9)

	var scenarios, npcs []string
	for _, line := range lines[:9] {
		match := npcLine.FindStringSubmatch(line)
		require.NotNil(t, match, "%q is not how an npc got on", line)

		if match[1] != "" {
			scenarios = append(scenarios, match[1])
		}
		npcs = append(npcs, match[2])
	}
	assert.Equal(t, []string{"random-01", "random-02", "random-03"}, scenarios)
	assert.Equal(t, []string{"npc", "npc-2", "npc-3", "npc", "npc-2", "npc-3", "npc", "npc-2", "npc-3"}, npcs)

	totals := strings.Join(lines[9:], "\n")
	assert.Regexp(t, `^3 scenarios, \d+ arrived`, totals)
	assert.Regexp(t, `\n9 npcs, \d+ arrived, \d+ obstacle contact frames, \d+ body contact frames, \d+ms stuck in total\n`, totals)
	assert.Regexp(t, `\n\d+ update steps$`, totals)

	// An overview of each scenario, and closeups of where its npcs touched something
	names := images(t, outDir)
	for _, scenario := range scenarios {
		assert.Contains(t, names, scenario+".png")
	}
	for _, name := range names {
		assert.Regexp(t, `^random-0[123](-npc-\d)?(-contact-[123])?\.png$`, name)

		f, err := os.Open(filepath.Join(outDir, name))
		require.NoError(t, err)
		_, err = png.Decode(f)
		assert.NoError(t, err, "%s is an image", name)
		f.Close()
	}
}

func TestRunFlagsChooseWhatRuns(t *testing.T) {
	fixed := simulation.FixedScenarios()
	require.NotEmpty(t, fixed)

	t.Run("one fixed scenario by name", func(t *testing.T) {
		text, outDir := simulate(t, "-scenario", fixed[0].Name, "-closeups", "0")
		assert.True(t, strings.HasPrefix(text, fixed[0].Name+" "), "the scenario is the first line")
		assert.Contains(t, text, "\n1 scenarios, ")
		assert.Equal(t, []string{fixed[0].Name + ".png"}, images(t, outDir), "no closeups were asked for")
	})

	t.Run("no scenario of that name", func(t *testing.T) {
		text, outDir := simulate(t, "-scenario", "no-such-scenario")
		assert.True(t, strings.HasPrefix(text, "0 scenarios, 0 arrived"))
		assert.Empty(t, images(t, outDir))
	})

	t.Run("without the fixed scenarios", func(t *testing.T) {
		text, _ := simulate(t, "-fixed=false", "-random", "1")
		assert.True(t, strings.HasPrefix(text, "random-01 "))
		assert.Contains(t, text, "\n1 scenarios, ")
	})

	t.Run("a walk between two points", func(t *testing.T) {
		from, to := maps.TileCenter(1, 1), maps.TileCenter(1, 4)
		text, outDir := simulate(t, "-walk", "96,96:288,96")
		require.Equal(t, [4]float32{96, 96, 288, 96}, [4]float32{from.X, from.Y, to.X, to.Y}, "the walk is along room A of the test map")

		assert.Regexp(t, `^walk +npc +arrived \d+ms \| `, text)
		assert.Contains(t, text, "\n1 scenarios, 1 arrived")
		assert.Contains(t, images(t, outDir), "walk.png")
	})

	t.Run("a trace of where every body is", func(t *testing.T) {
		traced, _ := simulate(t, "-walk", "96,96:288,96", "-trace", "1000")
		// The first update ends eight milliseconds in, and every 125th after it is traced
		assert.Regexp(t, `(?m)^ +8ms npc +at +96, +96 speed `, traced)
		assert.Regexp(t, `(?m)^ +1008ms npc +at `, traced)
		assert.Equal(t, 2, strings.Count(traced, " speed "), "the walk takes under two seconds")

		// An interval shorter than an update is every update, and not a loop that never ends
		every, _ := simulate(t, "-walk", "96,96:288,96", "-trace", "1")
		assert.Regexp(t, `(?m)^ +16ms npc +at `, every)
		assert.Contains(t, every, "\n"+strconv.Itoa(strings.Count(every, " speed "))+" update steps\n")
	})

	t.Run("the game's default map", func(t *testing.T) {
		text, _ := simulate(t, "-map", "default", "-random", "2", "-remove-arrived")
		assert.True(t, strings.HasPrefix(text, "random-01 "), "the fixed scenarios are of the test map and do not run on another")
		assert.Contains(t, text, "\n2 scenarios, ")
	})

	t.Run("a map from a file", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "map.dat")
		f, err := os.Create(path)
		require.NoError(t, err)
		require.NoError(t, maps.WriteTileMap(maps.NewTestMap(), f))
		require.NoError(t, f.Close())

		fromFile, _ := simulate(t, "-map", path, "-random", "2", "-seed", "3")
		builtIn, _ := simulate(t, "-fixed=false", "-random", "2", "-seed", "3")
		assert.Equal(t, builtIn, fromFile, "the same map gives the same run wherever it came from")
	})

	t.Run("a map from the editor places its items", func(t *testing.T) {
		save := func(items ...maps.Item) string {
			path := filepath.Join(t.TempDir(), "map.dat")
			f, err := os.Create(path)
			require.NoError(t, err)
			require.NoError(t, maps.WriteMap(maps.NewAirLockTestMap(), maps.NewItems(items...), f))
			require.NoError(t, f.Close())

			return path
		}

		// The chamber is between two doorways, and is one
		good := save(maps.Item{Kind: maps.ItemAirLock, Tile: maps.AirLockTestChamber})
		text, _ := simulate(t, "-map", good, "-fixed=false", "-random", "1")
		assert.NotContains(t, text, "level:")
		// An air lock, a switch beside its first door, and a vent between the rooms are all placed, and
		// none is told of
		// a switch with no doorway near it, and a vent with no other end, are told of when they are not
		all := save(
			maps.Item{Kind: maps.ItemAirLock, Tile: maps.AirLockTestChamber},
			maps.Item{Kind: maps.ItemSwitch, Tile: maps.Tile{Row: 3, Col: 3}},
			maps.Item{Kind: maps.ItemVent, Tile: maps.Tile{Row: 1, Col: 1}, Link: maps.Tile{Row: 1, Col: 8}, Linked: true},
			maps.Item{Kind: maps.ItemVent, Tile: maps.Tile{Row: 1, Col: 8}, Link: maps.Tile{Row: 1, Col: 1}, Linked: true},
		)
		text, _ = simulate(t, "-map", all, "-fixed=false", "-random", "1")

		assert.NotContains(t, text, "level:")
		// Each of these is told of before the runs, which a map read for its tiles alone never was
		bad := save(
			maps.Item{Kind: maps.ItemAirLock, Tile: maps.Tile{Row: 1, Col: 1}},
			maps.Item{Kind: maps.ItemVent, Tile: maps.Tile{Row: 2, Col: 2}},
		)
		text, _ = simulate(t, "-map", bad, "-fixed=false", "-random", "1")
		assert.Regexp(t, `^level: the air lock at row 1 and column 1 is not one: `, text)
		assert.Contains(t, text, "\nlevel: the vent end at row 2 and column 2 has no other end to lead to\n")
	})
}

// The scenarios of the air lock test map are asked for, run on that map, and print what the
// tests of the scenarios hold of them.
func TestRunAirLockScenarios(t *testing.T) {
	airLock := simulation.AirLockScenarios()
	require.NotEmpty(t, airLock)

	text, outDir := simulate(t, "-air-lock", "-closeups", "0")
	again, _ := simulate(t, "-air-lock", "-closeups", "0")
	assert.Equal(t, text, again)
	assert.NotContains(t, text, "level:")

	var names, expected []string
	for _, line := range strings.Split(text, "\n") {
		if match := npcLine.FindStringSubmatch(line); match != nil && match[1] != "" {
			names = append(names, match[1])
		}
	}
	for _, scenario := range airLock {
		expected = append(expected, scenario.Name)
		assert.Contains(t, images(t, outDir), scenario.Name+".png")
	}
	assert.Equal(t, expected, names, "the fixed scenarios of the test map do not run on it")

	// Both arrive, since the air lock lets them through
	assert.Contains(t, text, "\n"+strconv.Itoa(len(airLock))+" scenarios, "+strconv.Itoa(len(airLock))+" arrived")

	for _, other := range []string{"-map=default", "-breach", "-infect", "-poison"} {
		var stdout bytes.Buffer
		err := run([]string{"-out", t.TempDir(), "-air-lock", other}, &stdout)
		require.Error(t, err, other)
		assert.Contains(t, err.Error(), "the -air-lock scenarios are of the built-in air lock test map")
	}
}

// The scenarios with a breach are asked for, and say what the breach did. What runs without
// them prints nothing of breaches, so its text is still what it was before there were any.
func TestRunBreachScenarios(t *testing.T) {
	breaches := simulation.BreachScenarios()
	require.NotEmpty(t, breaches)

	text, outDir := simulate(t, "-fixed=false", "-breach", "-closeups", "0")
	again, _ := simulate(t, "-fixed=false", "-breach", "-closeups", "0")
	assert.Equal(t, text, again)

	// The first line of each scenario is that of its own npc, as for any other scenario
	var names, expected []string
	for _, line := range strings.Split(text, "\n") {
		if match := npcLine.FindStringSubmatch(line); match != nil && match[1] != "" {
			names = append(names, match[1])
		}
	}
	for _, scenario := range breaches {
		expected = append(expected, scenario.Name)
		assert.Contains(t, images(t, outDir), scenario.Name+".png")
	}
	assert.Equal(t, expected, names)

	assert.Regexp(t, `(?m)^ +breach +1000ms \(0,1\) south \| outside / room \d+ at 1\.00 \| no rooms merged \| \d+ rooms$`, text)
	assert.Regexp(t, `(?m)^ +breach +400ms \(1,5\) east \| room \d+ at 1\.00 / room \d+ at 1\.00 \| room \d+ into room \d+ \| \d+ rooms$`, text)
	assert.Regexp(t, `(?m)^ +breach +400ms \(2,2\) east \| nothing on that edge$`, text)
	assert.Regexp(t, `(?m)^ +air +room \d+ at 0\.00 \| \d of 5 bodies outside \| peak swept speed 0\.\d{3}$`, text)
	assert.Regexp(t, `(?m)^ +air +no room lost air \| 0 of 2 bodies outside \| peak swept speed 0\.000$`, text)
	assert.Regexp(t, `(?m)^ +swept +npc-2 \d+ms \| displaced \d+ \| peak speed 0\.\d{3} \| ended (outside|in room \d+)$`, text)
	assert.Regexp(t, `\n\d+ update steps\n\d+ breaches, \d+ bodies ended outside\n$`, text)
	assert.Contains(t, text, "\n"+strconv.Itoa(len(breaches))+" scenarios, ")

	t.Run("one by name", func(t *testing.T) {
		text, _ := simulate(t, "-breach", "-scenario", "breach-nothing", "-closeups", "0")
		assert.True(t, strings.HasPrefix(text, "breach-nothing "))
		assert.Contains(t, text, "\n1 scenarios, 1 arrived")
		assert.NotContains(t, text, " air ", "nothing was breached")
		assert.NotContains(t, text, "breaches, ")
	})

	t.Run("after the fixed scenarios", func(t *testing.T) {
		fixed := simulation.FixedScenarios()
		only := []string{"-scenario", fixed[0].Name, "-closeups", "0"}

		without, _ := simulate(t, only...)
		with, _ := simulate(t, append([]string{"-breach"}, only...)...)
		assert.Equal(t, without, with, "a fixed scenario runs as it does without them")
		assert.NotContains(t, without, "breach")
	})

	t.Run("not unless asked for", func(t *testing.T) {
		text, _ := simulate(t, "-scenario", "breach-nothing")
		assert.True(t, strings.HasPrefix(text, "0 scenarios, "))
	})
}

// The scenarios with poison are asked for, and say who it infected. What runs without them
// prints nothing of poison, so its text is still what it was before there was any.
func TestRunPoisonScenarios(t *testing.T) {
	poison := simulation.PoisonScenarios()
	require.NotEmpty(t, poison)

	text, outDir := simulate(t, "-fixed=false", "-poison", "-closeups", "0")
	again, _ := simulate(t, "-fixed=false", "-poison", "-closeups", "0")
	assert.Equal(t, text, again, "the same seed infects the same bodies at the same times")

	var names, expected []string
	for _, line := range strings.Split(text, "\n") {
		if match := npcLine.FindStringSubmatch(line); match != nil && match[1] != "" {
			names = append(names, match[1])
		}
	}
	for _, scenario := range poison {
		expected = append(expected, scenario.Name)
		assert.Contains(t, images(t, outDir), scenario.Name+".png")
	}
	assert.Equal(t, expected, names)

	assert.Regexp(t, `(?m)^ +poison +released 80 at \d+ms \| \d of 5 bodies infected$`, text)
	assert.Regexp(t, `(?m)^ +infected +npc-2 at \d+ms$`, text)
	assert.Regexp(t, `(?m)^ +infected +npc at \d+ms$`, text)
	assert.NotRegexp(t, `(?m)^ +infected +(far|neighbor) at`, text, "nobody out of reach is infected")
	assert.Regexp(t, `\n\d+ update steps\n\d+ breaches, \d+ bodies ended outside\n\d+ releases of poison, \d+ bodies infected\n$`, text)

	t.Run("a run with no release prints nothing of it", func(t *testing.T) {
		text, _ := simulate(t, "-poison", "-scenario", "poison-none", "-closeups", "0")
		assert.True(t, strings.HasPrefix(text, "poison-none "))
		assert.NotContains(t, text, "poison ")
		assert.NotContains(t, text, "releases of poison")
	})

	t.Run("after the fixed scenarios", func(t *testing.T) {
		fixed := simulation.FixedScenarios()
		only := []string{"-scenario", fixed[0].Name, "-closeups", "0"}

		without, _ := simulate(t, only...)
		with, _ := simulate(t, append([]string{"-poison"}, only...)...)
		assert.Equal(t, without, with, "a fixed scenario runs as it does without them")
		assert.NotContains(t, without, "poison")
	})

	t.Run("not unless asked for", func(t *testing.T) {
		text, _ := simulate(t, "-scenario", "poison-room")
		assert.True(t, strings.HasPrefix(text, "0 scenarios, "))
	})
}

func TestRunReportsWhatItCannotDo(t *testing.T) {
	garbage := filepath.Join(t.TempDir(), "map.dat")
	require.NoError(t, os.WriteFile(garbage, []byte("not a map"), 0o644))

	blocked := filepath.Join(t.TempDir(), "file")
	require.NoError(t, os.WriteFile(blocked, nil, 0o644))

	for _, tc := range []struct {
		name     string
		args     []string
		expected string
	}{
		{"a walk that is not two points", []string{"-walk", "96,96"}, "walk must look like x1,y1:x2,y2"},
		{"a map that is not there", []string{"-map", filepath.Join(t.TempDir(), "missing.dat")}, "no such file"},
		{"a map that cannot be read", []string{"-map", garbage}, garbage},
		{"breach scenarios on another map", []string{"-map", "default", "-breach"}, "the -breach scenarios are of the built-in test map"},
		{"poison scenarios on another map", []string{"-map", "default", "-poison"}, "the -poison scenarios are of the built-in test map"},
		{"an argument that is not a flag", []string{"random-01"}, `unexpected argument "random-01"`},
		{"somewhere images cannot be written", []string{"-out", filepath.Join(blocked, "images")}, "not a directory"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stdout bytes.Buffer
			err := run(append([]string{"-out", t.TempDir()}, tc.args...), &stdout)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.expected)
			assert.NotContains(t, stdout.String(), "images written to")
		})
	}
}

// The scenarios with a carrier are asked for, and say who it infected.
func TestRunInfectionScenarios(t *testing.T) {
	text, _ := simulate(t, "-fixed=false", "-infect", "-closeups", "0")

	assert.Regexp(t, `(?m)^carrier-stands `, text)
	assert.Regexp(t, `(?m)^ +infected +npc at \d+ms$`, text)
	assert.NotRegexp(t, `(?m)^ +infected +(behind|far) at`, text)
	assert.NotContains(t, text, "poison ")
}

// A file of numbers laid over the defaults changes the run, a run without one is the run it
// was, and a file that is wrong stops the command before it runs anything.
func TestRunWithATuningFile(t *testing.T) {
	file := func(text string) string {
		path := filepath.Join(t.TempDir(), "tuning.json")
		require.NoError(t, os.WriteFile(path, []byte(text), 0o644))
		return path
	}

	args := []string{"-fixed=false", "-poison", "-closeups", "0"}
	plain, _ := simulate(t, args...)
	require.Contains(t, plain, "bodies infected")
	assert.NotContains(t, plain, "4 releases of poison, 0 bodies infected", "poison infects someone by default")

	short, _ := simulate(t, append([]string{"-tuning", file(`{"motes": {"poison_life_sec": 0.001}}`)}, args...)...)
	assert.Contains(t, short, "4 releases of poison, 0 bodies infected", "poison that is gone in a moment infects nobody")

	same, _ := simulate(t, append([]string{"-tuning", file(`{"motes": {"poison_life_sec": 24}}`)}, args...)...)
	assert.Equal(t, plain, same, "the default number is the default")

	infect := []string{"-fixed=false", "-infect", "-closeups", "0"}
	plainInfect, _ := simulate(t, infect...)
	slow, _ := simulate(t, append([]string{"-tuning", file(`{"body": {"infection_ms": 6000}}`)}, infect...)...)
	assert.NotEqual(t, plainInfect, slow, "a number of the body is taken")
	assert.Regexp(t, `(?m)^ +infected +npc at 6\d{3}ms$`, slow)

	breach := []string{"-fixed=false", "-breach", "-closeups", "0"}
	plainBreach, _ := simulate(t, breach...)
	sealed, _ := simulate(t, append([]string{"-tuning", file(`{"air": {"vent_ms_per_tile": 60}}`)}, breach...)...)
	assert.Equal(t, plainBreach, sealed, "the default number is the default")

	slowVent, _ := simulate(t, append([]string{"-tuning", file(`{"air": {"vent_ms_per_tile": 600}}`)}, breach...)...)
	assert.NotEqual(t, plainBreach, slowVent, "a number of the air is taken")

	samePoison, _ := simulate(t, append([]string{"-tuning", file(`{"motes": {"poison_life_sec": 24}}`)}, args...)...)
	assert.Equal(t, plain, samePoison, "the default number is the default")

	shortPoison, _ := simulate(t, append([]string{"-tuning", file(`{"motes": {"poison_life_sec": 0.01}}`)}, args...)...)
	assert.NotEqual(t, plain, shortPoison, "numbers of the motes are taken")

	var stdout bytes.Buffer
	err := run(append([]string{"-out", t.TempDir(), "-tuning", file(`{"motes": {"poison_lfe_sec": 1}}`)}, args...), &stdout)
	require.Error(t, err)
	assert.ErrorContains(t, err, "motes.poison_lfe_sec")
	assert.Empty(t, stdout.String(), "nothing is run")

	err = run([]string{"-out", t.TempDir(), "-tuning", filepath.Join(t.TempDir(), "missing.json")}, &stdout)
	assert.ErrorIs(t, err, os.ErrNotExist)
}

// A file that names the numbers of how an npc moves is taken, and a number left at its default
// is the run it was.
func TestRunWithATuningFileOfNpcMovement(t *testing.T) {
	file := func(text string) string {
		path := filepath.Join(t.TempDir(), "tuning.json")
		require.NoError(t, os.WriteFile(path, []byte(text), 0o644))
		return path
	}

	args := []string{"-fixed=false", "-random", "3", "-crowd", "3", "-mixed", "-closeups", "0"}
	plain, _ := simulate(t, args...)

	same, _ := simulate(t, append([]string{"-tuning", file(`{"steering": {"desired_speed": 0.15}, "lanes": {"standoff": 96}}`)}, args...)...)
	assert.Equal(t, plain, same, "the default numbers are the defaults")

	for name, tuning := range map[string]string{
		"steering":  `{"steering": {"desired_speed": 0.08}}`,
		"avoidance": `{"avoidance": {"horizon_ms": 100, "min_time_ms": 50}}`,
		"patience":  `{"patience": {"default_ms": 100}}`,
	} {
		changed, _ := simulate(t, append([]string{"-tuning", file(tuning)}, args...)...)
		assert.NotEqual(t, plain, changed, "a number of the %s is taken", name)
	}
}

// The play stats of a run are the same on every run of the same flags, are taken on the world's
// clock, count what the run did, and change nothing of what is printed.
func TestRunWritesThePlayStatsSamples(t *testing.T) {
	statsOf := func(args ...string) (string, []statsLine) {
		t.Helper()

		path := filepath.Join(t.TempDir(), "stats.jsonl")
		text, _ := simulate(t, append([]string{"-stats", path}, args...)...)

		data, err := os.ReadFile(path)
		require.NoError(t, err)

		var lines []statsLine
		for _, line := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n") {
			var parsed statsLine
			require.NoError(t, json.Unmarshal([]byte(line), &parsed), "%q is a sample", line)
			lines = append(lines, parsed)
		}

		return text, lines
	}

	infect := []string{"-fixed=false", "-infect", "-closeups", "0"}
	text, lines := statsOf(infect...)
	again, sameLines := statsOf(infect...)
	assert.Equal(t, text, again)
	assert.Equal(t, lines, sameLines, "the same flags write the same samples")

	plain, _ := simulate(t, infect...)
	assert.Equal(t, plain, text, "taking samples changes nothing that is printed")

	completed := 0
	for _, line := range lines {
		if line.Scenario == "carrier-stands" {
			completed += line.InfectionsCompleted
		}
	}
	assert.Positive(t, completed, "the carrier that stands infects the npc beside it")

	var vented []int64
	for _, line := range lines {
		if line.Scenario == "carrier-vented" {
			vented = append(vented, line.ClockMs)
		}
	}
	require.Greater(t, len(vented), 2)
	assert.Equal(t, []int64{10000, 20000, 30000}, vented[:3], "a sample every ten seconds of the world's clock")
	assert.Greater(t, vented[len(vented)-1], int64(30000), "and one at the end of the run")

	_, fine := statsOf(append([]string{"-stats-every", "1000"}, infect...)...)
	assert.Greater(t, len(fine), len(lines), "a shorter cadence takes more samples")

	var stdout bytes.Buffer
	err := run([]string{"-out", t.TempDir(), "-stats", filepath.Join(t.TempDir(), "s.jsonl"), "-stats-every", "0"}, &stdout)
	assert.ErrorContains(t, err, "-stats-every")
}
