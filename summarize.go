package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"
)

// Trace is one request record read from a JSONL file.
type Trace struct {
	Route      string  `json:"route"`
	Status     int     `json:"status"`
	DurationMS float64 `json:"duration_ms"`
}

// Stats aggregates the latency distribution for a single group.
type Stats struct {
	Count int     `json:"count"`
	P50   float64 `json:"p50_ms"`
	P90   float64 `json:"p90_ms"`
	P99   float64 `json:"p99_ms"`
	Mean  float64 `json:"mean_ms"`
	Max   float64 `json:"max_ms"`
}

// ParseTraces decodes newline-delimited JSON records from r.
// Blank lines are ignored so hand-edited files stay usable.
func ParseTraces(r io.Reader) ([]Trace, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	var traces []Trace
	line := 0
	for scanner.Scan() {
		line++
		raw := strings.TrimSpace(scanner.Text())
		if raw == "" {
			continue
		}
		var t Trace
		if err := json.Unmarshal([]byte(raw), &t); err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		if t.DurationMS < 0 {
			return nil, fmt.Errorf("line %d: negative duration", line)
		}
		traces = append(traces, t)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read traces: %w", err)
	}
	return traces, nil
}

// GroupKey returns the value used to bucket a trace.
func GroupKey(t Trace, group string) string {
	if group == "status" {
		return strconv.Itoa(t.Status)
	}
	if t.Route == "" {
		return "(unrouted)"
	}
	return t.Route
}

// Summarize buckets traces and computes latency statistics per bucket.
func Summarize(traces []Trace, group string) map[string]Stats {
	buckets := make(map[string][]float64)
	for _, t := range traces {
		key := GroupKey(t, group)
		buckets[key] = append(buckets[key], t.DurationMS)
	}
	out := make(map[string]Stats, len(buckets))
	for key, vals := range buckets {
		out[key] = ComputeStats(vals)
	}
	return out
}

// ComputeStats returns percentiles for an unsorted slice of durations.
// The input slice is never modified.
func ComputeStats(vals []float64) Stats {
	stats := Stats{}
	if len(vals) == 0 {
		return stats
	}
	sorted := append([]float64(nil), vals...)
	sort.Float64s(sorted)
	stats.Count = len(sorted)
	stats.P50 = percentile(sorted, 50)
	stats.P90 = percentile(sorted, 90)
	stats.P99 = percentile(sorted, 99)
	stats.Max = sorted[len(sorted)-1]
	sum := 0.0
	for _, v := range sorted {
		sum += v
	}
	stats.Mean = math.Round(sum/float64(len(sorted))*100) / 100
	return stats
}

// percentile uses the nearest-rank method, which needs no interpolation
// and matches what most latency dashboards report.
func percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	rank := int(math.Ceil(p/100*float64(len(sorted)))) - 1
	if rank < 0 {
		rank = 0
	}
	if rank >= len(sorted) {
		rank = len(sorted) - 1
	}
	return math.Round(sorted[rank]*100) / 100
}

// SortedKeys returns the bucket names in stable order for printing.
func SortedKeys(m map[string]Stats) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
