package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// small is a run that takes a moment: a few rooms, a few npcs, a few steps.
var small = []string{"-rooms", "3", "-npcs", "6", "-warmup", "50", "-steps", "200", "-repeat", "1"}

func runScale(t *testing.T, args ...string) (string, error) {
	t.Helper()

	var out bytes.Buffer
	err := run(args, &out)
	return out.String(), err
}

// workload returns what a run printed that is the same on every run of the same flags.
func workload(t *testing.T, out string) string {
	t.Helper()

	head, _, ok := strings.Cut(out, "measured:")
	require.True(t, ok, "the report has a measured section: %s", out)

	return head
}

func TestRunIsDeterministic(t *testing.T) {
	first, err := runScale(t, small...)
	require.NoError(t, err)

	second, err := runScale(t, small...)
	require.NoError(t, err)

	assert.Equal(t, workload(t, first), workload(t, second))

	other, err := runScale(t, append(small[:len(small):len(small)], "-seed", "2")...)
	require.NoError(t, err)
	assert.NotEqual(t, workload(t, first), workload(t, other), "another seed is another crowd")
}

func TestRunRejectsWhatItCannotRun(t *testing.T) {
	for name, args := range map[string][]string{
		"no steps":           {"-steps", "0"},
		"no rooms":           {"-rooms", "0"},
		"more npcs than fit": {"-rooms", "1", "-npcs", "1000"},
		"unknown ladder":     {"-ladder", "nope"},
		"too many rungs":     {"-ladder", "rooms", "-rungs", "99"},
		"unknown phase":      {"-profile-phase", "never"},
		"extra argument":     {"extra"},
	} {
		_, err := runScale(t, args...)
		assert.Error(t, err, name)
	}
}

func TestLadderSizesGrow(t *testing.T) {
	for _, name := range ladderNames() {
		sizes, err := ladderSizes(name, 0)
		require.NoError(t, err)
		assert.Len(t, sizes, ladders[name].standard)

		all, err := ladderSizes(name, len(ladders[name].sizes))
		require.NoError(t, err)

		for i := 1; i < len(all); i++ {
			assert.Greater(t, all[i].npcs, all[i-1].npcs, "%s grows from %s to %s", name, all[i-1].name, all[i].name)
		}
	}
}

func TestExponent(t *testing.T) {
	at := func(npcs int, ms float64) Result { return Result{Npcs: npcs, Update: Update{MeanMs: ms}} }

	n, ok := exponent(at(10, 1), at(100, 100), npcCount)
	require.True(t, ok)
	assert.InDelta(t, 2, n, 1e-9, "a hundred times the time for ten times the npcs is a square")

	n, ok = exponent(at(10, 1), at(40, 4), npcCount)
	require.True(t, ok)
	assert.InDelta(t, 1, n, 1e-9)

	_, ok = exponent(at(10, 1), at(10, 2), npcCount)
	assert.False(t, ok, "the same size has no growth")

	_, ok = exponent(at(10, 0), at(20, 2), npcCount)
	assert.False(t, ok, "a time of nothing has none either")
}

// TestBaseline writes a report, compares a run with it, and compares it with one that was
// quicker and allocated less, which the run is then slower than and allocates more than.
func TestBaseline(t *testing.T) {
	path := filepath.Join(t.TempDir(), "baseline.json")

	_, err := runScale(t, append(small[:len(small):len(small)], "-json", path)...)
	require.NoError(t, err)

	report, err := readReport(path)
	require.NoError(t, err)
	require.Len(t, report.Results, 1)
	assert.NotEmpty(t, report.Results[0].Systems)

	// Against itself nothing is slower, whatever the clock said the second time
	out, err := runScale(t, append(small[:len(small):len(small)], "-baseline", path, "-tolerance", "100000", "-strict")...)
	require.NoError(t, err)
	assert.Contains(t, out, "ok")
	assert.Contains(t, out, "same")

	report.Results[0].Update.MeanMs /= 1000
	report.Results[0].Memory.AllocsPerStep = 0
	report.Results[0].Memory.BytesPerStep = 0
	require.NoError(t, report.write(path))

	out, err = runScale(t, append(small[:len(small):len(small)], "-baseline", path, "-strict")...)
	assert.Error(t, err)
	assert.Contains(t, out, "slower")

	// Without -strict it says so and goes on
	_, err = runScale(t, append(small[:len(small):len(small)], "-baseline", path)...)
	assert.NoError(t, err)
}

func TestCompareHoldsAnotherMachineToAllocationsOnly(t *testing.T) {
	at := func(arch string, ms, allocs float64) Report {
		return Report{OS: "darwin", Arch: arch, Procs: 8, Seed: 1, Steps: 10, Results: []Result{{
			Name: "a", Digest: "x", Update: Update{MeanMs: ms}, Memory: Memory{AllocsPerStep: allocs},
		}}}
	}

	var out bytes.Buffer
	assert.Zero(t, compare(&out, at("arm64", 1, 10), at("amd64", 50, 10), 25), "50 times the time on another machine is not slower")
	assert.Contains(t, out.String(), "another kind of machine")

	assert.Equal(t, 1, compare(&out, at("arm64", 1, 10), at("amd64", 1, 100), 25), "ten times the allocations is, on any")
}

// A tuning file is read and checked before anything is measured: one that names no number is the
// defaults, and one that names a number there is not, or is not there, is an error.
func TestRunWithATuningFile(t *testing.T) {
	file := func(text string) string {
		path := filepath.Join(t.TempDir(), "tuning.json")
		require.NoError(t, os.WriteFile(path, []byte(text), 0o644))
		return path
	}

	plain, err := runScale(t, small...)
	require.NoError(t, err)

	same, err := runScale(t, append([]string{"-tuning", file(`{}`)}, small...)...)
	require.NoError(t, err)
	assert.Equal(t, workload(t, plain), workload(t, same), "no numbers named is the defaults")

	_, err = runScale(t, append([]string{"-tuning", file(`{"motes": {"nope": 1}}`)}, small...)...)
	assert.ErrorContains(t, err, "motes.nope")

	_, err = runScale(t, append([]string{"-tuning", filepath.Join(t.TempDir(), "missing.json")}, small...)...)
	assert.ErrorIs(t, err, os.ErrNotExist)
}
