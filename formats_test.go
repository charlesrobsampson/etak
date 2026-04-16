package etak

import (
	"math"
	"strings"
	"testing"
)

// ── Plus Code tests ───────────────────────────────────────────────────────────

func TestLatLonToPlusCode(t *testing.T) {
	cases := []struct {
		lat, lon float64
		want     string
	}{
		{40.7128, -74.0060, "87G7PX7V+4J"},   // NYC
		{51.5074, -0.1278, "9C3XGV4C+XV"},    // London
		{-33.8688, 151.2093, "4RRH46J5+FP"},  // Sydney
		{0, 0, "6FG22222+22"},                // Null Island
	}
	for _, tc := range cases {
		got, err := LatLonToPlusCode(tc.lat, tc.lon)
		if err != nil {
			t.Errorf("LatLonToPlusCode(%v,%v): %v", tc.lat, tc.lon, err)
			continue
		}
		if got != tc.want {
			t.Errorf("LatLonToPlusCode(%v,%v) = %q, want %q", tc.lat, tc.lon, got, tc.want)
		}
	}
}

func TestPlusCodeToLatLon(t *testing.T) {
	cases := []struct {
		code     string
		lat, lon float64
		tolM     float64
	}{
		{"87G7PX7V+4J", 40.7128, -74.0060, 20},
		{"9C3XGV4C+XV", 51.5074, -0.1278, 20},
		{"4RRH46J5+FP", -33.8688, 151.2093, 20},
	}
	for _, tc := range cases {
		lat, lon, err := PlusCodeToLatLon(tc.code)
		if err != nil {
			t.Errorf("PlusCodeToLatLon(%q): %v", tc.code, err)
			continue
		}
		d := haversineKm(tc.lat, tc.lon, lat, lon) * 1000
		if d > tc.tolM {
			t.Errorf("PlusCodeToLatLon(%q) = (%.4f,%.4f), want within %.0fm of (%.4f,%.4f), got %.1fm",
				tc.code, lat, lon, tc.tolM, tc.lat, tc.lon, d)
		}
	}
}

func TestPlusCodeRoundTrip(t *testing.T) {
	coords := [][2]float64{
		{40.7128, -74.0060},
		{51.5074, -0.1278},
		{-33.8688, 151.2093},
		{0, 0},
		{89.9, 0},
		{-89.9, 179.9},
	}
	for _, c := range coords {
		code, err := LatLonToPlusCode(c[0], c[1])
		if err != nil {
			t.Fatalf("LatLonToPlusCode(%v,%v): %v", c[0], c[1], err)
		}
		lat, lon, err := PlusCodeToLatLon(code)
		if err != nil {
			t.Fatalf("PlusCodeToLatLon(%q): %v", code, err)
		}
		d := haversineKm(c[0], c[1], lat, lon) * 1000
		// Plus Code 10-char resolution is ~14m, so round-trip error ≤ 14m.
		if d > 20 {
			t.Errorf("Plus Code round-trip (%.4f,%.4f): error %.1fm", c[0], c[1], d)
		}
	}
}

func TestPlusCodeToAddress(t *testing.T) {
	// Encode a location, convert to plus code, convert back to etak — should
	// decode to within one cell of the original.
	addr, _ := Encode(40.7128, -74.006)
	lat0, lon0, _ := Decode(addr)

	code, err := AddressToPlusCode(addr)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(code, "+") {
		t.Errorf("AddressToPlusCode returned %q (no '+' separator)", code)
	}

	addr2, err := PlusCodeToAddress(code)
	if err != nil {
		t.Fatalf("PlusCodeToAddress(%q): %v", code, err)
	}
	lat2, lon2, _ := Decode(addr2)
	d := haversineKm(lat0, lon0, lat2, lon2) * 1000
	// Plus Code is ~14m resolution vs etak ~3m — allow up to 20m drift.
	if d > 20 {
		t.Errorf("plus code round-trip: %.1fm drift (want < 20m)", d)
	}
}

