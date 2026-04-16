// Package etak encodes geographic coordinates as memorable 4-word addresses.
//
// Named after the Micronesian navigational concept where the navigator is the
// fixed point and the world is described relative to them.
//
// Basic usage:
//
//	addr, err := etak.Encode(40.7128, -74.0060)
//	lat, lon, err := etak.Decode(addr)
//
// Fuzzy search (tolerates wrong order and phonetically similar words):
//
//	results, err := etak.FuzzySearch("slm.anoy.brim.polr", math.NaN(), math.NaN(), 5)
//
// With a coarse location hint (~1-2 decimal places is enough):
//
//	results, err := etak.FuzzySearch("slm.anoy.brim.polr", 40.7, -74.0, 5)
//
// Format conversions:
//
//	code, err := etak.AddressToPlusCode(addr)
//	utm,  err := etak.AddressToUTM(addr)
//
// The package has no external dependencies and works fully offline.
//
// # Code generation
//
// Several files in this package are generated. Do not edit them directly.
// Regenerate with:
//
//	task generate          # requires Taskfile (https://taskfile.dev)
//
// or individually:
//
//	go run ./cmd/gen-words/main.go words/words.txt > words.go
//	go run ./cmd/gen-words/main.go --unexported words/words.txt > c/so/words.go
//	go run ./cmd/gen-words-h/main.go words/words.txt > c/etak_words.h
//	so translate ./c/so/                                         # requires Solod
//
//go:generate go run ./cmd/gen-words/main.go words/words.txt
//go:generate go run ./cmd/gen-words/main.go --unexported words/words.txt
//go:generate go run ./cmd/gen-words-h/main.go words/words.txt
package etak

import "math"

// AddressFromLatLon encodes coordinates into a 4-word address.
// Convenience wrapper around Encode.
func AddressFromLatLon(lat, lon float64) (string, error) {
	return Encode(lat, lon)
}

// LatLonFromAddress decodes a 4-word address back to coordinates.
// Convenience wrapper around Decode.
func LatLonFromAddress(addr string) (float64, float64, error) {
	return Decode(addr)
}

// NaN is a convenience for callers passing no location hint to FuzzySearch.
var NaN = math.NaN()
