//go:build tinygo

// Package main is the TinyGo WASM entry point for etak.
//
// This file is compiled exclusively by TinyGo (the build tag above prevents
// the standard Go toolchain from touching it). It exposes every public etak
// operation as a WASM export using a simple, portable calling convention:
//
//   - Numeric primitives (float64, int32) cross the boundary directly.
//   - Strings and structured results travel as JSON through shared linear
//     memory.  The host (JS / Dart) writes an input JSON string into the
//     WASM memory via the allocate/deallocate helpers below, calls the
//     exported function, then reads the JSON result string back.
//
// Memory helpers exported to the host:
//
//	allocate(size int32) *byte   – ask the WASM module for `size` bytes;
//	                               the host writes the input string there.
//	deallocate(ptr *byte)        – release memory the host previously
//	                               allocated or that was returned by an
//	                               export.
//
// Every exported function that takes or returns a string uses *byte pointers
// into linear memory together with a companion length value.  The pattern is:
//
//	ptr, length := someExport(inputPtr, inputLen)   // result lives in WASM memory
//	str         := memory[ptr : ptr+length]         // host reads the JSON
//	deallocate(ptr)                                 // host frees the result
//
// JSON envelope for all responses:
//
//	{ "result": <value-or-null>, "error": "<message-or-null>" }
//
// Build:
//
//	tinygo build -target wasm -opt=2 -no-debug -o wasm/etak.wasm ./wasm/
package main

import (
	"encoding/json"
	"math"
	"unsafe"

	"github.com/charlesrobsampson/etak"
)

// ---------------------------------------------------------------------------
// Memory helpers – required by the host to exchange strings with WASM.
// ---------------------------------------------------------------------------

// allocate reserves n bytes of heap memory and returns a pointer to it.
// The host uses this to write an input string before calling an exported fn.
//
//export allocate
func allocate(size int32) *byte {
	buf := make([]byte, size)
	return &buf[0]
}

// deallocate is a no-op in TinyGo's GC model but must be exported so that
// host-side code written against a manual-memory variant still compiles.
// The GC will collect the underlying slice when it is no longer referenced.
//
//export deallocate
func deallocate(_ *byte) {}

// ---------------------------------------------------------------------------
// Internal helpers
// ---------------------------------------------------------------------------

// ptrToString converts a WASM linear-memory pointer+length pair into a Go
// string without copying (the string shares the underlying WASM memory).
func ptrToString(ptr *byte, length int32) string {
	return unsafe.String(ptr, length)
}

// stringToPtr copies s into a freshly allocated WASM heap buffer and returns
// the pointer and byte length.  The host is responsible for calling
// deallocate on the returned pointer when it is done reading.
func stringToPtr(s string) (*byte, int32) {
	b := []byte(s)
	if len(b) == 0 {
		// Return a non-null pointer to a zero-byte buffer so the host can
		// always dereference safely.
		b = []byte{0}
	}
	return &b[0], int32(len(s))
}

// respond marshals v (or errMsg if non-empty) into the standard JSON envelope
// and returns a pointer + length suitable for returning to the host.
func respond(v any, errMsg string) (*byte, int32) {
	type envelope struct {
		Result any    `json:"result"`
		Error  string `json:"error,omitempty"`
	}
	env := envelope{Result: v, Error: errMsg}
	b, err := json.Marshal(env)
	if err != nil {
		b = []byte(`{"result":null,"error":"json marshal failed"}`)
	}
	return &b[0], int32(len(b))
}

// respondError is a convenience wrapper for pure-error responses.
func respondError(err error) (*byte, int32) {
	return respond(nil, err.Error())
}

// ---------------------------------------------------------------------------
// Core encode / decode
// ---------------------------------------------------------------------------

// encode converts a latitude and longitude to a 4-word etak address.
//
// Returns JSON: { "result": "word.word.word.word", "error": null }
//
//export encode
func encode(lat, lon float64) (*byte, int32) {
	addr, err := etak.Encode(lat, lon)
	if err != nil {
		return respondError(err)
	}
	return respond(addr, "")
}

