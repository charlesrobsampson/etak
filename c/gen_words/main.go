//go:build ignore

// gen_words emits etak_words.h — the C word list header — from words.go.
// The word order in the output MUST match words.go exactly, since encoding
// indices are positions in that array.
//
// Usage (from the repository root):
//
//	go run ./c/gen_words/main.go > c/etak_words.h
//
// Or to specify an explicit path to words.go:
//
//	go run ./c/gen_words/main.go path/to/words.go > c/etak_words.h
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	path := "words.go"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}

	f, err := os.Open(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: cannot open %s: %v\n", path, err)
		os.Exit(1)
	}
	defer f.Close()

	// Extract quoted string literals from the word array.
	var words []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if !strings.HasPrefix(line, `"`) {
			continue
		}
		// Strip trailing comma and surrounding quotes.
		word := strings.TrimSuffix(line, ",")
		word = strings.TrimPrefix(word, `"`)
		word = strings.TrimSuffix(word, `"`)
		if word == "" || strings.ContainsAny(word, " \t/\\") {
			continue
		}
		words = append(words, word)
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

	fmt.Fprintln(w, "// etak_words.h — auto-generated from words.go, do not edit.")
	fmt.Fprintln(w, "// Regenerate: go run ./c/gen_words/main.go > c/etak_words.h")
	fmt.Fprintln(w, "//")
	fmt.Fprintln(w, "// Word order matches words.go exactly — required for correct encoding.")
	fmt.Fprintln(w, "#pragma once")
	fmt.Fprintln(w, "#include <stdint.h>")
	fmt.Fprintln(w, "#include <stddef.h>")
	fmt.Fprintln(w)
	fmt.Fprintf(w, "#define ETAK_DICT_SIZE %d\n", len(words))
	fmt.Fprintln(w)
	fmt.Fprintln(w, "// ETAK_RODATA: on Arduino/AVR define as PROGMEM to keep word list in flash.")
	fmt.Fprintln(w, "// On ESP32 (ESP-IDF) const data is already in rodata — no attribute needed.")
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
	fmt.Fprintf(w, "static const char * const ETAK_RODATA etak_words[ETAK_DICT_SIZE] = {\n")
	for i, word := range words {
		if i < len(words)-1 {
			fmt.Fprintf(w, "    \"%s\",\n", word)
		} else {
			fmt.Fprintf(w, "    \"%s\"\n", word)
		}
	}
	fmt.Fprintln(w, "};")
}
