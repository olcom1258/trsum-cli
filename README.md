# trsum-cli

A small Go utility that reads newline-delimited request traces and
reports latency percentiles per route. It is meant for post-incident
reading: point it at a trace dump, get a table, see which route carries
the long tail.

## Quick start

```sh
go run . traces.jsonl --group route
```

```
route          count  p50    p90     p99     mean   max
/api/orders    4      61.50  142.30  188.90  78.20  188.90
/api/users     3      22.00  31.00   40.20   26.40  40.20
```

`--group status` buckets the same file by HTTP status code instead.

## Input format

One JSON object per line. Blank lines are skipped, and a malformed line
stops the run with its line number.

```
{"route":"/api/orders","status":200,"duration_ms":61.5}
{"route":"/api/orders","status":500,"duration_ms":188.9}
```

`duration_ms` must be zero or positive. A record without a route lands
in the `(unrouted)` bucket.

## How it works

Records are parsed into memory, bucketed by the chosen key, and each
bucket is sorted once. Percentiles use the nearest-rank method: the
p-th percentile is the value at rank `ceil(p/100 * n)`, with no
interpolation. Most latency dashboards report the same way, so the
numbers here agree with the graphs.

## Output

The default `--format table` writes aligned columns. `--format json`
emits the same statistics as an object keyed by bucket name:

```json
{
  "/api/orders": {
    "count": 4,
    "p50_ms": 61.5,
    "p90_ms": 142.3,
    "p99_ms": 188.9,
    "mean_ms": 78.2,
    "max_ms": 188.9
  }
}
```

## Project layout

- `main.go` handles flags, file loading and both writers
- `summarize.go` holds trace parsing, grouping and percentile math
- `summarize_test.go` covers the math and the parser with table tests

## Tests

```sh
go test ./...
```

The tables cover single samples, unsorted input, duplicates and empty
buckets, plus parser failures such as bad JSON and negative durations.

## Limits

The whole file is loaded before summarising, so very large dumps need
splitting first. There are no time windows: every trace in the file
belongs to one summary.
