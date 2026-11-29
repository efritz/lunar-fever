package state

// Tests may swap a package variable out for the length of a test.
func setLimit(n int) { limit = n }
