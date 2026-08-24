// Command eject-entr is a command-line gas ejector entrainment calculator.
//
// It reads a case file describing the primary nozzle, the secondary stream
// and the mixing chamber, then prints the entrainment ratio, the choking
// status and the mixed Mach number. The only supported subcommand is
// "ratio"; all solving logic lives in the internal packages.
package main

import (
	"fmt"
	"os"

	"eject-entr/internal/engine"
)

func main() {
	if len(os.Args) < 2 {
		usage(os.Stderr)
		os.Exit(2)
	}
	switch os.Args[1] {
	case "ratio":
		runRatio(os.Args[2:])
	case "version":
		fmt.Println("eject-entr 1.0.0")
	case "help", "-h", "--help":
		usage(os.Stdout)
	default:
		fmt.Fprintf(os.Stderr, "eject-entr: unknown command %q\n", os.Args[1])
		usage(os.Stderr)
		os.Exit(2)
	}
}

// runRatio evaluates one case file and prints the entrainment report.
func runRatio(args []string) {
	if len(args) != 1 {
		fmt.Fprintln(os.Stderr, "eject-entr: the ratio command requires exactly one case file")
		usage(os.Stderr)
		os.Exit(2)
	}
	c, err := engine.LoadFile(args[0])
	if err != nil {
		fmt.Fprintf(os.Stderr, "eject-entr: %v\n", err)
		os.Exit(1)
	}
	r, err := engine.Evaluate(c)
	if err != nil {
		fmt.Fprintf(os.Stderr, "eject-entr: %v\n", err)
		os.Exit(1)
	}
	fmt.Print(engine.Report(c, r))
}

func usage(w *os.File) {
	fmt.Fprintf(w, `eject-entr - gas ejector entrainment calculator

usage:
  eject-entr ratio <case.json>   evaluate one operating point
  eject-entr version             print the version
  eject-entr help                show this help

example:
  eject-entr ratio example/air-ejector.json

The case file must describe the primary nozzle geometry and stagnation
state, the secondary stream stagnation state, and the mixing chamber area.
`)
}
