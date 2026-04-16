package etak

import (
	"fmt"
	"math"
	"strings"
)

// Plus Code (Open Location Code) support.
//
// Open Location Code is an open standard (Apache 2.0) by Google that encodes
// geographic coordinates as short alphanumeric strings like "87G7PX7V+4J".
// Specification: https://github.com/google/open-location-code
//
// This implementation supports full 10-character codes only.
// Short/locality-relative codes (e.g. "PX7V+4J, New York") are not supported;
// expand them to a full code before calling these functions.

const (
	olcAlphabet = "23456789CFGHJMPQRVWX"
	olcBase     = 20
)

// olcPairResolutions are the degree resolutions for each character pair.
// The fifth pair gives the ~14 m × ~14 m full-code resolution.
var olcPairResolutions = [5]float64{20.0, 1.0, 0.05, 0.0025, 0.000125}

// LatLonToPlusCode encodes a latitude and longitude to a full 10-character
// Open Location Code (Plus Code), e.g. "87G7PX7V+4J".
//
// Resolution is approximately 14 m × 14 m at the equator, slightly coarser
// than a etak address (~3 m). The '+' separator appears after the 8th character.
func LatLonToPlusCode(lat, lon float64) (string, error) {
	if lat < -90 || lat > 90 {
		return "", ErrLatOutOfRange
	}
	if lon < -180 || lon > 180 {
		return "", ErrLonOutOfRange
	}

	// Clip the pole to avoid the last cell overshooting 90°.
	if lat >= 90 {
		lat = 89.9999999
	}

	// Shift to positive coordinates [0,180] and [0,360].
	lat += 90.0
	lon += 180.0

	// Build 5 character pairs (10 code characters) interleaving lat and lon digits.
	// Insert '+' after the 8th character (4th pair).
	var buf [11]byte // 10 code chars + 1 '+'
	pos := 0
	for i, res := range olcPairResolutions {
		buf[pos] = olcAlphabet[int(lat/res)%olcBase]
		pos++
		buf[pos] = olcAlphabet[int(lon/res)%olcBase]
		pos++
		if i == 3 { // after 4th pair, insert separator
			buf[pos] = '+'
			pos++
		}
	}
	return string(buf[:]), nil
}

// PlusCodeToLatLon decodes a full 10-character Open Location Code to the
// centre lat/lon of the encoded cell.
// Accepts codes with or without the '+' separator, case-insensitive.
func PlusCodeToLatLon(code string) (lat, lon float64, err error) {
	clean, err := olcValidateAndStrip(code)
	if err != nil {
		return 0, 0, err
	}

	latVal := 0.0
	lonVal := 0.0
	var res float64
	for i, res2 := range olcPairResolutions {
		res = res2
		latVal += float64(strings.IndexByte(olcAlphabet, clean[i*2])) * res
		lonVal += float64(strings.IndexByte(olcAlphabet, clean[i*2+1])) * res
	}

	// Return the centre of the final cell.
	lat = latVal + res/2 - 90.0
	lon = lonVal + res/2 - 180.0
	return lat, lon, nil
}

// PlusCodeToAddress converts a full Plus Code to a etak address.
func PlusCodeToAddress(code string) (string, error) {
	lat, lon, err := PlusCodeToLatLon(code)
	if err != nil {
		return "", err
	}
	return Encode(lat, lon)
}

// AddressToPlusCode converts a etak address to a full 10-character Plus Code.
func AddressToPlusCode(addr string) (string, error) {
	lat, lon, err := Decode(addr)
	if err != nil {
		return "", err
	}
	return LatLonToPlusCode(lat, lon)
}

// IsPlusCode reports whether s looks like a valid full or short Plus Code.
// It checks format only — it does not validate that the code maps to a real location.
func IsPlusCode(s string) bool {
	s = strings.ToUpper(strings.TrimSpace(s))
	if !strings.Contains(s, "+") {
		return false
	}
	clean := strings.ReplaceAll(s, "+", "")
	if len(clean) < 4 || len(clean) > 11 {
		return false
	}
	for i := 0; i < len(clean); i++ {
		if strings.IndexByte(olcAlphabet, clean[i]) < 0 {
			return false
		}
	}
	return true
}

// PlusCodeResolutionM returns the approximate cell dimensions in metres at
// the equator for a Plus Code of the given character count (not counting '+').
// Valid lengths are 2, 4, 6, 8, 10.
func PlusCodeResolutionM(codeLen int) (latM, lonM float64) {
	pairs := codeLen / 2
	if pairs < 1 {
		pairs = 1
	}
	if pairs > 5 {
		pairs = 5
	}
	deg := olcPairResolutions[pairs-1]
	latM = deg * math.Pi / 180 * earthRadiusM
	lonM = latM // at equator; shrinks with cos(lat) at other latitudes
	return
}

// olcValidateAndStrip normalises a Plus Code string and returns the 10
// uppercase code characters with the '+' removed.
func olcValidateAndStrip(code string) (string, error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	clean := strings.ReplaceAll(code, "+", "")

	if len(clean) != 10 {
		return "", fmt.Errorf("etak: full Plus Code must have 10 code characters (got %d in %q)", len(clean), code)
	}
	for i := 0; i < len(clean); i++ {
		if strings.IndexByte(olcAlphabet, clean[i]) < 0 {
			return "", fmt.Errorf("etak: invalid Plus Code character %q in %q", rune(clean[i]), code)
		}
	}
	return clean, nil
}
