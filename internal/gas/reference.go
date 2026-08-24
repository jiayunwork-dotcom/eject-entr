package gas

import "fmt"

// Reference describes a named gas whose properties are built in. The table
// is kept small on purpose: the solver itself is generic and only needs
// gamma and R.
type Reference struct {
	Name  string
	Gamma float64
	R     float64 // J/(kg*K)
}

// CommonGases lists the gases that the loader accepts by name.
var CommonGases = []Reference{
	{Name: "air", Gamma: 1.4, R: 287.0},
	{Name: "helium", Gamma: 1.667, R: 2077.1},
	{Name: "argon", Gamma: 1.667, R: 208.13},
	{Name: "nitrogen", Gamma: 1.4, R: 296.8},
	{Name: "oxygen", Gamma: 1.395, R: 259.8},
	{Name: "methane", Gamma: 1.32, R: 518.3},
	{Name: "carbon_dioxide", Gamma: 1.289, R: 188.9},
	{Name: "steam", Gamma: 1.33, R: 461.5},
	{Name: "hydrogen", Gamma: 1.41, R: 4124.0},
}

// Lookup finds a reference gas by exact name.
func Lookup(name string) (Reference, bool) {
	for _, r := range CommonGases {
		if r.Name == name {
			return r, true
		}
	}
	return Reference{}, false
}

// FromReference converts a table entry into a usable Gas value.
func FromReference(r Reference) Gas {
	return Gas{Name: r.Name, Gamma: r.Gamma, R: r.R}
}

// Names returns the list of built-in gas names for documentation.
func Names() []string {
	out := make([]string, 0, len(CommonGases))
	for _, r := range CommonGases {
		out = append(out, r.Name)
	}
	return out
}

// Describe prints a one-line summary of the gas properties.
func (g Gas) Describe() string {
	return fmt.Sprintf("%s: gamma=%.3f R=%.1f J/(kg*K)", g.Name, g.Gamma, g.R)
}
