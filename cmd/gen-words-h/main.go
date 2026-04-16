// gen-words-h reads a word list from a text file (one word per line) and writes
// etak_words.h — the C word array header for the etak embedded library.
//
// Usage:
//
//	go run ./cmd/gen-words-h/main.go <words.txt> > c/etak_words.h
//
// The output file must be committed to the etak-c submodule so consumers
// of the C library do not need Go tooling installed.
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: gen-words-h <words.txt>")
		os.Exit(1)
	}

	f, err := os.Open(os.Args[1])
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

	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()

	fmt.Fprintln(w, "// etak_words.h — auto-generated from etak-words/words.txt, do not edit.")
	fmt.Fprintln(w, "// Regenerate: go run ./cmd/gen-words-h/main.go words/words.txt > c/etak_words.h")
	fmt.Fprintln(w, "//")
	fmt.Fprintln(w, "// Word order matches words.go exactly — required for correct encoding.")
	fmt.Fprintln(w, "#pragma once")
	fmt.Fprintln(w, "#include <stdint.h>")
	fmt.Fprintln(w, "#include <stddef.h>")
	fmt.Fprintln(w)
	fmt.Fprintf(w, "#define ETAK_DICT_SIZE %d\n", len(words))
	fmt.Fprintln(w)
	fmt.Fprintln(w, "// W4W_RODATA: on Arduino/AVR define as PROGMEM to place in flash.")
	fmt.Fprintln(w, "// On ESP32 (ESP-IDF) const data is in rodata by default.")
	fmt.Fprintln(w, "#ifndef ETAK_RODATA")
	fmt.Fprintln(w, "#  if defined(ARDUINO_ARCH_AVR)")
	fmt.Fprintln(w, "#    include <avr/pgmspace.h>")
	fmt.Fprintln(w, "#    define ETAK_RODATA PROGMEM")
	fmt.Fprintln(w, "#  else")
	fmt.Fprintln(w, "#    define ETAK_RODATA")
	fmt.Fprintln(w, "#  endif")
	fmt.Fprintln(w, "#endif")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "// etak_words[i] is the dictionary word at index i (0-based, stable).")
	fmt.Fprintln(w, "static const char * const ETAK_RODATA etak_words[ETAK_DICT_SIZE] = {")
	for i, word := range words {
		if i < len(words)-1 {
			fmt.Fprintf(w, "    %q,\n", word)
		} else {
			fmt.Fprintf(w, "    %q\n", word)
		}
	}
	fmt.Fprintln(w, "};")
}
