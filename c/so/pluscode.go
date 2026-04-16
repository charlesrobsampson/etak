package etak

import "strings"

// Plus Code (Open Location Code) support.
// strings.ReplaceAll is not in So — replaced with a manual byte scan.

const (
	olcAlphabet = "23456789CFGHJMPQRVWX"
	olcBase     = 20
)

var olcPairResolutions = [5]float64{20.0, 1.0, 0.05, 0.0025, 0.000125}

// olcStrip removes all '+' characters from s.
// Replaces strings.ReplaceAll which is not available in So.
func olcStrip(s string) string {
	// Count non-'+' bytes to build the result.
	n := 0
	for i := 0; i < len(s); i++ {
		if s[i] != '+' {
			n++
		}
	}
	if n == len(s) {
		return s // no '+' present, return as-is
	}
	buf := make([]byte, n)
	j := 0
	for i := 0; i < len(s); i++ {
		if s[i] != '+' {
			buf[j] = s[i]
			j++
		}
	}
	return string(buf)
}

// LatLonToPlusCode encodes lat/lon to a full 10-character Plus Code.
func LatLonToPlusCode(lat, lon float64) (string, error) {
	if lat < -90 || lat > 90 {
		return "", ErrLatOutOfRange
	}
	if lon < -180 || lon > 180 {
		return "", ErrLonOutOfRange
	}
	if lat >= 90 {
		lat = 89.9999999
	}

	lat += 90.0
	lon += 180.0

	var buf [11]byte
	pos := 0
	for i, res := range olcPairResolutions {
		buf[pos] = olcAlphabet[int(lat/res)%olcBase]
		pos++
		buf[pos] = olcAlphabet[int(lon/res)%olcBase]
		pos++
		if i == 3 {
			buf[pos] = '+'
			pos++
		}
	}
	return string(buf[:]), nil
}

// PlusCodeToLatLon decodes a 10-character Plus Code to lat/lon.
// Returns (LatLon, error) — struct wraps the two float64 values.
func PlusCodeToLatLon(code string) (LatLon, error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	clean := olcStrip(code)

	if len(clean) != 10 {
		return LatLon{}, ErrInvalidPlusCode
	}
	for i := 0; i < len(clean); i++ {
		if strings.IndexByte(olcAlphabet, clean[i]) < 0 {
			return LatLon{}, ErrInvalidPlusCode
		}
	}

	latVal := 0.0
	lonVal := 0.0
	var res float64
	for i, res2 := range olcPairResolutions {
		res = res2
		latVal += float64(strings.IndexByte(olcAlphabet, clean[i*2])) * res
		lonVal += float64(strings.IndexByte(olcAlphabet, clean[i*2+1])) * res
	}

	return LatLon{
		Lat: latVal + res/2 - 90.0,
		Lon: lonVal + res/2 - 180.0,
	}, nil
}

// AddressToPlusCode converts an etak address to a Plus Code.
func AddressToPlusCode(addr string) (string, error) {
	ll, err := Decode(addr)
	if err != nil {
		return "", err
	}
	return LatLonToPlusCode(ll.Lat, ll.Lon)
}

// PlusCodeToAddress converts a Plus Code to an etak address.
func PlusCodeToAddress(code string) (string, error) {
	ll, err := PlusCodeToLatLon(code)
	if err != nil {
		return "", err
	}
	return Encode(ll.Lat, ll.Lon)
}

// IsPlusCode reports whether s looks like a valid Plus Code.
func IsPlusCode(s string) bool {
	s = strings.ToUpper(strings.TrimSpace(s))
	if !strings.Contains(s, "+") {
		return false
	}
	clean := olcStrip(s)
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
