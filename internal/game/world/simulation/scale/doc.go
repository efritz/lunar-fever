// Package scale builds a base and a crowd of any size for the headless update loop, so that
// what the update costs can be measured as the base and the crowd grow. The simulator's own
// scenarios are a handful of npcs on a map of a few rooms, and say nothing of that.
//
// A [Layout] is a grid of rooms joined by single doors, made from a number of rooms and
// nothing else. A [Workload] puts npcs on a world built over a layout, and keeps every one
// of them walking to a new place for as long as it is stepped, so that a run of any length
// does the same sort of work throughout. Both are deterministic for their arguments: the
// same rooms, npcs, and seed give the same map, the same walks, and the same [Workload.Digest]
// on one machine.
//
// Nothing here reads a clock. cmd/scale times the build and the steps, and prints the
// report.
package scale
