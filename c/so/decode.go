package etak

import (
	"math"
	"strings"
)

// wordLookup returns the dictionary index of word, or -1 if not found.
// Linear scan — O(n) at n=3000.
func wordLookup(word string) int64 {
	for i := int64(0); i < DictSize; i++ {
		if words[i] == word {
			return i
		}
	}
	return -1
}

// isSeparator reports whether r is an accepted word separator.
func isSeparator(r rune) bool {
	return r == '.' || r == '-' || r == '_' || r == ' '
}

// Decode converts a 4-word address to lat/lon.
// Returns a LatLonResult — So requires {T}Result structs for (struct, error) returns.
func Decode(address string) (LatLon, error) {
	parts := strings.FieldsFunc(strings.ToLower(address), isSeparator)
	if len(parts) != TotalWords {
		return LatLon{}, ErrWrongWordCount
	}

	var shuffled int64
	for _, word := range parts {
		idx := wordLookup(word)
		if idx < 0 {
			return LatLon{}, ErrUnknownWord
		}
		shuffled = shuffled*DictSize + idx
	}

	gi := mulmod(shuffled, ShuffleInv, TotalCombos)
	lat, lon := gridIndexToLatLon(gi)
	return LatLon{Lat: lat, Lon: lon}, nil
}

// gridIndexToLatLon converts a flat sinusoidal grid index to lat/lon.
// Returns (float64, float64) — the (T1, T2) two-value pattern, no struct needed.
func gridIndexToLatLon(gi int64) (float64, float64) {
	sinPhi := float64(gi)/gridFactor - 1.0
	if sinPhi > 1.0 {
		sinPhi = 1.0
	}
	if sinPhi < -1.0 {
		sinPhi = -1.0
	}
	y := int64((math.Asin(sinPhi) + math.Pi/2) * float64(LatDivs) / math.Pi)
	if y >= LatDivs {
		y = LatDivs - 1
	}
	if y < 0 {
		y = 0
	}
	for y > 0 && rowStart(y) > gi {
		y--
	}
	for y < LatDivs-1 && rowStart(y+1) <= gi {
		y++
	}

	x := gi - rowStart(y)
	w := rowWidth(y)
	if x >= w {
		x = w - 1
	}

	phiCenter := -math.Pi/2 + (float64(y)+0.5)*math.Pi/float64(LatDivs)
	lat := phiCenter * 180.0 / math.Pi
	lon := ((float64(x)+0.5)/float64(w))*360.0 - 180.0
	return lat, lon
}

// ── Internal grid helpers ──────────────────────────────────────────────────

func clampY(y int64) int64 {
	if y < 0 {
		return 0
	}
	if y >= LatDivs {
		return LatDivs - 1
	}
	return y
}

func wrapX(x, y int64) int64 {
	w := rowWidth(y)
	return ((x % w) + w) % w
}

// decodeToGrid returns the (y, x) grid cell indices for an address.
// Returns (GridPos, error) — struct wraps the two int64 values.
func decodeToGrid(addr string) (GridPos, error) {
	ll, err := Decode(addr)
	if err != nil {
		return GridPos{}, err
	}
	lat := ll.Lat
	lon := ll.Lon
	if lon > 180 {
		lon = math.Mod(lon+180, 360) - 180
	}
	if lat >= 90 {
		lat = 90 - 1e-10
	}
	if lat <= -90 {
		lat = -90 + 1e-10
	}
	y := int64((lat + 90.0) / 180.0 * float64(LatDivs))
	if y >= LatDivs {
		y = LatDivs - 1
	}
	w := rowWidth(y)
	x := int64((lon + 180.0) / 360.0 * float64(w))
	if x >= w {
		x = w - 1
	}
	if x < 0 {
		x = 0
	}
	return GridPos{Y: y, X: x}, nil
}

func encodeFromGrid(y, x int64) (string, error) {
	y = clampY(y)
	x = wrapX(x, y)
	lat, lon := gridIndexToLatLon(rowStart(y) + x)
	return Encode(lat, lon)
}
