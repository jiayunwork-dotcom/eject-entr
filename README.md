# eject-entr

A command-line gas ejector entrainment calculator. Given the motive stream
stagnation state and nozzle geometry, the secondary stream stagnation
state, and the mixing chamber area, it prints the entrainment ratio, the
choking status of both streams, and the mixed-flow Mach number.

The tool models a single ejector operating point with a one-dimensional
constant-area mixing model. It is not a vacuum pump catalogue and it does
not model a pipe network; the isentropic nozzle is part of the ejector
balance, not a standalone area-Mach lookup.

## What it computes

- **Primary nozzle**: the motive stream expands isentropically into the
  mixing chamber. Choking is decided from the working pressure ratio
  p0p/p0s, the classic ejector definition. The discharge gives the motive
  mass flow m_p and the jet velocity v_p.
- **Secondary stream**: the entrained stream accelerates into the chamber
  through the annulus between the primary nozzle and the mixing duct. Its
  flow is driven by the primary jet momentum and is clipped at the
  isentropic capacity of the annulus.
- **Mixing**: linear momentum conservation closes the balance,
  m_p*v_p + m_s*v_s = (m_p + m_s)*v_mix, together with energy conservation
  and continuity through the constant-area outlet. The entrainment ratio
  is omega = m_s/m_p.

The behavioural rules of the model follow the standard ejector
characteristics:

- Raising the working pressure while the primary stream is un-choked
  raises the entrainment ratio.
- Once the primary stream chokes, omega is capped instead of growing
  without bound.
- Lowering the secondary pressure too far is limited by secondary choking,
  and the case is rejected as back-flow when the chamber pressure reaches
  the secondary stagnation pressure.
- Enlarging the area ratio raises the entrainment ratio until a limit is
  reached.

## Usage

```
go run . ratio example/air-ejector.json
```

The example is an air-on-air ejector with a 4 bar motive supply at 400 K
and a 1 atm, 300 K secondary stream; its entrainment ratio lands in the
common 0.2-2 band. The command prints the entrainment ratio, the choking
status and the mixed Mach number, together with the supporting mass flows
and pressures.

Other subcommands:

```
go run . version
go run . help
```

## Case file schema

A case file describes one operating point. Pressures are absolute, areas
are in square metres.

```json
{
  "fluid": "air",
  "primary": {
    "stagnation_pressure_pa": 400000,
    "stagnation_temperature_k": 400,
    "throat_area_m2": 0.0005
  },
  "secondary": {
    "stagnation_pressure_pa": 101325,
    "stagnation_temperature_k": 300
  },
  "mixer": {
    "area_m2": 0.0015
  }
}
```

The `fluid` field selects a built-in gas (air, helium, argon, nitrogen,
oxygen, methane, carbon dioxide, steam, hydrogen). Alternatively provide
`gamma` and `gas_constant` explicitly.

## Input validation

The solver rejects, with a clear error, any input that is not physically
meaningful:

- Working or secondary stagnation pressure at or below zero.
- Non-positive nozzle throat area, or an exit area below the throat.
- An area ratio at or below one (no annulus left for the secondary
  stream).
- A working pressure below the secondary pressure (no driving head).
- Back-flow, where the mixing chamber pressure reaches the secondary
  stagnation pressure.

## Build and test

```
go build ./...
go test ./...
```

The code is pure standard library, so no third-party modules are required.
