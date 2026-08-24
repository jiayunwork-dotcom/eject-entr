package nozzle

import (
	"fmt"

	"eject-entr/internal/gas"
)

// Spec describes the primary nozzle geometry. The default configuration is a
// converging nozzle whose exit area equals the throat area; an optional
// diverging section can be supplied through ExitArea.
type Spec struct {
	// ThroatArea is the minimum flow area of the nozzle in m^2.
	ThroatArea float64
	// ExitArea is the nozzle outlet area in m^2. If zero, the nozzle is
	// treated as converging and ExitArea = ThroatArea.
	ExitArea float64
	// DischargeCoefficient accounts for viscous losses in the nozzle. It
	// is applied to the ideal mass flow and the exit momentum.
	DischargeCoefficient float64
}

// New returns a converging-nozzle spec with unit discharge coefficient.
func New(throatArea float64) Spec {
	return Spec{
		ThroatArea:           throatArea,
		ExitArea:             throatArea,
		DischargeCoefficient: 1.0,
	}
}

// WithExitArea returns a copy of the spec with an explicit exit area.
func (s Spec) WithExitArea(exitArea float64) Spec {
	s.ExitArea = exitArea
	return s
}

// WithDischargeCoefficient returns a copy with a friction loss factor.
func (s Spec) WithDischargeCoefficient(cd float64) Spec {
	s.DischargeCoefficient = cd
	return s
}

// Validate rejects geometry that cannot support a real stream. A throat
// area that is not strictly positive is rejected; an exit area smaller
// than the throat would not be a physical nozzle.
func (s Spec) Validate() error {
	if s.ThroatArea <= 0 {
		return &AreaError{Kind: "throat area", Value: s.ThroatArea}
	}
	if s.ExitArea < s.ThroatArea {
		return &AreaError{Kind: "exit area", Value: s.ExitArea}
	}
	if s.DischargeCoefficient <= 0 || s.DischargeCoefficient > 1.0 {
		return &AreaError{Kind: "discharge coefficient", Value: s.DischargeCoefficient}
	}
	return nil
}

// AreaRatio returns the nozzle exit-to-throat area ratio.
func (s Spec) AreaRatio() float64 {
	if s.ThroatArea <= 0 {
		return 0
	}
	return s.ExitArea / s.ThroatArea
}

// AreaError reports an invalid nozzle area.
type AreaError struct {
	Kind  string
	Value float64
}

func (e *AreaError) Error() string {
	return fmt.Sprintf("nozzle: %s must be positive, got %g", e.Kind, e.Value)
}

// Stagnation bundles the upstream state of the motive stream.
type Stagnation struct {
	Pressure float64 // absolute stagnation pressure, Pa
	Temp     float64 // stagnation temperature, K
}

// Validate rejects a stagnation state with no driving energy.
func (st Stagnation) Validate() error {
	if st.Pressure <= 0 {
		return fmt.Errorf("nozzle: stagnation pressure must be positive, got %g", st.Pressure)
	}
	if st.Temp <= 0 {
		return fmt.Errorf("nozzle: stagnation temperature must be positive, got %g", st.Temp)
	}
	return nil
}

// FlowState holds the fully resolved primary stream state for a given back
// pressure.
type FlowState struct {
	Spec        Spec
	Stagnation  Stagnation
	BackPressure float64

	Choked      bool
	ExitPressure float64 // p_e at the nozzle outlet
	ExitMach    float64
	ExitVelocity float64
	ExitTemp    float64
	MassFlow    float64 // kg/s
}

// Gas exposes the working fluid model. It is carried through the package
// as a field so callers do not need to thread it through every function.
type gasCarrier struct {
	g gas.Gas
}

func newCarrier(g gas.Gas) gasCarrier {
	return gasCarrier{g: g}
}
