// Package nozzle models the primary (motive) stream of the gas ejector.
//
// The primary nozzle accelerates the motive gas from its stagnation state
// into the mixing chamber. The expansion is treated as isentropic: the
// discharge velocity and the mass flow follow from the pressure ratio
// between the stagnation state and the mixing chamber static pressure.
//
// When the pressure ratio reaches the critical value the nozzle chokes at
// the throat. From that point the mass flow depends only on the upstream
// stagnation state and the throat area, and the nozzle exit pressure stays
// at the critical value. The underexpanded pressure difference between the
// nozzle exit and the mixing chamber contributes a static-pressure term to
// the momentum balance evaluated by the mixer package.
//
// This package deliberately does not provide a standalone area-Mach lookup
// table. It computes one primary-stream state at a time, driven by a back
// pressure that the mixer resolves.
package nozzle
