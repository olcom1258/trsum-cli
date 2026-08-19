package main

import (
	"strings"
	"testing"
)

func TestComputeStats(t *testing.T) {
	tests := []struct {
		name      string
		in        []float64
		wantCount int
		wantP50   float64
		wantP90   float64
		wantP99   float64
		wantMean  float64
		wantMax   float64
	}{
		{"single sample", []float64{12}, 1, 12, 12, 12, 12, 12},
		{"ten samples", []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, 10, 5, 9, 10, 5.5, 10},
		{"unsorted input", []float64{40, 10, 30, 20}, 4, 20, 40, 40, 25, 40},
		{"duplicates", []float64{7, 7, 7, 7}, 4, 7, 7, 7, 7, 7},
		{"empty bucket", nil, 0, 0, 0, 0, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ComputeStats(tt.in)
			if got.Count != tt.wantCount {
				t.Fatalf("count = %d, want %d", got.Count, tt.wantCount)
			}
			if got.P50 != tt.wantP50 || got.P90 != tt.wantP90 || got.P99 != tt.wantP99 {
				t.Fatalf("percentiles = %v/%v/%v, want %v/%v/%v",
					got.P50, got.P90, got.P99, tt.wantP50, tt.wantP90, tt.wantP99)
			}
			if got.Mean != tt.wantMean || got.Max != tt.wantMax {
				t.Fatalf("mean/max = %v/%v, want %v/%v", got.Mean, got.Max, tt.wantMean, tt.wantMax)
			}
		})
	}
}

func TestComputeStatsDoesNotMutateInput(t *testing.T) {
	in := []float64{9, 1, 5}
	ComputeStats(in)
	if in[0] != 9 || in[1] != 1 || in[2] != 5 {
		t.Fatalf("input reordered: %v", in)
	}
}

func TestGroupKey(t *testing.T) {
	tests := []struct {
		name  string
		trace Trace
		group string
		want  string
	}{
		{"route key", Trace{Route: "/api/users"}, "route", "/api/users"},
		{"missing route", Trace{Status: 200}, "route", "(unrouted)"},
		{"status key", Trace{Status: 503}, "status", "503"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GroupKey(tt.trace, tt.group); got != tt.want {
				t.Fatalf("GroupKey = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseTraces(t *testing.T) {
	input := `{"route":"/a","status":200,"duration_ms":12.5}

{"route":"/b","status":500,"duration_ms":8}
`
	traces, err := ParseTraces(strings.NewReader(input))
	if err != nil {
		t.Fatalf("ParseTraces: %v", err)
	}
	if len(traces) != 2 {
		t.Fatalf("traces = %d, want 2", len(traces))
	}
	if traces[1].Route != "/b" || traces[1].Status != 500 {
		t.Fatalf("second trace = %+v", traces[1])
	}
}

func TestParseTracesErrors(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		wantSub string
	}{
		{"bad json", "{\"route\":\"/a\"}\nnot-json\n", "line 2"},
		{"negative duration", `{"route":"/a","duration_ms":-1}`, "negative duration"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseTraces(strings.NewReader(tt.in))
			if err == nil {
				t.Fatal("expected an error")
			}
			if !strings.Contains(err.Error(), tt.wantSub) {
				t.Fatalf("error = %q, want substring %q", err, tt.wantSub)
			}
		})
	}
}

func TestSummarize(t *testing.T) {
	traces := []Trace{
		{Route: "/a", Status: 200, DurationMS: 10},
		{Route: "/a", Status: 500, DurationMS: 30},
		{Route: "/b", Status: 200, DurationMS: 20},
	}
	byRoute := Summarize(traces, "route")
	if len(byRoute) != 2 {
		t.Fatalf("route buckets = %d, want 2", len(byRoute))
	}
	if got := byRoute["/a"]; got.Count != 2 || got.Max != 30 {
		t.Fatalf("route /a = %+v", got)
	}
	byStatus := Summarize(traces, "status")
	if got := byStatus["200"]; got.Count != 2 || got.P50 != 10 {
		t.Fatalf("status 200 = %+v", got)
	}
}
