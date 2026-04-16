package etak

import "math"

// Direction constants for use with Neighbors and GridStep.
const (
	North     = 0.0
	NorthEast = 45.0
	East      = 90.0
	SouthEast = 135.0
	South     = 180.0
	SouthWest = 225.0
	West      = 270.0
	NorthWest = 315.0
)

// Step returns the etak address reached by travelling from addr in the given
// compass bearing (0–360°, 0=North clockwise) for the given distance.
//
// The unit parameter accepts common length unit strings (see package docs):
// "m", "km", "ft", "yd", "mi", "nm". An empty unit string defaults to metres.
//
// Example:
//
//	next, err := etak.Step("slam.annoy.brim.polar", 90, 500, "m")   // 500 m east
//	next, err := etak.Step("slam.annoy.brim.polar", 0, 1.5, "km")  // 1.5 km north
func Step(addr string, bearingDeg, distance float64, unit string) (string, error) {
	if unit == "" {
		unit = "m"
	}
	distM, err := toMetres(distance, unit)
	if err != nil {
		return "", err
	}
	if bearingDeg < 0 || bearingDeg > 360 {
		return "", ErrBearingOutOfRange
	}

	lat, lon, err := Decode(addr)
	if err != nil {
		return "", err
	}

	lat2, lon2 := destination(lat, lon, bearingDeg, distM)
	return Encode(lat2, lon2)
}

// Distance returns the great-circle distance between two etak addresses.
// The result is expressed in the given unit (default "m" if empty).
//
// Example:
//
//	d, err := etak.Distance("slam.annoy.brim.polar", "some.other.four.words", "km")
func Distance(addr1, addr2, unit string) (float64, error) {
	if unit == "" {
		unit = "m"
	}
	lat1, lon1, err := Decode(addr1)
	if err != nil {
		return 0, err
	}
	lat2, lon2, err := Decode(addr2)
	if err != nil {
		return 0, err
	}
	metres := distanceM(lat1, lon1, lat2, lon2)
	return fromMetres(metres, unit)
}

// Bearing returns the initial compass bearing (0–360°) from addr1 to addr2
// along the great-circle route. 0=North, 90=East, 180=South, 270=West.
//
// Example:
//
//	b, err := etak.Bearing("slam.annoy.brim.polar", "some.other.four.words")
func Bearing(addr1, addr2 string) (float64, error) {
	lat1, lon1, err := Decode(addr1)
	if err != nil {
		return 0, err
	}
	lat2, lon2, err := Decode(addr2)
	if err != nil {
		return 0, err
	}
	return bearingBetween(lat1, lon1, lat2, lon2), nil
}

// NeighborDirection names the 8 compass directions used by Neighbors.
type NeighborDirection int

const (
	DirN  NeighborDirection = iota // North
	DirNE                          // North-East
	DirE                           // East
	DirSE                          // South-East
	DirS                           // South
	DirSW                          // South-West
	DirW                           // West
	DirNW                          // North-West
)

