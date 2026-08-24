// Package gas provides thermodynamic properties and isentropic flow
// relations for compressible gas calculations.
//
// The package is used by the ejector solver to evaluate primary nozzle
// discharge, secondary stream acceleration, choking limits and mixed flow
// states. It intentionally stays at the level of scalar isentropic
// relations: pressure, temperature, density and Mach number of a perfect
// gas moving through a streamtube of changing area.
//
// All functions are pure: they take primitive values and return results,
// with no hidden state. Errors are returned for inputs that are not
// physically meaningful, such as zero stagnation pressure or a ratio of
// specific heats outside the range expected for real gases.
package gas
