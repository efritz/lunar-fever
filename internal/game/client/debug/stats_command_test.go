package debug

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// playStats is play stats that say how often they were flushed.
type playStats struct {
	flushes int
}

func (p *playStats) Describe() string { return "play stats on" }

func (p *playStats) Flush() { p.flushes++ }

func TestStatsSaysWhatPlayStatsAreDoingAndFlushSendsFirst(t *testing.T) {
	c := commandsOver(t, 0, 0)
	assert.Equal(t, "this game keeps no play stats", say(t, c, "stats"))

	stats := &playStats{}
	c.Stats = stats

	assert.Equal(t, "play stats on", say(t, c, "stats"))
	assert.Zero(t, stats.flushes)

	assert.Equal(t, "play stats on", say(t, c, "stats flush"), "it needs no cheats")
	assert.Equal(t, 1, stats.flushes)

	assert.Equal(t, "stats takes nothing or flush", say(t, c, "stats now"))
}
