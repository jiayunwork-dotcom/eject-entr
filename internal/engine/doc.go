// Package engine wires the gas property model, the primary nozzle and the
// mixing chamber solver into a single evaluation entry point for a case
// file.
//
// A Case describes one ejector operating point: the motive stream stagnation
// state and nozzle geometry, the secondary stream stagnation state, and the
// mixing chamber area. Evaluate loads the case, validates every input, runs
// the mixer solver and returns a Result suitable for CLI reporting.
//
// The package also provides cross-rule helpers that re-evaluate a case
// while perturbing a single design variable. They are used by the tests to
// pin the behavioural rules of the ejector model: higher primary pressure
// (un-choked) raises the entrainment ratio, a too-low secondary pressure is
// limited by secondary choking, and a larger area ratio raises the
// entrainment ratio until a limit is reached.
package engine