// decode converts any supported location format to a canonical etak address
// plus lat/lon, Plus Code, UTM, and a Google Maps URL.
//
// Input JSON: { "location": "<etak | pluscode | utm | lat,lon>" }
//
// Returns JSON:
//
//	{
//	  "result": {
//	    "address":  "word.word.word.word",
//	    "lat":      40.7128,
//	    "lon":     -74.006,
//	    "plusCode": "87G7PX7V+4J",
//	    "utm":      "18N 583959E 4507351N",
//	    "mapsURL":  "https://maps.google.com/?q=40.7128,-74.006"
//	  },
//	  "error": null
//	}
//
//export decode
func decode(ptr *byte, length int32) (*byte, int32) {
	var req struct {
		Location string `json:"location"`
	}
	if err := json.Unmarshal([]byte(ptrToString(ptr, length)), &req); err != nil {
		return respondError(err)
	}

	lat, lon, err := etak.Decode(req.Location)
	if err != nil {
		return respondError(err)
	}

	addr, err := etak.Encode(lat, lon)
	if err != nil {
		return respondError(err)
	}

	plusCode, err := etak.AddressToPlusCode(addr)
	if err != nil {
		plusCode = ""
	}

	utm, err := etak.AddressToUTM(addr)
	if err != nil {
		utm = etak.UTMCoord{}
	}

	type decodeResult struct {
		Address  string        `json:"address"`
		Lat      float64       `json:"lat"`
		Lon      float64       `json:"lon"`
		PlusCode string        `json:"plusCode"`
		UTM      etak.UTMCoord `json:"utm"`
		MapsURL  string        `json:"mapsURL"`
	}

	result := decodeResult{
		Address:  addr,
		Lat:      lat,
		Lon:      lon,
		PlusCode: plusCode,
		UTM:      utm,
		MapsURL:  mapsURL(lat, lon),
	}
	return respond(result, "")
}

// ---------------------------------------------------------------------------
// Fuzzy search
// ---------------------------------------------------------------------------

// fuzzySearch returns up to maxResults candidate locations for a possibly
// garbled 4-word address.
//
// Input JSON:
//
//	{
//	  "address":    "slm.anoy.brim.polr",
//	  "hintLat":    40.7,           // optional – omit or use null to disable
//	  "hintLon":   -74.0,           // optional – omit or use null to disable
//	  "maxResults": 5               // optional – defaults to 5
//	}
//
// Returns JSON:
//
//	{
//	  "result": [
//	    { "address": "slam.annoy.brim.polar", "lat": 40.71, "lon": -74.01, "score": 0.0 },
//	    ...
//	  ],
//	  "error": null
//	}
//
//export fuzzySearch
func fuzzySearch(ptr *byte, length int32) (*byte, int32) {
	var req struct {
		Address    string   `json:"address"`
		HintLat    *float64 `json:"hintLat"`
		HintLon    *float64 `json:"hintLon"`
		MaxResults int      `json:"maxResults"`
	}
	if err := json.Unmarshal([]byte(ptrToString(ptr, length)), &req); err != nil {
		return respondError(err)
	}

	hintLat := math.NaN()
	hintLon := math.NaN()
	if req.HintLat != nil {
		hintLat = *req.HintLat
	}
	if req.HintLon != nil {
		hintLon = *req.HintLon
	}

	maxResults := req.MaxResults
	if maxResults <= 0 {
		maxResults = 5
	}

	results, err := etak.FuzzySearch(req.Address, hintLat, hintLon, maxResults)
	if err != nil {
		return respondError(err)
	}

	type fuzzyResult struct {
		Address string  `json:"address"`
		Lat     float64 `json:"lat"`
		Lon     float64 `json:"lon"`
		Score   float64 `json:"score"`
	}

	out := make([]fuzzyResult, len(results))
	for i, r := range results {
		out[i] = fuzzyResult{
			Address: r.Address,
			Lat:     r.Lat,
			Lon:     r.Lon,
			Score:   r.Score,
		}
	}
	return respond(out, "")
}

// ---------------------------------------------------------------------------
// Navigation
// ---------------------------------------------------------------------------

