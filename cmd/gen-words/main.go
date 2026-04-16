// gen-words reads a word list from a text file (one word per line) and writes
// a Go source file containing the word array for the etak package.
//
// Usage:
//
//	go run ./cmd/gen-words/main.go [--unexported] <words.txt> > words.go
//
// Flags:
//
//	--unexported   write `var words` (lowercase) instead of `var Words`
//	               used for the So module in c/so/words.go
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	unexported := false
	args := os.Args[1:]
	var filtered []string
	for _, a := range args {
		if a == "--unexported" {
			unexported = true
		} else {
			filtered = append(filtered, a)
		}
	}

	if len(filtered) != 1 {
		fmt.Fprintln(os.Stderr, "usage: gen-words [--unexported] <words.txt>")
		os.Exit(1)
	}

	f, err := os.Open(filtered[0])
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	defer f.Close()

	var words []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		words = append(words, line)
	}
	if err := sc.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "scan error: %v\n", err)
		os.Exit(1)
	}
	if len(words) != 3000 {
		fmt.Fprintf(os.Stderr, "error: expected 3000 words, got %d\n", len(words))
		os.Exit(1)
	}

	varName := "Words"
	comment := "// Words is the dictionary used for encoding and decoding."
	if unexported {
		varName = "words"
		comment = "// words is the dictionary used for encoding and decoding."
	}

	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()

	fmt.Fprintln(w, "package etak")
	fmt.Fprintln(w)
	fmt.Fprintln(w, comment)
	fmt.Fprintln(w, "// Position in this array is the word's index in the base-3000 encoding.")
	fmt.Fprintln(w, "// Order is fixed — do not reorder. Generated from etak-words/words.txt.")
	fmt.Fprintf(w, "var %s = [DictSize]string{\n", varName)
	for _, word := range words {
		fmt.Fprintf(w, "\t%q,\n", word)
	}
	fmt.Fprintln(w, "}")
}
