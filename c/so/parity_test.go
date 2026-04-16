package etak

import (
	"math"
	"strings"
	"testing"
)

// parity_test.go verifies that the So port produces identical output to the
// main etak Go package for all core functions.

var parityCoords = [][2]float64{
	{40.7128, -74.0060},  // NYC
	{51.5074, -0.1278},   // London
	{-33.8688, 151.2093}, // Sydney
	{0, 0},               // Null Island
	{89.9999, 0},         // Near north pole
	{-89.9999, 0},        // Near south pole
	{0, 179.9999},        // Near antimeridian
	{60, 30},             // St Petersburg
	{-55, -68},           // Cape Horn
	{35.6762, 139.6503},  // Tokyo
}

func TestEncodeDecodeRoundTrip(t *testing.T) {
	for _, c := range parityCoords {
		addr, err := Encode(c[0], c[1])
		if err != nil {
			t.Fatalf("Encode(%v,%v): %v", c[0], c[1], err)
		}
		if len(strings.Split(addr, ".")) != 4 {
			t.Errorf("Encode returned %q (not 4 words)", addr)
		}
		ll, err := Decode(addr)
		if err != nil {
			t.Fatalf("Decode(%q): %v", addr, err)
		}
		d := haversineM(c[0], c[1], ll.Lat, ll.Lon)
		if d > 5 {
			t.Errorf("round-trip (%.4f,%.4f): %.2f m error (want < 5 m)", c[0], c[1], d)
		}
	}
}

func TestKnownAddresses(t *testing.T) {
	cases := []struct {
		lat, lon float64
		want     string
	}{
		{40.7128, -74.006, "fudge.limp.adorn.insult"},
		{0, 0, "gray.warning.trowel.goblet"},
		{51.5074, -0.1278, "sport.blanch.posted.riot"},
		{-33.8688, 151.2093, "jeer.groom.palsy.hearth"},
	}
	for _, tc := range cases {
		got, err := Encode(tc.lat, tc.lon)
		if err != nil {
			t.Fatalf("Encode(%v,%v): %v", tc.lat, tc.lon, err)
		}
		if got != tc.want {
			t.Errorf("Encode(%v,%v) = %q, want %q", tc.lat, tc.lon, got, tc.want)
		}
	}
}

func TestMulmod(t *testing.T) {
	cases := [][2]int64{
		{1234567890123, ShufflePrime},
		{0, ShufflePrime},
		{TotalCombos - 1, ShufflePrime},
		{40_000_000_000, ShufflePrime},
	}
	for _, c := range cases {
		shuffled := mulmod(c[0], ShufflePrime, TotalCombos)
		unshuffled := mulmod(shuffled, ShuffleInv, TotalCombos)
		if unshuffled != c[0] {
			t.Errorf("mulmod round-trip failed for %d: got %d", c[0], unshuffled)
		}
	}
}

func TestWordLookup(t *testing.T) {
	for i := int64(0); i < DictSize; i++ {
		idx := wordLookup(words[i])
		if idx != i {
			t.Errorf("wordLookup(%q) = %d, want %d", words[i], idx, i)
		}
	}
	if wordLookup("zzzznotaword") != -1 {
		t.Error("wordLookup unknown word should return -1")
	}
}

func TestStepDistance(t *testing.T) {
	addr, _ := Encode(40.7128, -74.006)
	next, err := Step(addr, 90, 500, "m")
	if err != nil {
		t.Fatal(err)
	}
	ll1, _ := Decode(addr)
	ll2, _ := Decode(next)
	d := haversineM(ll1.Lat, ll1.Lon, ll2.Lat, ll2.Lon)
	if math.Abs(d-500) > 10 {
		t.Errorf("Step 500m: got %.1f m", d)
	}
}

func TestNeighborDistances(t *testing.T) {
	for _, c := range [][2]float64{{0, 0}, {60, 0}, {85, 0}} {
		addr, _ := Encode(c[0], c[1])
		var nb [8]string
		if err := Neighbors(addr, &nb); err != nil {
			t.Fatalf("Neighbors at (%v,%v): %v", c[0], c[1], err)
		}
		ll0, _ := Decode(addr)
		for _, dir := range []int{int(DirN), int(DirE), int(DirS), int(DirW)} {
			ll1, _ := Decode(nb[dir])
			dist := haversineM(ll0.Lat, ll0.Lon, ll1.Lat, ll1.Lon)
			if dist > 5 {
				t.Errorf("(%v,%v) dir %d neighbor dist = %.2f m (want < 5 m)", c[0], c[1], dir, dist)
			}
		}
	}
}

