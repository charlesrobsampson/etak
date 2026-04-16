package etak

import "math"

// Direction constants.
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

// Step returns the address reached by travelling from addr on bearingDeg
// for distance in the given unit.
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
	ll, err := Decode(addr)
	if err != nil {
		return "", err
	}
	lat2, lon2 := destination(ll.Lat, ll.Lon, bearingDeg, distM)
	return Encode(lat2, lon2)
}

// Distance returns the great-circle distance between two addresses in the
// given unit.
func Distance(addr1, addr2, unit string) (float64, error) {
	if unit == "" {
		unit = "m"
	}
	ll1, err := Decode(addr1)
	if err != nil {
		return 0, err
	}
	ll2, err := Decode(addr2)
	if err != nil {
		return 0, err
	}
	return fromMetres(distanceM(ll1.Lat, ll1.Lon, ll2.Lat, ll2.Lon), unit)
}

// Bearing returns the initial compass bearing (0–360°) from addr1 to addr2.
func Bearing(addr1, addr2 string) (float64, error) {
	ll1, err := Decode(addr1)
	if err != nil {
		return 0, err
	}
	ll2, err := Decode(addr2)
	if err != nil {
		return 0, err
	}
	return bearingBetween(ll1.Lat, ll1.Lon, ll2.Lat, ll2.Lon), nil
}

// NeighborDirection names the 8 compass directions used by Neighbors.
type NeighborDirection int

const (
	DirN  NeighborDirection = iota // 0 North
	DirNE                          // 1 North-East
	DirE                           // 2 East
	DirSE                          // 3 South-East
	DirS                           // 4 South
	DirSW                          // 5 South-West
	DirW                           // 6 West
	DirNW                          // 7 North-West
)

// Neighbors fills out with the 8 addresses immediately adjacent to addr.
// The caller provides the [8]string output array.
//
// At the geographic poles the cardinal direction across the pole wraps to the
// antipodal longitude in the same polar row. Diagonal directions from the pole
// are taken from the nearest sub-polar row at the antipodal offset.
// A cell is never listed as its own neighbor.
func Neighbors(addr string, out *[8]string) error {
	ll, err := Decode(addr)
	if err != nil {
		return err
	}
	gp, err := decodeToGrid(addr)
	if err != nil {
		return err
	}
	y, x := gp.Y, gp.X
	lon := ll.Lon

	wCurrent := rowWidth(y)
	cellWidthDeg := 360.0 / float64(wCurrent)

	atNorthPole := y == LatDivs-1
	atSouthPole := y == 0

	dyArr := [8]int64{+1, +1, 0, -1, -1, -1, 0, +1}
	dxArr := [8]int64{0, +1, +1, +1, 0, -1, -1, -1}

	for dir := 0; dir < 8; dir++ {
		dy := dyArr[dir]
		dx := dxArr[dir]
		var ny int64
		var nx int64

		poleDir := (dy == 1 && atNorthPole) || (dy == -1 && atSouthPole)

		if dy == 0 {
			ny = y
			nx = wrapX(x+dx, y)
		} else if !poleDir {
			ny = clampY(y + dy)
			lonTarget := lon + float64(dx)*cellWidthDeg
			nx = lonToX(lonTarget, ny)
		} else {
			anti := antiLonFn(lon)
			if dx == 0 {
				ny = y
				nx = lonToX(anti, y)
			} else {
				ny = clampY(y - dy)
				lonTarget := anti + float64(dx)*cellWidthDeg
				nx = lonToX(lonTarget, ny)
			}
		}

		a, err := encodeFromGrid(ny, nx)
		if err != nil {
			return err
		}
		out[dir] = a
	}
	return nil
}

