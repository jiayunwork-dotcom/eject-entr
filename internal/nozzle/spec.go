package nozzle

import (
	"fmt"

	"eject-entr/internal/gas"
)

type Spec struct {
	ThroatArea           float64
	ExitArea             float64
	DischargeCoefficient float64
}

func New(throatArea float64) Spec {
	return Spec{
		ThroatArea:           throatArea,
		ExitArea:             throatArea,
		DischargeCoefficient: 1.0,
	}
}

func (s Spec) WithExitArea(exitArea float64) Spec {
	s.ExitArea = exitArea
	return s
}

func (s Spec) WithDischargeCoefficient(cd float64) Spec {
	s.DischargeCoefficient = cd
	return s
}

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

func (s Spec) AreaRatio() float64 {
	if s.ThroatArea <= 0 {
		return 0
	}
	return s.ExitArea / s.ThroatArea
}

type AreaError struct {
	Kind  string
	Value float64
}

func (e *AreaError) Error() string {
	return fmt.Sprintf("nozzle: %s must be positive, got %g", e.Kind, e.Value)
}

type Stagnation struct {
	Pressure float64
	Temp     float64
}

func (st Stagnation) Validate() error {
	if st.Pressure <= 0 {
		return fmt.Errorf("nozzle: stagnation pressure must be positive, got %g", st.Pressure)
	}
	if st.Temp <= 0 {
		return fmt.Errorf("nozzle: stagnation temperature must be positive, got %g", st.Temp)
	}
	return nil
}

type FlowState struct {
	Spec         Spec
	Stagnation   Stagnation
	BackPressure float64

	Choked       bool
	ExitPressure float64
	ExitMach     float64
	ExitVelocity float64
	ExitTemp     float64
	MassFlow     float64
}

type gasCarrier struct {
	g gas.Gas
}

func newCarrier(g gas.Gas) gasCarrier {
	return gasCarrier{g: g}
}
