package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func printReport(r Report) {
	fmt.Printf("yoga flow | level %d | focus %s | total %s | %d poses | %d breaths | intensity %.1f/10\n",
		r.Level, r.Focus, FormatClock(r.TotalSec), len(r.Poses), r.Breaths, r.Intensity)
	for i, p := range r.Poses {
		fmt.Printf("%2d. %-18s %-9s hold %s\n", i+1, p.Key, p.Category, FormatClock(p.HoldSec))
	}
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: ara1716 <demo|plan <file.json>|grafico [out.svg]|serve|--version>")
		os.Exit(1)
	}
	switch args[0] {
	case "--version", "version":
		fmt.Println("ara1716 1.0.0")
	case "demo":
		printReport(Analyze(DemoInput()))
	case "plan":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1716 plan <file.json>")
			os.Exit(1)
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var in Input
		if err := json.Unmarshal(data, &in); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printReport(Analyze(in))
	case "grafico":
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(GraficoSVG()), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			fmt.Println("wrote", args[1])
		} else {
			fmt.Print(GraficoSVG())
		}
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "usage: ara1716 <demo|plan <file.json>|grafico [out.svg]|serve|--version>")
		os.Exit(1)
	}
}
