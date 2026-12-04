package main

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/client/screenshot"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOutIsOneScreenshotAfterTheWait(t *testing.T) {
	script, err := buildScript("/tmp/a.png", 750, nil)

	require.NoError(t, err)
	assert.Equal(t, screenshot.Script{{AtMs: 750, Kind: screenshot.KindShot, Path: "/tmp/a.png"}}, script)
}

func TestStepsAndOutAreOneScript(t *testing.T) {
	script, err := buildScript("/tmp/a.png", 900, stepFlags{"100 key escape", "200 mouse 5,5"})

	require.NoError(t, err)
	assert.Len(t, script, 4, "a key is two actions, a mouse step one, and the screenshot one")
	assert.Equal(t, screenshot.KindShot, script[3].Kind)
}

func TestAScriptWithNothingInItIsAMistake(t *testing.T) {
	_, err := buildScript("", 500, nil)

	if assert.Error(t, err) {
		assert.Contains(t, err.Error(), "nothing to do")
	}
}

func TestAStepThatIsWrongNamesItself(t *testing.T) {
	_, err := buildScript("", 0, stepFlags{"100 key escape", "200 dance"})

	if assert.Error(t, err) {
		assert.Contains(t, err.Error(), `step "200 dance"`)
	}
}

func TestAScriptThatPressesAKeyThatIsDownIsRefused(t *testing.T) {
	_, err := buildScript("", 0, stepFlags{"100 key down", "150 key down"})

	if assert.Error(t, err) {
		assert.Contains(t, err.Error(), "goes down while it has been down")
	}
}
