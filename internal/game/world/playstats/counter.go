package playstats

import "github.com/efritz/lunar-fever/internal/game/world"

// Counter hears what happens in a world and takes samples of it. It subscribes to the world's
// topics when it is made, keeps the counts since the last sample on itself, and changes nothing
// of the world. A world's topics cannot be unsubscribed from, so a counter is made once for a
// world and lives as long as it does.
type Counter struct {
	world *world.World

	// since holds the counts of what happened since the last sample, and is cleared by Take.
	since Sample
}

// NewCounter returns a counter of a world, which counts from now on.
func NewCounter(w *world.World) *Counter {
	c := &Counter{world: w}

	w.AlarmRaised.Subscribe(func(world.AlarmRaisedEvent) { c.since.AlarmsRaised++ })
	w.AlarmAnswered.Subscribe(func(e world.AlarmAnsweredEvent) {
		c.since.AlarmsAnswered++
		if e.Cleared {
			c.since.AlarmsCleared++
		}
	})
	w.NpcWary.Subscribe(func(world.NpcWaryEvent) { c.since.NpcsWary++ })
	w.NpcAlerted.Subscribe(func(world.NpcAlertedEvent) { c.since.NpcsAlerted++ })
	w.InfectionStarted.Subscribe(func(world.InfectionStartedEvent) { c.since.InfectionsStarted++ })
	w.InfectionCompleted.Subscribe(func(world.InfectionCompletedEvent) { c.since.InfectionsCompleted++ })
	w.EntityPossessed.Subscribe(func(world.EntityPossessedEvent) { c.since.Switches++ })
	w.EntityDied.Subscribe(func(world.EntityDeathEvent) { c.since.Deaths++ })
	w.WallBreached.Subscribe(func(world.WallBreachedEvent) { c.since.Breaches++ })

	return c
}

// Take returns a sample of the world as it is now, with the counts since the last sample (or
// since the counter was made), and starts the counts again from zero.
func (c *Counter) Take() Sample {
	sample := c.since
	c.since = Sample{}

	sample.ClockMs = c.world.Clock()
	sample.Outcome = outcomeName(c.world.Outcome())

	hosts := c.world.Hosts()
	sample.Infected = hosts.Infected
	sample.Uninfected = hosts.Uninfected
	sample.Dead = hosts.Dead

	c.readSuspicion(&sample)

	for _, alarm := range c.world.Alarms() {
		if alarm.Raised {
			sample.AlarmsRaisedNow++
		}
	}

	return sample
}

// readSuspicion fills in what the npcs suspect, summed in the order of the collection.
func (c *Counter) readSuspicion(sample *Sample) {
	total := int64(0)

	for _, npc := range c.world.NpcCollection.Entities() {
		component, ok := c.world.SuspicionComponentManager.GetComponent(npc)
		if !ok {
			continue
		}

		points := world.Suspicion(c.world, npc)
		total += points
		sample.Npcs++
		sample.SuspicionMax = max(sample.SuspicionMax, points)

		if component.Wary {
			sample.Wary++
		}

		if component.Watching {
			sample.Watching++
		}
	}

	if sample.Npcs > 0 {
		sample.SuspicionMean = total / int64(sample.Npcs)
	}
}
