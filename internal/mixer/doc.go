// Package mixer solves the momentum balance of a gas ejector mixing
// chamber.
//
// The primary (motive) jet and the secondary (entrained) stream meet in the
// mixing chamber. The two streams are assumed to be fully mixed at the end
// of a constant-area duct, and the solver finds the mixing chamber static
// pressure and the mixed velocity that simultaneously satisfy:
//
//   - isentropic discharge of the primary nozzle into the chamber,
//   - isentropic acceleration of the secondary stream into the chamber,
//   - linear momentum conservation across the chamber,
//   - energy conservation across the chamber,
//   - continuity across the constant-area outlet.
//
// The entrainment ratio omega = m_s/m_p is solved implicitly: the secondary
// mass flow follows from the momentum balance once the mixed velocity is
// known, and is clipped at the choking limit of the secondary inlet.
//
// The solver reports an error for back-flow, where the mixing chamber
// static pressure reaches the secondary stagnation pressure, and for
// physically impossible mixed states (negative static temperature).
package mixer
