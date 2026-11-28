package datastructures

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSet(t *testing.T) {
	s := Set[string]{}
	s["a"] = struct{}{}
	s["b"] = struct{}{}
	s["a"] = struct{}{}

	assert.Len(t, s, 2)
	_, ok := s["a"]
	assert.True(t, ok)
	_, ok = s["c"]
	assert.False(t, ok)

	delete(s, "a")
	_, ok = s["a"]
	assert.False(t, ok)
	assert.Len(t, s, 1)
}