// Neighbors returns the 8 addresses immediately adjacent to addr.
// The result is indexed by NeighborDirection (DirN, DirNE, … DirNW).
//
// In the sinusoidal equal-area grid adjacent rows have different widths, so
// N/S and diagonal neighbors are found by projecting the current cell's centre
// longitude into the target row.
//
// At the geographic poles (topmost and bottommost rows), the row "above" or
// "below" does not exist. The cardinal direction across the pole (N at the
// north pole, S at the south pole) wraps to the antipodal longitude in the
// same polar row — the physically correct neighbor across the pole. Diagonal
// directions (NE/NW at north pole, SE/SW at south pole) are taken from the
// nearest non-polar row at the antipodal longitude offset.
//
// Because the polar row contains only 3 cells spanning 120° each, some
// neighbor slots may refer to the same cell (e.g. W and N can be the same
// physical cell at extreme latitudes). This is geometrically correct.
// A cell is never listed as its own neighbor.
//
// Example:
//
//	nb, err := etak.Neighbors("oak.river.stone.cloud")
//	northAddr := nb[etak.DirN]
func Neighbors(addr string) ([8]string, error) {
	var result [8]string
	_, lon, err := Decode(addr)
	if err != nil {
		return result, err
	}
	y, x, err := decodeToGrid(addr)
	if err != nil {
		return result, err
	}

	wCurrent := rowWidth(y)
	cellWidthDeg := 360.0 / float64(wCurrent)

	// antiLon returns the antipodal longitude: the point directly across the
	// pole from lon, used when the polar boundary is hit.
	antiLon := func(l float64) float64 {
		a := l + 180
		if a > 180 {
			a -= 360
		}
		return a
	}

	// lonToX projects a longitude into row ny, clamped to valid range.
	lonToX := func(l float64, ny int64) int64 {
		wNew := rowWidth(ny)
		nx := int64((l + 180.0) / 360.0 * float64(wNew))
		if nx < 0 {
			nx = 0
		}
		if nx >= wNew {
			nx = wNew - 1
		}
		return nx
	}

	atNorthPole := y == LatDivs-1
	atSouthPole := y == 0

	type dirCase struct{ dy, dx int64 }
	offsets := [8]dirCase{
		DirN:  {+1, 0},
		DirNE: {+1, +1},
		DirE:  {0, +1},
		DirSE: {-1, +1},
		DirS:  {-1, 0},
		DirSW: {-1, -1},
		DirW:  {0, -1},
		DirNW: {+1, -1},
	}

	for dir, off := range offsets {
		dy, dx := off.dy, off.dx
		var ny int64
		var nx int64

		poleDir := (dy == 1 && atNorthPole) || (dy == -1 && atSouthPole)

		if dy == 0 {
			// Pure E/W: same row, always correct.
			ny = y
			nx = wrapX(x+dx, y)

		} else if !poleDir {
			// Normal cross-row move: project lon into adjacent row.
			ny = clampY(y + dy)
			lonTarget := lon + float64(dx)*cellWidthDeg
			nx = lonToX(lonTarget, ny)

		} else {
			// Polar boundary: dy would take us past the pole.
			anti := antiLon(lon)

			if dx == 0 {
				// Pure cardinal across pole: same polar row, antipodal lon.
				ny = y
				nx = lonToX(anti, y)
			} else {
				// Diagonal across pole: drop to the sub-polar row at the
				// antipodal longitude offset by dx cell-widths.
				ny = clampY(y - dy) // go toward equator, not past pole
				lonTarget := anti + float64(dx)*cellWidthDeg
				nx = lonToX(lonTarget, ny)
			}
		}

		a, err := encodeFromGrid(ny, nx)
		if err != nil {
			return result, err
		}
		result[dir] = a
	}
	return result, nil
}

// GridStep returns the address reached by moving dNorth grid rows northward
// and dEast grid cells eastward from addr. Negative values move south/west.
//
// In the sinusoidal equal-area grid, north/south steps cross rows of different
// widths. The east/west offset is applied in the source row, then the combined
// target longitude is projected into the destination row. This keeps grid walks
// geographically consistent at all latitudes.
//
// One grid step north or south is ~2.51 m. One step east or west is ~2.51 m
// at the equator and stays ~2.51 m at all latitudes due to the equal-area grid.
//
// Longitude wraps naturally at the antimeridian. Latitude is clamped at the poles.
//
// Example:
//
//	next, err := etak.GridStep("oak.river.stone.cloud", -3, +5) // 3 south, 5 east
func GridStep(addr string, dNorth, dEast int64) (string, error) {
	_, lon, err := Decode(addr)
	if err != nil {
		return "", err
	}
	y, _, err := decodeToGrid(addr)
	if err != nil {
		return "", err
	}


	ny := clampY(y + dNorth)

	var nx int64
	if dNorth == 0 {
		// Same row: simple column arithmetic.
		_, x, _ := decodeToGrid(addr)
		nx = wrapX(x+dEast, ny)
	} else {
		// Project current lon + (dEast cell-widths) into the destination row.
		wCurrent := rowWidth(y)
		cellWidthDeg := 360.0 / float64(wCurrent)
		lonTarget := lon + float64(dEast)*cellWidthDeg
		lonTarget = math.Mod(lonTarget+180, 360) - 180
		wNew := rowWidth(ny)
		nx = int64((lonTarget + 180.0) / 360.0 * float64(wNew))
		if nx < 0 {
			nx = 0
		}
		if nx >= wNew {
			nx = wNew - 1
		}
	}
	return encodeFromGrid(ny, nx)
}

// BoundingBox returns the north-west and south-east corner addresses of the
// smallest axis-aligned rectangle that contains all cells within radiusM
// metres of addr.
//
// The returned addresses are the outermost grid cells in each direction, not
// the exact circular boundary. Use this to seed region queries.
//
// Example:
//
//	nw, se, err := etak.BoundingBox("slam.annoy.brim.polar", 500, "m")
func BoundingBox(addr string, radius float64, unit string) (nw, se string, err error) {
	if unit == "" {
		unit = "m"
	}
	radiusM, err := toMetres(radius, unit)
	if err != nil {
		return "", "", err
	}

	lat, lon, err := Decode(addr)
	if err != nil {
		return "", "", err
	}

	// Move in each cardinal direction by radiusM to find corners.
	latN, _ := destination(lat, lon, North, radiusM)
	latS, _ := destination(lat, lon, South, radiusM)
	_, lonE := destination(lat, lon, East, radiusM)
	_, lonW := destination(lat, lon, West, radiusM)

	nw, err = Encode(latN, lonW)
	if err != nil {
		return "", "", err
	}
	se, err = Encode(latS, lonE)
	if err != nil {
		return "", "", err
	}
	return nw, se, nil
}