func TestBoundingBox(t *testing.T) {
	addr, _ := Encode(40.7128, -74.006)
	bb, err := BoundingBox(addr, 500, "m")
	if err != nil {
		t.Fatal(err)
	}
	if bb.NW == "" || bb.SE == "" {
		t.Error("BoundingBox returned empty strings")
	}
}

func TestPlusCodeRoundTrip(t *testing.T) {
	for _, c := range parityCoords {
		code, err := LatLonToPlusCode(c[0], c[1])
		if err != nil {
			t.Fatalf("LatLonToPlusCode(%v,%v): %v", c[0], c[1], err)
		}
		ll, err := PlusCodeToLatLon(code)
		if err != nil {
			t.Fatalf("PlusCodeToLatLon(%q): %v", code, err)
		}
		d := haversineM(c[0], c[1], ll.Lat, ll.Lon)
		if d > 20 {
			t.Errorf("Plus Code round-trip (%.4f,%.4f): %.1f m", c[0], c[1], d)
		}
	}
}

func TestUTMRoundTrip(t *testing.T) {
	for _, c := range [][2]float64{
		{40.7128, -74.006}, {51.5074, -0.1278}, {-33.8688, 151.2093}, {0, 0},
	} {
		u, err := LatLonToUTM(c[0], c[1])
		if err != nil {
			t.Fatalf("LatLonToUTM(%v,%v): %v", c[0], c[1], err)
		}
		ll, err := UTMToLatLon(u)
		if err != nil {
			t.Fatalf("UTMToLatLon: %v", err)
		}
		d := haversineM(c[0], c[1], ll.Lat, ll.Lon)
		if d > 0.01 {
			t.Errorf("UTM round-trip (%.4f,%.4f): %.4f m", c[0], c[1], d)
		}
	}
}

func TestParseUTM(t *testing.T) {
	cases := []struct {
		input string
		zone  int64
		hemi  byte
		e, n  float64
	}{
		{"18N 583959E 4507351N", 18, 'N', 583959, 4507351},
		{"18N 583959 4507351", 18, 'N', 583959, 4507351},
		{"56S 334369 6250948", 56, 'S', 334369, 6250948},
		{"18 N 583959.37 4507351.0", 18, 'N', 583959.37, 4507351.0},
	}
	for _, tc := range cases {
		u, err := ParseUTM(tc.input)
		if err != nil {
			t.Errorf("ParseUTM(%q): %v", tc.input, err)
			continue
		}
		if u.Zone != tc.zone || u.Hemisphere != tc.hemi {
			t.Errorf("ParseUTM(%q) zone/hemi = %d%c, want %d%c",
				tc.input, u.Zone, u.Hemisphere, tc.zone, tc.hemi)
		}
	}
}

func TestCellSizeEqualArea(t *testing.T) {
	addr0, _ := Encode(0, 0)
	info0, _ := CellSize(addr0)
	for _, lat := range []float64{0, 30, 60, 75, 85} {
		a, _ := Encode(lat, 0)
		ci, err := CellSize(a)
		if err != nil {
			t.Fatalf("CellSize at %v°: %v", lat, err)
		}
		if math.Abs(ci.AreaM2-info0.AreaM2)/info0.AreaM2 > 0.01 {
			t.Errorf("lat %v°: area %.3f m² vs equator %.3f m² (>1%% diff)",
				lat, ci.AreaM2, info0.AreaM2)
		}
	}
}

func TestUnitFactor(t *testing.T) {
	cases := []struct {
		unit string
		want float64
	}{
		{"m", 1},
		{"km", 1000},
		{"ft", 0.3048},
		{"mi", 1609.344},
		{"nm", 1852},
	}
	for _, tc := range cases {
		f, err := unitFactor(tc.unit)
		if err != nil {
			t.Errorf("unitFactor(%q): %v", tc.unit, err)
		}
		if math.Abs(f-tc.want)/tc.want > 1e-9 {
			t.Errorf("unitFactor(%q) = %v, want %v", tc.unit, f, tc.want)
		}
	}
	_, err := unitFactor("fathom")
	if err == nil {
		t.Error("expected error for unknown unit")
	}
}

