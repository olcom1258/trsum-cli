package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"text/tabwriter"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "trsum:", err)
		os.Exit(1)
	}
}

// run parses flags, loads the trace file and writes the summary.
func run(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("trsum", flag.ContinueOnError)
	fs.SetOutput(stderr)
	group := fs.String("group", "route", "grouping key: route or status")
	format := fs.String("format", "table", "output format: table or json")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: trsum <traces.jsonl> [--group route|status] [--format table|json]")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *group != "route" && *group != "status" {
		return fmt.Errorf("unknown group %q: want route or status", *group)
	}
	if *format != "table" && *format != "json" {
		return fmt.Errorf("unknown format %q: want table or json", *format)
	}
	if fs.NArg() != 1 {
		fs.Usage()
		return fmt.Errorf("expected exactly one traces file")
	}
	path := fs.Arg(0)
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	traces, err := ParseTraces(file)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	stats := Summarize(traces, *group)
	if len(stats) == 0 {
		return fmt.Errorf("%s: no traces found", path)
	}
	if *format == "json" {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(stats)
	}
	return writeTable(stdout, stats, *group)
}

// writeTable prints one aligned row per bucket, sorted by bucket name.
func writeTable(w io.Writer, stats map[string]Stats, group string) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintf(tw, "%s\tcount\tp50\tp90\tp99\tmean\tmax\n", group)
	for _, key := range SortedKeys(stats) {
		s := stats[key]
		fmt.Fprintf(tw, "%s\t%d\t%.2f\t%.2f\t%.2f\t%.2f\t%.2f\n",
			key, s.Count, s.P50, s.P90, s.P99, s.Mean, s.Max)
	}
	return tw.Flush()
}