func TestIsPlusCode(t *testing.T) {
	valid := []string{"87G7PX7V+4J", "9C3XGV4C+XV", "6FG22222+22", "87G7+"}
	for _, s := range valid {
		if !IsPlusCode(s) {
			t.Errorf("IsPlusCode(%q) = false, want true", s)
		}
	}
	invalid := []string{"slam.annoy.brim.polar", "40.7128,-74.006", "18N 583959 4507351", "notacode"}
	for _, s := range invalid {
		if IsPlusCode(s) {
			t.Errorf("IsPlusCode(%q) = true, want false", s)
		}
	}
}

// ── UTM tests ─────────────────────────────────────────────────────────────────

func TestLatLonToUTM(t *testing.T) {
	cases := []struct {
		lat, lon         float64
		wantZone         int
		wantHemi         byte
		wantE, wantN     float64
		tolM             float64
	}{
		{40.7128, -74.0060, 18, 'N', 583959, 4507351, 2},
		{51.5074, -0.1278, 30, 'N', 699316, 5710164, 2},
		{-33.8688, 151.2093, 56, 'S', 334369, 6250948, 2},
		{0, 0, 31, 'N', 166022, 0, 2},
	}
	for _, tc := range cases {
		u, err := LatLonToUTM(tc.lat, tc.lon)
		if err != nil {
			t.Errorf("LatLonToUTM(%v,%v): %v", tc.lat, tc.lon, err)
			continue
		}
		if u.Zone != tc.wantZone {
			t.Errorf("LatLonToUTM(%v,%v) zone = %d, want %d", tc.lat, tc.lon, u.Zone, tc.wantZone)
		}
		if u.Hemisphere != tc.wantHemi {
			t.Errorf("LatLonToUTM(%v,%v) hemi = %c, want %c", tc.lat, tc.lon, u.Hemisphere, tc.wantHemi)
		}
		if math.Abs(u.Easting-tc.wantE) > tc.tolM {
			t.Errorf("LatLonToUTM(%v,%v) easting = %.1f, want %.1f (±%.0f)", tc.lat, tc.lon, u.Easting, tc.wantE, tc.tolM)
		}
		if math.Abs(u.Northing-tc.wantN) > tc.tolM {
			t.Errorf("LatLonToUTM(%v,%v) northing = %.1f, want %.1f (±%.0f)", tc.lat, tc.lon, u.Northing, tc.wantN, tc.tolM)
		}
	}
}

func TestUTMRoundTrip(t *testing.T) {
	coords := [][2]float64{
		{40.7128, -74.0060},
		{51.5074, -0.1278},
		{-33.8688, 151.2093},
		{0, 0},
		{0, 179.999},
		{-79, 0},
		{83, 0},
	}
	for _, c := range coords {
		u, err := LatLonToUTM(c[0], c[1])
		if err != nil {
			t.Fatalf("LatLonToUTM(%v,%v): %v", c[0], c[1], err)
		}
		lat, lon, err := UTMToLatLon(u)
		if err != nil {
			t.Fatalf("UTMToLatLon(%v): %v", u, err)
		}
		d := haversineKm(c[0], c[1], lat, lon) * 1000
		if d > 0.01 { // sub-millimetre round-trip
			t.Errorf("UTM round-trip (%.4f,%.4f) via %v: error %.4fm", c[0], c[1], u, d)
		}
	}
}

func TestParseUTM(t *testing.T) {
	cases := []struct {
		input string
		zone  int
		hemi  byte
		e, n  float64
	}{
		{"18N 583959E 4507351N", 18, 'N', 583959, 4507351},
		{"18N 583959 4507351", 18, 'N', 583959, 4507351},
		{"18 N 583959.37 4507351.0", 18, 'N', 583959.37, 4507351.0},
		{"56S 334369 6250948", 56, 'S', 334369, 6250948},
	}
	for _, tc := range cases {
		u, err := ParseUTM(tc.input)
		if err != nil {
			t.Errorf("ParseUTM(%q): %v", tc.input, err)
			continue
		}
		if u.Zone != tc.zone || u.Hemisphere != tc.hemi {
			t.Errorf("ParseUTM(%q): zone/hemi = %d%c, want %d%c", tc.input, u.Zone, u.Hemisphere, tc.zone, tc.hemi)
		}
		if math.Abs(u.Easting-tc.e) > 0.01 || math.Abs(u.Northing-tc.n) > 0.01 {
			t.Errorf("ParseUTM(%q): E/N = %.2f/%.2f, want %.2f/%.2f", tc.input, u.Easting, u.Northing, tc.e, tc.n)
		}
	}
}