func lonToX(l float64, ny int64) int64 {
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

func antiLonFn(l float64) float64 {
	a := l + 180
	if a > 180 {
		a -= 360
	}
	return a
}

// GridStep returns the address reached by moving dNorth rows and dEast cells.
func GridStep(addr string, dNorth, dEast int64) (string, error) {
	ll, err := Decode(addr)
	if err != nil {
		return "", err
	}
	gp, err := decodeToGrid(addr)
	if err != nil {
		return "", err
	}
	y := gp.Y

	ny := clampY(y + dNorth)

	var nx int64
	if dNorth == 0 {
		nx = wrapX(gp.X+dEast, ny)
	} else {
		wCurrent := rowWidth(y)
		cellWidthDeg := 360.0 / float64(wCurrent)
		lonTarget := ll.Lon + float64(dEast)*cellWidthDeg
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

// BoundingBox returns the NW and SE corners of the rectangle containing all
// cells within radius of addr.
// Returns (BBox, error) — struct wraps the two corner strings.
func BoundingBox(addr string, radius float64, unit string) (BBox, error) {
	if unit == "" {
		unit = "m"
	}
	radiusM, err := toMetres(radius, unit)
	if err != nil {
		return BBox{}, err
	}
	ll, err := Decode(addr)
	if err != nil {
		return BBox{}, err
	}

	latN, _ := destination(ll.Lat, ll.Lon, North, radiusM)
	latS, _ := destination(ll.Lat, ll.Lon, South, radiusM)
	_, lonE := destination(ll.Lat, ll.Lon, East, radiusM)
	_, lonW := destination(ll.Lat, ll.Lon, West, radiusM)

	nw, err := Encode(latN, lonW)
	if err != nil {
		return BBox{}, err
	}
	se, err := Encode(latS, lonE)
	if err != nil {
		return BBox{}, err
	}
	return BBox{NW: nw, SE: se}, nil
}

// CellInfo describes the geographic properties of a single etak cell.
type CellInfo struct {
	Address string
	Lat     float64
	Lon     float64
	WidthM  float64
	HeightM float64
	AreaM2  float64
}

// CellSize returns the geographic dimensions of the cell at addr.
// Returns (CellInfo, error).
func CellSize(addr string) (CellInfo, error) {
	ll, err := Decode(addr)
	if err != nil {
		return CellInfo{}, err
	}

	heightM := math.Pi / float64(LatDivs) * earthRadiusM
	phi := ll.Lat * math.Pi / 180
	y2 := int64((ll.Lat + 90.0) / 180.0 * float64(LatDivs))
	if y2 >= LatDivs {
		y2 = LatDivs - 1
	}
	w2 := rowWidth(y2)
	widthM := 2 * math.Pi * earthRadiusM * math.Abs(math.Cos(phi)) / float64(w2)

	return CellInfo{
		Address: addr,
		Lat:     ll.Lat,
		Lon:     ll.Lon,
		WidthM:  widthM,
		HeightM: heightM,
		AreaM2:  widthM * heightM,
	}, nil
}

// Interpolate returns n evenly-spaced addresses along the great-circle from
// addr1 to addr2, including both endpoints. n must be >= 2.
func Interpolate(addr1, addr2 string, n int) ([]string, error) {
	if n < 2 {
		return nil, ErrInterpolateCount
	}
	ll1, err := Decode(addr1)
	if err != nil {
		return nil, err
	}
	ll2, err := Decode(addr2)
	if err != nil {
		return nil, err
	}

	totalM := distanceM(ll1.Lat, ll1.Lon, ll2.Lat, ll2.Lon)
	brng := bearingBetween(ll1.Lat, ll1.Lon, ll2.Lat, ll2.Lon)

	results := make([]string, n)
	for i := 0; i < n; i++ {
		frac := float64(i) / float64(n-1)
		lat, lon := destination(ll1.Lat, ll1.Lon, brng, totalM*frac)
		a, err := Encode(lat, lon)
		if err != nil {
			return nil, err
		}
		results[i] = a
	}
	return results, nil
}

// NavResult holds the north/south and east/west components of a route.
// NSMetres: positive = north, negative = south.
// EWMetres: positive = east,  negative = west.
type NavResult struct {
	NSMetres float64
	EWMetres float64
}

type NavResultResult struct {
	Val NavResult
	Err error
}

// Nav returns the N/S and E/W components (in metres) of the route from addr1 to addr2.
func Nav(addr1, addr2 string) (NavResult, error) {
	ll1, err := Decode(addr1)
	if err != nil {
		return NavResult{}, err
	}
	ll2, err := Decode(addr2)
	if err != nil {
		return NavResult{}, err
	}

	phi1 := ll1.Lat * math.Pi / 180
	phi2 := ll2.Lat * math.Pi / 180
	dl := (ll2.Lon - ll1.Lon) * math.Pi / 180

	x := math.Sin(dl) * math.Cos(phi2)
	y := math.Cos(phi1)*math.Sin(phi2) - math.Sin(phi1)*math.Cos(phi2)*math.Cos(dl)
	bearing := math.Atan2(x, y)

	dphi := (ll2.Lat - ll1.Lat) * math.Pi / 180
	a := math.Sin(dphi/2)*math.Sin(dphi/2) +
		math.Cos(phi1)*math.Cos(phi2)*math.Sin(dl/2)*math.Sin(dl/2)
	dist := earthRadiusM * 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return NavResult{
		NSMetres: dist * math.Cos(bearing),
		EWMetres: dist * math.Sin(bearing),
	}, nil
}
