// Package state is outside the gameplay packages, which are the only ones held to the rule.
package state

var enabled bool

func enable() { enabled = true }
