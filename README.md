# eject-entr

Gas ejector entrainment calculator with CLI subcommands and an HTTP JSON API.
Given the motive stream stagnation state and nozzle geometry, the secondary
stream stagnation state, and the mixing chamber area, it computes the
entrainment ratio, the choking status of both streams, and the mixed-flow
Mach number.

The tool models a single ejector operating point with a one-dimensional
constant-area mixing model. It is not a vacuum pump catalogue and it does
not model a pipe network; the isentropic nozzle is part of the ejector
balance, not a standalone area-Mach lookup.

## What it computes

- **Primary nozzle**: the motive stream expands isentropically into the
  mixing chamber. Choking is decided from the working pressure ratio
  p0p/p0s. The discharge gives the motive mass flow m_p and the jet velocity v_p.
- **Secondary stream**: the entrained stream accelerates into the chamber
  through the annulus between the primary nozzle and the mixing duct.
- **Mixing**: linear momentum conservation closes the balance together with
  energy conservation and continuity through the constant-area outlet.
  The entrainment ratio is omega = m_s/m_p.

Behavioural rules:

- Raising the working pressure while the primary stream is un-choked raises omega.
- Once the primary stream chokes, omega is capped instead of growing without bound.
- Lowering the secondary pressure too far is limited by secondary choking.
- Enlarging the area ratio raises omega until a limit is reached.

## Usage

CLI:

```
go run . ratio example/air-ejector.json
go run . trends example/air-ejector.json
go run . sweep example/air-ejector.json
go run . serve -addr :8080
go run . version
go run . help
```

HTTP API (after `serve`):

```
GET  /health
POST /api/ratio
POST /api/trends
POST /api/sweep
```

The example is an air-on-air ejector with a 4 bar motive supply at 400 K
and a 1 atm, 300 K secondary stream; its entrainment ratio lands in the
common 0.2-2 band.

## Case file schema

Pressures are absolute, areas are in square metres.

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

The solver rejects non-physical inputs with a clear error:

- Working or secondary stagnation pressure at or below zero.
- Non-positive nozzle throat area, or an exit area below the throat.
- An area ratio at or below one.
- A working pressure below the secondary pressure.
- Back-flow, where the mixing chamber pressure reaches the secondary
  stagnation pressure.

## Snapshot files

Case and result snapshots can be written through `internal/snapshot` for
offline round-trip. Versioned JSON files store the case definition and the
computed entrainment ratio, Mach number, and convergence metadata.

## Build and test

```
export GOTOOLCHAIN=local CGO_ENABLED=0
go build ./...
go test ./...
```

The code is pure standard library, so no third-party modules are required.
