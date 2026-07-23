package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "usage: trsum <traces.jsonl> [--group route|status]")
	os.Exit(2)
}
