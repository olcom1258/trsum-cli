package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// Trace is one request record read from a JSONL file.
type Trace struct {
	Route      string  `json:"route"`
	Status     int     `json:"status"`
	DurationMS float64 `json:"duration_ms"`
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