func TestParseUTMInvalid(t *testing.T) {
	bad := []string{"not utm", "99N 500000 5000000", "18X 500000 5000000", "slam.annoy.brim.polar"}
	for _, s := range bad {
		_, err := ParseUTM(s)
		if err == nil {
			t.Errorf("ParseUTM(%q) expected error, got nil", s)
		}
	}
}

func TestUTMToAddress(t *testing.T) {
	addr, _ := Encode(40.7128, -74.006)
	lat0, lon0, _ := Decode(addr)

	u, err := AddressToUTM(addr)
	if err != nil {
		t.Fatal(err)
	}
	addr2, err := UTMToAddress(u)
	if err != nil {
		t.Fatal(err)
	}
	lat2, lon2, _ := Decode(addr2)
	d := haversineKm(lat0, lon0, lat2, lon2) * 1000
	// UTM is much more precise than etak cell size, so round-trip should be < 5m.
	if d > 5 {
		t.Errorf("UTM address round-trip: %.1fm drift (want < 5m)", d)
	}
}

func TestIsUTM(t *testing.T) {
	valid := []string{"18N 583959E 4507351N", "18N 583959 4507351", "56S 334369 6250948"}
	for _, s := range valid {
		if !IsUTM(s) {
			t.Errorf("IsUTM(%q) = false, want true", s)
		}
	}
	invalid := []string{"slam.annoy.brim.polar", "87G7PX7V+4J", "40.7128 -74.006"}
	for _, s := range invalid {
		if IsUTM(s) {
			t.Errorf("IsUTM(%q) = true, want false", s)
		}
	}
}

func TestUTMPolarError(t *testing.T) {
	_, err := LatLonToUTM(85, 0)
	if err == nil {
		t.Error("expected error for lat > 84°")
	}
	_, err = LatLonToUTM(-81, 0)
	if err == nil {
		t.Error("expected error for lat < -80°")
	}
}

func TestUTMStringHemisphere(t *testing.T) {
	// Southern hemisphere must show 'S', not 'N'.
	u, err := LatLonToUTM(-33.8688, 151.2093)
	if err != nil {
		t.Fatal(err)
	}
	if u.Hemisphere != 'S' {
		t.Errorf("Hemisphere = %c, want S", u.Hemisphere)
	}
	s := u.String()
	if !strings.HasPrefix(s, "56S") {
		t.Errorf("String() = %q, want prefix \"56S\"", s)
	}
}

func TestUTMStringNorthern(t *testing.T) {
	u, err := LatLonToUTM(40.7128, -74.006)
	if err != nil {
		t.Fatal(err)
	}
	if u.Hemisphere != 'N' {
		t.Errorf("Hemisphere = %c, want N", u.Hemisphere)
	}
	if !strings.HasPrefix(u.String(), "18N") {
		t.Errorf("String() = %q, want prefix \"18N\"", u.String())
	}
}

func TestPlusCodeRejectShortCode(t *testing.T) {
	// Full decode must reject short codes (< 10 code chars).
	_, _, err := PlusCodeToLatLon("87G7+")
	if err == nil {
		t.Error("expected error decoding short Plus Code, got nil")
	}
}

func TestLatLonToPlusCodePole(t *testing.T) {
	// lat=90 should not panic or error — it gets clipped internally.
	_, err := LatLonToPlusCode(90, 0)
	if err != nil {
		t.Errorf("LatLonToPlusCode(90, 0): %v", err)
	}
}
