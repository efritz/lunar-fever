package debug

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/efritz/lunar-fever/internal/game/client/clienttest"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/motes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// write puts text in a file, dated at a time of its own so that the two writes of a test are
// different whatever the clock of the disk is.
func write(t *testing.T, path, text string, at int) {
	t.Helper()

	require.NoError(t, os.WriteFile(path, []byte(text), 0o644))
	when := time.Unix(1_000_000+int64(at), 0)
	require.NoError(t, os.Chtimes(path, when, when))
}

func logged(console *Console) string {
	return strings.Join(console.Log(100), "\n")
}

func TestTheFileOfTuningIsLaidOverTheDefaultsWhenItChanges(t *testing.T) {
	ctx, _ := clienttest.GameContext(t)
	console := NewConsole()
	path := filepath.Join(t.TempDir(), "tuning.json")
	s := NewTuningReloadSystem(ctx, console, path)

	s.Process(16)
	assert.Equal(t, world.DefaultTuning(), ctx.World.Tuning, "no file is the defaults, and nothing is said of it")
	assert.Empty(t, logged(console))

	write(t, path, `{"motes": {"dust_density": 5, "wind_max": 100}}`, 1)
	s.Process(500)
	assert.Equal(t, float32(2.2), ctx.World.Tuning.Motes.DustDensity, "it is not looked at again for a second")

	s.Process(500)
	assert.Equal(t, float32(5), ctx.World.Tuning.Motes.DustDensity)
	assert.Equal(t, float32(100), ctx.World.Tuning.Motes.WindMax)
	assert.Equal(t, float32(130), ctx.World.Tuning.Motes.WindSpeed, "what is not in the file is the default")
	assert.Contains(t, logged(console), "tuning: read "+path)
	assert.Same(t, &ctx.World.Tuning.Motes, ctx.Motes.Tuning(), "the motes run on the numbers that were changed")

	// A number taken out of the file is the default again
	write(t, path, `{"motes": {"dust_density": 7}}`, 2)
	s.Process(1000)
	assert.Equal(t, float32(7), ctx.World.Tuning.Motes.DustDensity)
	assert.Equal(t, float32(320), ctx.World.Tuning.Motes.WindMax)

	// A file that is not changed is not read again, so what the console set stays
	ctx.World.Tuning.Motes.Bounce = 0.9
	s.Process(1000)
	assert.Equal(t, float32(0.9), ctx.World.Tuning.Motes.Bounce)

	// A file that is wrong leaves what there was, says so once, and is not read again
	write(t, path, `{"motes": {"dust_densty": 9}}`, 3)
	s.Process(1000)
	assert.Equal(t, float32(7), ctx.World.Tuning.Motes.DustDensity)
	assert.Contains(t, logged(console), "motes.dust_densty")
	assert.Contains(t, logged(console), "left as it was")

	lines := len(console.Log(100))
	s.Process(1000)
	assert.Len(t, console.Log(100), lines, "nothing more is said until the file changes")

	// The file put right is read
	write(t, path, `{"motes": {"dust_density": 9}}`, 4)
	s.Process(1000)
	assert.Equal(t, float32(9), ctx.World.Tuning.Motes.DustDensity)

	// A file that goes puts the defaults back
	require.NoError(t, os.Remove(path))
	s.Process(1000)
	assert.Equal(t, world.DefaultTuning(), ctx.World.Tuning)
	assert.Contains(t, logged(console), "is gone: the defaults are back")

	s.Process(1000)
	assert.Equal(t, world.DefaultTuning(), ctx.World.Tuning)
}

func TestAFileThatIsNotJSONLeavesTheNumbersAsTheyWere(t *testing.T) {
	ctx, _ := clienttest.GameContext(t)
	console := NewConsole()
	path := filepath.Join(t.TempDir(), "tuning.json")
	write(t, path, `not json`, 1)

	NewTuningReloadSystem(ctx, console, path).Process(16)

	assert.Equal(t, world.DefaultTuning(), ctx.World.Tuning)
	assert.Contains(t, logged(console), "left as it was")
}

// A file that is there when the game starts is read before the first update, so that the base is
// filled with what it names and not with what the defaults make.
func TestTheFileThatIsThereAtStartIsReadBeforeTheFirstUpdate(t *testing.T) {
	ctx, _ := clienttest.GameContext(t)
	path := filepath.Join(t.TempDir(), "tuning.json")
	write(t, path, `{"motes": {"dust_density": 0}}`, 1)

	s := NewTuningReloadSystem(ctx, NewConsole(), path)
	s.(interface{ Init() }).Init()
	assert.Zero(t, ctx.World.Tuning.Motes.DustDensity)

	ctx.Motes.Step(0.016)
	assert.Zero(t, ctx.Motes.Count(motes.Dust), "the first step fills the base with none")

	s.Process(16)
	assert.Zero(t, ctx.World.Tuning.Motes.DustDensity, "it is not looked at again at once")
}
