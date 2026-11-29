package spans

import "github.com/efritz/lunar-fever/internal/engine/core/telemetry"

type holder struct{ span telemetry.Span }

func work() bool { return true }

func ended() {
	span := telemetry.Start("update")
	work()
	span.End()
}

func deferred() bool {
	span := telemetry.StartFor(work)
	defer span.End()

	if work() {
		return true
	}

	return false
}

func deferredChain() bool {
	defer telemetry.Start("update").End()
	return work()
}

func deferredClosure() bool {
	span := telemetry.Start("update")
	defer func() { span.End() }()

	return work()
}

func endedOnBothPaths() bool {
	span := telemetry.Start("update")
	if work() {
		span.End()
		return true
	}

	span.End()
	return false
}

func nested() {
	outer := telemetry.Start("update")
	for i := 0; i < 3; i++ {
		inner := telemetry.Start("step")
		work()
		inner.End()
	}
	outer.End()
}

func escapes(h *holder) telemetry.Span {
	h.span = telemetry.Start("update")
	return telemetry.Start("render")
}

func dropped() {
	telemetry.Start("update")     // want `started and dropped`
	_ = telemetry.Start("update") // want `started and dropped`
}

func endedAtOnce() {
	telemetry.Start("update").End() // want `ended as soon as it is started`
}

func neverEnded() {
	span := telemetry.Start("update") // want `span span is never ended`
	_ = span
	work()
}

func earlyReturn() bool {
	span := telemetry.Start("update")
	if work() {
		return true // want `return leaves telemetry span span open`
	}

	span.End()
	return false
}

func closureLeaks() {
	run := func() {
		span := telemetry.Start("update") // want `span span is never ended`
		_ = span
	}
	run()
}

func closureReturnIsNotAnEarlyReturn() {
	span := telemetry.Start("update")
	run := func() bool {
		return work()
	}
	run()
	span.End()
}
