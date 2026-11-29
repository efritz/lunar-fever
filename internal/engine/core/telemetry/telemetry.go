// Package telemetry measures where the time of a frame goes.
//
// Code brackets the work it wants measured in a span:
//
//	span := telemetry.Start("update")
//	... // work
//	span.End()
//
// Spans nest. A span started while another is open becomes its child, so the recorded
// spans form a tree whose paths read like frame/update/game/client.Gameplay/systems. Each
// node of the tree keeps how many times it ran, how long it took in total and at worst,
// the time not spent in child spans (self time), and its most recent durations for
// percentiles.
//
// Recording is off until Enable is called, and a span started while it is off costs one
// atomic load and does nothing else, so spans can stay in the hot paths permanently.
// Recording allocates only the first time a span of a given name is seen.
//
// Spans are not safe to interleave. They must be started and ended from the goroutine that
// runs the game loop, and must end in the opposite order they were started. Snapshot and
// Reset can be called from any goroutine.
package telemetry

import (
	"reflect"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// sampleCount is how many of a node's most recent durations are kept for percentiles.
const sampleCount = 1024

var (
	enabled atomic.Bool

	mu        sync.Mutex
	root      = newNode("", nil)
	current   = root
	since     = time.Now()
	baseline  runtimeCounters
	typeNames = map[reflect.Type]string{}
)

// Enable starts recording spans and begins a new window of measurements.
func Enable() {
	Reset()
	enabled.Store(true)
}

// Disable stops recording spans. What was recorded is kept until the next Reset.
func Disable() {
	enabled.Store(false)
}

// Enabled reports whether spans are being recorded.
func Enabled() bool {
	return enabled.Load()
}

// Reset discards what has been recorded and begins a new window of measurements. Spans that
// are open when it is called finish into the new window.
func Reset() {
	counters := readRuntimeCounters()

	mu.Lock()
	defer mu.Unlock()

	root.reset()
	since = time.Now()
	baseline = counters
}

// Span is a measurement in progress. The zero value does nothing.
type Span struct {
	node  *node
	start time.Time
}

// Start begins a span with the given name as a child of the innermost open span.
func Start(name string) Span {
	if !enabled.Load() {
		return Span{}
	}

	mu.Lock()
	node := enter(name)
	mu.Unlock()

	return Span{node: node, start: time.Now()}
}

// StartFor begins a span named for the type of the given value, such as game/client.Gameplay.
// It is how a manager of values behind an interface labels the time spent in each of them.
func StartFor(value any) Span {
	if !enabled.Load() {
		return Span{}
	}

	typ := reflect.TypeOf(value)

	mu.Lock()
	name, ok := typeNames[typ]
	if !ok {
		name = typeName(typ)
		typeNames[typ] = name
	}
	node := enter(name)
	mu.Unlock()

	return Span{node: node, start: time.Now()}
}

// End finishes the span.
func (s Span) End() {
	if s.node == nil {
		return
	}

	elapsed := time.Since(s.start)

	mu.Lock()
	s.node.record(elapsed)
	if s.node.parent != nil {
		s.node.parent.childNs += int64(elapsed)
	}
	current = s.node.parent
	mu.Unlock()
}

// typeName names a type by its package within this module, so that types with a common name
// such as System can be told apart: engine/core/ecs/entity.System, game/client.Gameplay.
func typeName(typ reflect.Type) string {
	for typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
	}

	if typ.PkgPath() == "" {
		return typ.String()
	}

	path := typ.PkgPath()
	if _, after, ok := strings.Cut(path, "/internal/"); ok {
		path = after
	}

	return path + "." + typ.Name()
}

// enter makes the child of the innermost open span with the given name the innermost span.
// The caller holds mu.
func enter(name string) *node {
	child, ok := current.children[name]
	if !ok {
		child = newNode(name, current)
		current.children[name] = child
	}

	current = child
	return child
}

type node struct {
	name     string
	parent   *node
	children map[string]*node

	calls   int64
	totalNs int64
	childNs int64 // time spent in child spans, which self time leaves out
	maxNs   int64
	samples []int64 // ring of the most recent durations
}

func newNode(name string, parent *node) *node {
	return &node{
		name:     name,
		parent:   parent,
		children: map[string]*node{},
		samples:  make([]int64, sampleCount),
	}
}

func (n *node) record(elapsed time.Duration) {
	ns := int64(elapsed)

	n.samples[n.calls%sampleCount] = ns
	n.calls++
	n.totalNs += ns
	if ns > n.maxNs {
		n.maxNs = ns
	}
}

func (n *node) reset() {
	n.calls, n.totalNs, n.childNs, n.maxNs = 0, 0, 0, 0
	for _, child := range n.children {
		child.reset()
	}
}

// percentiles returns the given quantiles (between 0 and 1) of the recent durations.
func (n *node) percentiles(quantiles ...float64) []int64 {
	recent := n.samples
	if n.calls < sampleCount {
		recent = n.samples[:n.calls]
	}

	sorted := append([]int64(nil), recent...)
	slices.Sort(sorted)

	values := make([]int64, len(quantiles))
	for i, q := range quantiles {
		if len(sorted) > 0 {
			values[i] = sorted[min(int(q*float64(len(sorted))), len(sorted)-1)]
		}
	}

	return values
}