// Interpolate returns n evenly-spaced addresses along the great-circle route
// from addr1 to addr2, including both endpoints.
// n must be ≥ 2.
//
// Useful for drawing routes or sampling cells along a path.
//
// Example:
//
//	points, err := etak.Interpolate("slam.annoy.brim.polar", "some.other.four.words", 5)
func Interpolate(addr1, addr2 string, n int) ([]string, error) {
	if n < 2 {
		return nil, ErrInterpolateCount
	}
	lat1, lon1, err := Decode(addr1)
	if err != nil {
		return nil, err
	}
	lat2, lon2, err := Decode(addr2)
	if err != nil {
		return nil, err
	}

	totalM := distanceM(lat1, lon1, lat2, lon2)
	brng := bearingBetween(lat1, lon1, lat2, lon2)

	results := make([]string, n)
	for i := 0; i < n; i++ {
		frac := float64(i) / float64(n-1)
		lat, lon := destination(lat1, lon1, brng, totalM*frac)
		a, err := Encode(lat, lon)
		if err != nil {
			return nil, err
		}
		results[i] = a
	}
	return results, nil
}

// CellInfo describes the geographic properties of a single etak cell.
type CellInfo struct {
	Address   string  // the etak address
	Lat       float64 // centre latitude
	Lon       float64 // centre longitude
	WidthM    float64 // east-west cell width in metres at this latitude
	HeightM   float64 // north-south cell height in metres (constant ~3.14 m)
	AreaM2    float64 // cell area in square metres
}

// CellSize returns the geographic dimensions of the cell at addr.
// Cell height is constant (~3.14 m); width shrinks toward the poles.
//
// Example:
//
//	info, err := etak.CellSize("slam.annoy.brim.polar")
//	fmt.Printf("%.2f m × %.2f m\n", info.WidthM, info.HeightM)
func CellSize(addr string) (CellInfo, error) {
	lat, lon, err := Decode(addr)
	if err != nil {
		return CellInfo{}, err
	}

	// Height: one latitude row in metres (constant across all rows).
	heightM := math.Pi / float64(LatDivs) * earthRadiusM
	// Width: one cell in the sinusoidal row at this latitude.
	// The row has rowWidth(y) cells spanning 2π*R*cos(lat) metres.
	phi := lat * math.Pi / 180
	y2 := int64((lat + 90.0) / 180.0 * float64(LatDivs))
	if y2 >= LatDivs {
		y2 = LatDivs - 1
	}
	w2 := rowWidth(y2)
	widthM := 2 * math.Pi * earthRadiusM * math.Abs(math.Cos(phi)) / float64(w2)

	return CellInfo{
		Address: addr,
		Lat:     lat,
		Lon:     lon,
		WidthM:  widthM,
		HeightM: heightM,
		AreaM2:  widthM * heightM,
	}, nil
}

// ── internal grid helpers ─────────────────────────────────────────────────────

// decodeToGrid returns the (y, x) grid cell indices for an address.
// In the sinusoidal grid, x is relative to the row width at row y.
func decodeToGrid(addr string) (y, x int64, err error) {
	lat, lon, err := Decode(addr)
	if err != nil {
		return 0, 0, err
	}
	// Normalise cell-centre overshoot at extreme latitudes/longitudes.
	if lon > 180 {
		lon = math.Mod(lon+180, 360) - 180
	}
	if lat >= 90 {
		lat = 90 - 1e-10
	}
	if lat <= -90 {
		lat = -90 + 1e-10
	}

	y = int64((lat + 90.0) / 180.0 * float64(LatDivs))
	if y >= LatDivs {
		y = LatDivs - 1
	}
	w := rowWidth(y)
	x = int64((lon + 180.0) / 360.0 * float64(w))
	if x >= w {
		x = w - 1
	}
	if x < 0 {
		x = 0
	}
	return y, x, nil
}

// encodeFromGrid encodes a (y, x) sinusoidal grid cell to an address.
// x wraps at the row boundary for row y.
func encodeFromGrid(y, x int64) (string, error) {
	y = clampY(y)
	x = wrapX(x, y)
	lat, lon := gridIndexToLatLon(rowStart(y) + x)
	return Encode(lat, lon)
}

// clampY clamps a latitude row index to [0, LatDivs-1].
func clampY(y int64) int64 {
	if y < 0 {
		return 0
	}
	if y >= LatDivs {
		return LatDivs - 1
	}
	return y
}

// wrapX wraps a longitude column index within the row boundary for row y.
func wrapX(x, y int64) int64 {
	w := rowWidth(y)
	return ((x % w) + w) % w
}
