package debug

// runStats says what play stats are doing, and with flush, sends what they hold first.
func runStats(c *commandContext, args []string) string {
	if len(args) > 1 || (len(args) == 1 && args[0] != "flush") {
		return "stats takes nothing or flush"
	}

	if c.Stats == nil {
		return "this game keeps no play stats"
	}

	if len(args) == 1 {
		c.Stats.Flush()
	}

	return c.Stats.Describe()
}
