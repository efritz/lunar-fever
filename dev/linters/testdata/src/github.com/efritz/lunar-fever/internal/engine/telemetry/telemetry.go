// Package telemetry is a stub of the game's telemetry package.
package telemetry

type Span struct{}

func Start(name string) Span { return Span{} }

func StartFor(value any) Span { return Span{} }

func (s Span) End() {}
