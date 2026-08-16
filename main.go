package main

import (
	"fmt"
	"io"
	"os"
	"strconv"

	"oee-analyzer/internal/metrics"
	"oee-analyzer/internal/parse"
	"oee-analyzer/internal/report"
)

func usage(w io.Writer) {
	fmt.Fprintln(w, "usage:")
	fmt.Fprintln(w, "  oee-analyzer analyze --csv file.csv [--format text|json]")
	fmt.Fprintln(w, "  oee-analyzer calc --planned P --downtime D --cycle C --total T --good G [--format text|json]")
}

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

// run 是可测试的入口。
func run(args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	if len(args) < 1 {
		usage(stderr)
		return fmt.Errorf("missing command")
	}
	switch args[0] {
	case "analyze":
		return cmdAnalyze(args[1:], stdout, stderr)
	case "calc":
		return cmdCalc(args[1:], stdout, stderr)
	default:
		usage(stderr)
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func cmdAnalyze(args []string, stdout, stderr io.Writer) error {
	var csvPath, format string
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--csv":
			if i+1 < len(args) {
				csvPath = args[i+1]
				i++
			}
		case "--format":
			if i+1 < len(args) {
				format = args[i+1]
				i++
			}
		}
	}
	if csvPath == "" {
		usage(stderr)
		return fmt.Errorf("analyze requires --csv")
	}
	f, err := os.Open(csvPath)
	if err != nil {
		return fmt.Errorf("open csv: %w", err)
	}
	defer f.Close()
	recs, err := parse.ParseCSV(f)
	if err != nil {
		return err
	}
	rep := report.Build(recs)
	return emit(rep, format, stdout)
}

func cmdCalc(args []string, stdout, stderr io.Writer) error {
	var planned, downtime, cycle float64
	var format string
	have := map[string]*float64{
		"--planned":  &planned,
		"--downtime": &downtime,
		"--cycle":    &cycle,
	}
	var totalI, goodI int
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--planned", "--downtime", "--cycle":
			if i+1 < len(args) {
				v, err := strconv.ParseFloat(args[i+1], 64)
				if err != nil {
					return fmt.Errorf("invalid %s %q", args[i], args[i+1])
				}
				*have[args[i]] = v
				i++
			}
		case "--total":
			if i+1 < len(args) {
				n, err := strconv.Atoi(args[i+1])
				if err != nil {
					return fmt.Errorf("invalid --total %q", args[i+1])
				}
				totalI = n
				i++
			}
		case "--good":
			if i+1 < len(args) {
				n, err := strconv.Atoi(args[i+1])
				if err != nil {
					return fmt.Errorf("invalid --good %q", args[i+1])
				}
				goodI = n
				i++
			}
		case "--format":
			if i+1 < len(args) {
				format = args[i+1]
				i++
			}
		}
	}
	rec := metrics.Record{
		PlannedTime: planned,
		Downtime:    downtime,
		IdealCycle:  cycle,
		TotalCount:  totalI,
		GoodCount:   goodI,
	}
	rep := report.Build([]metrics.Record{rec})
	return emit(rep, format, stdout)
}

func emit(rep *report.Report, format string, stdout io.Writer) error {
	if format == "json" {
		return rep.RenderJSON(stdout)
	}
	rep.RenderText(stdout)
	return nil
}
