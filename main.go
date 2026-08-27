package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"eject-entr/internal/engine"
	"eject-entr/internal/server"
)

const version = "1.0.0"

const usageText = `eject-entr — gas ejector entrainment calculator

usage:
  eject-entr serve [-addr :8080]     start HTTP service (/health, /api/ratio, ...)
  eject-entr ratio <case.json>       evaluate one operating point
  eject-entr trends <case.json>      print primary/secondary/area trend lines
  eject-entr sweep <case.json>       sweep primary pressure over a factor range
  eject-entr version                 print the version
  eject-entr help                    show this help

example:
  eject-entr ratio example/air-ejector.json

HTTP API:
  POST /api/ratio    entrainment ratio and mixed Mach
  POST /api/trends   compare omega before/after a design change
  POST /api/sweep    sweep one design variable
  GET  /health       health check
`

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fail("missing subcommand, run eject-entr help")
	}
	switch args[0] {
	case "serve":
		runServe(args[1:])
	case "ratio":
		if len(args) < 2 {
			fail("ratio requires one case file")
		}
		runRatio(args[1])
	case "trends":
		if len(args) < 2 {
			fail("trends requires one case file")
		}
		runTrends(args[1])
	case "sweep":
		if len(args) < 2 {
			fail("sweep requires one case file")
		}
		runSweep(args[1])
	case "version", "-v", "--version":
		fmt.Printf("eject-entr %s\n", version)
	case "help", "-h", "--help":
		fmt.Print(usageText)
	default:
		fail("unknown command %q, run eject-entr help", args[0])
	}
}

func runServe(args []string) {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	addr := fs.String("addr", ":8080", "listen address")
	fs.Parse(args)
	log.Printf("eject-entr listening on %s", server.FormatAddr(*addr))
	if err := server.ListenAndServe(server.Config{Addr: *addr}); err != nil {
		log.Fatal(err)
	}
}

func runRatio(path string) {
	c, err := engine.LoadFile(path)
	if err != nil {
		fail("%v", err)
	}
	r, err := engine.Evaluate(c)
	if err != nil {
		fail("%v", err)
	}
	fmt.Print(engine.Report(c, r))
}

func runTrends(path string) {
	c, err := engine.LoadFile(path)
	if err != nil {
		fail("%v", err)
	}
	fmt.Println(engine.TableHeader())
	base, err := engine.Evaluate(c)
	if err != nil {
		fail("%v", err)
	}
	fmt.Println(engine.TableRow("base", base))
	for _, spec := range []struct {
		name string
		fn   func(engine.Case, float64) (engine.Trend, error)
		f    float64
	}{
		{"primary x1.10", engine.PrimaryPressureTrend, 1.10},
		{"secondary x0.90", engine.SecondaryPressureTrend, 0.90},
		{"area x1.20", engine.AreaRatioTrend, 1.20},
	} {
		trend, err := spec.fn(c, spec.f)
		if err != nil {
			fail("%s: %v", spec.name, err)
		}
		fmt.Println(engine.FormatTrend(trend))
	}
}

func runSweep(path string) {
	c, err := engine.LoadFile(path)
	if err != nil {
		fail("%v", err)
	}
	points, err := engine.Sweep(c, "primary_pressure", 0.9, 1.1, 11)
	if err != nil {
		fail("%v", err)
	}
	fmt.Printf("%-8s %12s %10s %8s\n", "factor", "omega", "M_mix", "choked")
	for _, p := range points {
		if p.Error != "" {
			fmt.Printf("%-8.3f ERROR: %s\n", p.Factor, p.Error)
			continue
		}
		fmt.Printf("%-8.3f %12.4f %10.3f %8v\n", p.Factor, p.EntrainmentRatio, p.MixMach, p.PrimaryChoked)
	}
}

func fail(format string, a ...any) {
	fmt.Fprintf(os.Stderr, "eject-entr: "+format+"\n", a...)
	os.Exit(1)
}