// step returns the etak address reached by travelling `distance` metres (or
// other unit) in the given bearing from the source address.
//
// Input JSON:
//
//	{ "address": "slam.annoy.brim.polar", "bearing": 90, "distance": 500, "unit": "m" }
//
// Returns JSON: { "result": "word.word.word.word", "error": null }
//
//export step
func step(ptr *byte, length int32) (*byte, int32) {
	var req struct {
		Address  string  `json:"address"`
		Bearing  float64 `json:"bearing"`
		Distance float64 `json:"distance"`
		Unit     string  `json:"unit"`
	}
	if err := json.Unmarshal([]byte(ptrToString(ptr, length)), &req); err != nil {
		return respondError(err)
	}
	if req.Unit == "" {
		req.Unit = "m"
	}

	next, err := etak.Step(req.Address, req.Bearing, req.Distance, req.Unit)
	if err != nil {
		return respondError(err)
	}
	return respond(next, "")
}

// distance returns the great-circle distance between two etak addresses.
//
// Input JSON:
//
//	{ "address1": "slam.annoy.brim.polar", "address2": "other.four.word.addr", "unit": "km" }
//
// Returns JSON: { "result": 1.234, "error": null }
//
//export distance
func distance(ptr *byte, length int32) (*byte, int32) {
	var req struct {
		Address1 string `json:"address1"`
		Address2 string `json:"address2"`
		Unit     string `json:"unit"`
	}
	if err := json.Unmarshal([]byte(ptrToString(ptr, length)), &req); err != nil {
		return respondError(err)
	}
	if req.Unit == "" {
		req.Unit = "m"
	}

	d, err := etak.Distance(req.Address1, req.Address2, req.Unit)
	if err != nil {
		return respondError(err)
	}
	return respond(d, "")
}

// bearing returns the compass bearing (degrees, 0 = north) from address1 to
// address2.
//
// Input JSON: { "address1": "...", "address2": "..." }
//
// Returns JSON: { "result": 90.0, "error": null }
//
//export bearing
func bearing(ptr *byte, length int32) (*byte, int32) {
	var req struct {
		Address1 string `json:"address1"`
		Address2 string `json:"address2"`
	}
	if err := json.Unmarshal([]byte(ptrToString(ptr, length)), &req); err != nil {
		return respondError(err)
	}

	b, err := etak.Bearing(req.Address1, req.Address2)
	if err != nil {
		return respondError(err)
	}
	return respond(b, "")
}

// ---------------------------------------------------------------------------
// Grid operations
// ---------------------------------------------------------------------------

// neighbors returns the 8 adjacent grid cells for the given address.
//
// Input JSON: { "address": "slam.annoy.brim.polar" }
//
// Returns JSON:
//
//	{
//	  "result": {
//	    "n":  "word.word.word.word",
//	    "ne": "word.word.word.word",
//	    "e":  "word.word.word.word",
//	    "se": "word.word.word.word",
//	    "s":  "word.word.word.word",
//	    "sw": "word.word.word.word",
//	    "w":  "word.word.word.word",
//	    "nw": "word.word.word.word"
//	  },
//	  "error": null
//	}
//
//export neighbors
func neighbors(ptr *byte, length int32) (*byte, int32) {
	var req struct {
		Address string `json:"address"`
	}
	if err := json.Unmarshal([]byte(ptrToString(ptr, length)), &req); err != nil {
		return respondError(err)
	}

	n, err := etak.Neighbors(req.Address)
	if err != nil {
		return respondError(err)
	}
	return respond(n, "")
}

// interpolate returns n evenly-spaced etak addresses along the great-circle
// path between address1 and address2 (inclusive of both endpoints).
//
// Input JSON: { "address1": "...", "address2": "...", "n": 5 }
//
// Returns JSON: { "result": ["word.word.word.word", ...], "error": null }
//
//export interpolate
func interpolate(ptr *byte, length int32) (*byte, int32) {
	var req struct {
		Address1 string `json:"address1"`
		Address2 string `json:"address2"`
		N        int    `json:"n"`
	}
	if err := json.Unmarshal([]byte(ptrToString(ptr, length)), &req); err != nil {
		return respondError(err)
	}

	points, err := etak.Interpolate(req.Address1, req.Address2, req.N)
	if err != nil {
		return respondError(err)
	}
	return respond(points, "")
}

