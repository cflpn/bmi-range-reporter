package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
)

const usageText = `bmi reports body mass index and its WHO weight category.

Metric:   bmi --kg 70 --cm 175
Imperial: bmi --lb 154 --in 69

Flags:`

// run parses arguments, writes a report and returns a process exit code.
// It is separated from main so tests can drive it without spawning a binary.
func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("bmi", flag.ContinueOnError)
	fs.SetOutput(stderr)
	kg := fs.Float64("kg", 0, "weight in kilograms")
	cm := fs.Float64("cm", 0, "height in centimetres")
	lb := fs.Float64("lb", 0, "weight in pounds")
	in := fs.Float64("in", 0, "height in inches")
	asJSON := fs.Bool("json", false, "emit a JSON object instead of a plain line")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	report, err := BuildReport(Input{
		Kilograms: *kg,
		Centims:   *cm,
		Pounds:    *lb,
		Inches:    *in,
	})
	if err != nil {
		fmt.Fprintf(stderr, "bmi: %v\n", err)
		return 1
	}

	if *asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(report); err != nil {
			fmt.Fprintf(stderr, "bmi: %v\n", err)
			return 1
		}
		return 0
	}

	fmt.Fprintf(stdout, "BMI %.1f (%s)\n", report.BMI, report.Category)
	return 0
}

func main() {
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, usageText)
		flag.PrintDefaults()
	}
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