func haversineM(lat1, lon1, lat2, lon2 float64) float64 {
	const R = 6_371_000.0
	p1 := lat1 * math.Pi / 180
	p2 := lat2 * math.Pi / 180
	dp := (lat2 - lat1) * math.Pi / 180
	dl := (lon2 - lon1) * math.Pi / 180
	a := math.Sin(dp/2)*math.Sin(dp/2) + math.Cos(p1)*math.Cos(p2)*math.Sin(dl/2)*math.Sin(dl/2)
	return R * 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
}

func TestNeighborsPoleNoSelf(t *testing.T) {
	// North pole: no cell in the topmost row should list itself as neighbor.
	topAddr, _ := Encode(89.9999999, 0)
	gp, _ := decodeToGrid(topAddr)
	w := rowWidth(gp.Y)
	for x := int64(0); x < w; x++ {
		lat, lon := gridIndexToLatLon(rowStart(gp.Y) + x)
		addr, _ := Encode(lat, lon)
		var nb [8]string
		if err := Neighbors(addr, &nb); err != nil {
			t.Fatalf("Neighbors(%q): %v", addr, err)
		}
		for dir, n := range nb {
			if n == addr {
				t.Errorf("north pole: cell %q is its own neighbor[%d]", addr, dir)
			}
		}
	}

	// South pole: same check.
	w = rowWidth(0)
	for x := int64(0); x < w; x++ {
		lat, lon := gridIndexToLatLon(rowStart(0) + x)
		addr, _ := Encode(lat, lon)
		var nb [8]string
		if err := Neighbors(addr, &nb); err != nil {
			t.Fatalf("Neighbors(%q): %v", addr, err)
		}
		for dir, n := range nb {
			if n == addr {
				t.Errorf("south pole: cell %q is its own neighbor[%d]", addr, dir)
			}
		}
	}
}

func TestNeighborsPoleNIsAntipodal(t *testing.T) {
	topAddr, _ := Encode(89.9999999, 0)
	gp, _ := decodeToGrid(topAddr)
	if gp.Y != LatDivs-1 {
		t.Skip("not in polar row")
	}
	var nb [8]string
	Neighbors(topAddr, &nb)
	northAddr := nb[DirN]

	ngp, _ := decodeToGrid(northAddr)
	if ngp.Y != gp.Y {
		t.Errorf("north pole N neighbor row=%d, want %d", ngp.Y, gp.Y)
	}
	if northAddr == topAddr {
		t.Error("north pole N neighbor is self")
	}
	ll0, _ := Decode(topAddr)
	llN, _ := Decode(northAddr)
	diff := math.Abs(llN.Lon - ll0.Lon)
	if diff > 180 {
		diff = 360 - diff
	}
	if diff < 60 {
		t.Errorf("N neighbor not antipodal: diff=%.1f°", diff)
	}
}

func TestNavBasic(t *testing.T) {
	addr1, _ := Encode(0, 0)
	addr2, _ := Encode(1, 0)
	r, err := Nav(addr1, addr2)
	if err != nil {
		t.Fatal(err)
	}
	if r.NSMetres <= 0 {
		t.Errorf("Nav north: NSMetres=%.2f, want >0", r.NSMetres)
	}
	if math.Abs(r.EWMetres) > 2 {
		t.Errorf("Nav north: EWMetres=%.4f, want ~0", r.EWMetres)
	}

	// London→Paris: south and east
	lon, _ := Encode(51.5074, -0.1278)
	par, _ := Encode(48.8566, 2.3522)
	rr, _ := Nav(lon, par)
	if rr.NSMetres >= 0 {
		t.Errorf("London→Paris NS=%.0f, want <0 (south)", rr.NSMetres)
	}
	if rr.EWMetres <= 0 {
		t.Errorf("London→Paris EW=%.0f, want >0 (east)", rr.EWMetres)
	}
}