// cellSize returns the approximate ground dimensions (metres) of the grid cell
// for the given address.
//
// Input JSON: { "address": "slam.annoy.brim.polar" }
//
// Returns JSON:
//
//	{ "result": { "widthM": 3.1, "heightM": 3.1 }, "error": null }
//
//export cellSize
func cellSize(ptr *byte, length int32) (*byte, int32) {
	var req struct {
		Address string `json:"address"`
	}
	if err := json.Unmarshal([]byte(ptrToString(ptr, length)), &req); err != nil {
		return respondError(err)
	}

	cs, err := etak.CellSize(req.Address)
	if err != nil {
		return respondError(err)
	}
	return respond(cs, "")
}

// ---------------------------------------------------------------------------
// Format conversions
// ---------------------------------------------------------------------------

// addressToPlusCode converts an etak address to a Plus Code (OLC).
//
// Input JSON: { "address": "slam.annoy.brim.polar" }
//
// Returns JSON: { "result": "87G7PX7V+4J", "error": null }
//
//export addressToPlusCode
func addressToPlusCode(ptr *byte, length int32) (*byte, int32) {
	var req struct {
		Address string `json:"address"`
	}
	if err := json.Unmarshal([]byte(ptrToString(ptr, length)), &req); err != nil {
		return respondError(err)
	}

	code, err := etak.AddressToPlusCode(req.Address)
	if err != nil {
		return respondError(err)
	}
	return respond(code, "")
}

// plusCodeToAddress converts a Plus Code to an etak address.
//
// Input JSON: { "plusCode": "87G7PX7V+4J" }
//
// Returns JSON: { "result": "slam.annoy.brim.polar", "error": null }
//
//export plusCodeToAddress
func plusCodeToAddress(ptr *byte, length int32) (*byte, int32) {
	var req struct {
		PlusCode string `json:"plusCode"`
	}
	if err := json.Unmarshal([]byte(ptrToString(ptr, length)), &req); err != nil {
		return respondError(err)
	}

	addr, err := etak.PlusCodeToAddress(req.PlusCode)
	if err != nil {
		return respondError(err)
	}
	return respond(addr, "")
}

// addressToUTM converts an etak address to a UTM coordinate.
//
// Input JSON: { "address": "slam.annoy.brim.polar" }
//
// Returns JSON:
//
//	{ "result": { "zone": 18, "hemisphere": "N", "easting": 583959, "northing": 4507351 }, "error": null }
//
//export addressToUTM
func addressToUTM(ptr *byte, length int32) (*byte, int32) {
	var req struct {
		Address string `json:"address"`
	}
	if err := json.Unmarshal([]byte(ptrToString(ptr, length)), &req); err != nil {
		return respondError(err)
	}

	utm, err := etak.AddressToUTM(req.Address)
	if err != nil {
		return respondError(err)
	}
	return respond(utm, "")
}

// utmToAddress converts a UTM coordinate to an etak address.
//
// Input JSON:
//
//	{ "zone": 18, "hemisphere": "N", "easting": 583959, "northing": 4507351 }
//
// Returns JSON: { "result": "slam.annoy.brim.polar", "error": null }
//
//export utmToAddress
func utmToAddress(ptr *byte, length int32) (*byte, int32) {
	var req etak.UTMCoord
	if err := json.Unmarshal([]byte(ptrToString(ptr, length)), &req); err != nil {
		return respondError(err)
	}

	addr, err := etak.UTMToAddress(req)
	if err != nil {
		return respondError(err)
	}
	return respond(addr, "")
}

// ---------------------------------------------------------------------------
// Utilities
// ---------------------------------------------------------------------------

// mapsURL builds a Google Maps link for a lat/lon pair.
func mapsURL(lat, lon float64) string {
	// Minimal float-to-string without fmt to keep binary size down.
	// Uses json.Marshal which TinyGo supports for float64.
	latB, _ := json.Marshal(lat)
	lonB, _ := json.Marshal(lon)
	return "https://maps.google.com/?q=" + string(latB) + "," + string(lonB)
}

// main is required by TinyGo but intentionally empty — all functionality is
// accessed through the exported functions above.
func main() {}
