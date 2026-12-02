// Command extract parses upstream Rust clap derive definitions from a
// main.rs file and emits a structured JSON representation of the full CLI
// tree — commands, aliases, flags, positionals, conflicts, requires.
//
// Usage:
//
//	go run ./hack/parity/extract/ --tag v0.1.10 path/to/main.rs
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
)

func main() {
	tag := flag.String("tag", "", "upstream tag name (e.g. v0.1.10)")
	flag.Parse()

	if flag.NArg() != 1 || *tag == "" {
		fmt.Fprintf(os.Stderr, "usage: extract --tag <tag> <path/to/main.rs>\n")
		os.Exit(2)
	}

	src, err := os.ReadFile(flag.Arg(0))
	if err != nil {
		fmt.Fprintf(os.Stderr, "extract: %v\n", err)
		os.Exit(1)
	}

	tree, problems := Parse(string(src), *tag)
	if len(problems) > 0 {
		for _, p := range problems {
			fmt.Fprintf(os.Stderr, "extract: problem: %s\n", p)
		}
		os.Exit(1)
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(tree); err != nil {
		fmt.Fprintf(os.Stderr, "extract: json encode: %v\n", err)
		os.Exit(1)
	}
}
