//go:build !race

package widgets

// raceBuild reports a test binary built with -race. Timing checks widen their
// budgets by it, since the race detector slows every memory access.
const raceBuild = false
