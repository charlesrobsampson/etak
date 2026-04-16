package etak

import "math"

// NavResult holds the north-south and east-west components of the route
// from one etak address to another.
//
// The components are derived by projecting the great-circle bearing and
// distance onto orthogonal N/S and E/W axes:
//
//	NSMetres = distance * cos(bearing)   // +north, −south
//	EWMetres = distance * sin(bearing)   // +east,  −west
//
// This decomposition is exact on a sphere. Sequential navigation (step north
// then step east) introduces a small reconstruction error due to Earth's
// curvature: ~7 m over 140 km (0.005%), negligible for etak-scale use.
type NavResult struct {
	NSMetres float64 // Positive = north, negative = south.
	EWMetres float64 // Positive = east,  negative = west.
}

// NSDirection returns "north" or "south" depending on the sign of NSMetres.
func (r NavResult) NSDirection() string {
	if r.NSMetres >= 0 {
		return "north"
	}
	return "south"
}

// EWDirection returns "east" or "west" depending on the sign of EWMetres.
func (r NavResult) EWDirection() string {
	if r.EWMetres >= 0 {
		return "east"
	}
	return "west"
}

// NSCompass returns "N" or "S".
func (r NavResult) NSCompass() string {
	if r.NSMetres >= 0 {
		return "N"
	}
	return "S"
}

// EWCompass returns "E" or "W".
func (r NavResult) EWCompass() string {
	if r.EWMetres >= 0 {
		return "E"
	}
	return "W"
}

// Nav returns the north-south and east-west components (in metres) of the
// route from addr1 to addr2.
//
// Example:
//
//	result, err := etak.Nav("london.addr.here.word", "paris.addr.here.word")
//	fmt.Printf("%.0f m %s, %.0f m %s\n",
//	    math.Abs(result.NSMetres), result.NSDirection(),
//	    math.Abs(result.EWMetres), result.EWDirection())
func Nav(addr1, addr2 string) (NavResult, error) {
	lat1, lon1, err := Decode(addr1)
	if err != nil {
		return NavResult{}, err
	}
	lat2, lon2, err := Decode(addr2)
	if err != nil {
		return NavResult{}, err
	}
	return navFromCoords(lat1, lon1, lat2, lon2), nil
}

// NavInUnit returns the nav components converted to the given distance unit.
// See Nav for details. Accepted units: m, km, ft, yd, mi, nm.
func NavInUnit(addr1, addr2, unit string) (NavResult, error) {
	if unit == "" {
		unit = "m"
	}
	r, err := Nav(addr1, addr2)
	if err != nil {
		return NavResult{}, err
	}
	factor, err := unitFactor(unit)
	if err != nil {
		return NavResult{}, err
	}
	return NavResult{
		NSMetres: r.NSMetres / factor,
		EWMetres: r.EWMetres / factor,
	}, nil
}

// navFromCoords computes the nav decomposition from raw coordinates.
func navFromCoords(lat1, lon1, lat2, lon2 float64) NavResult {
	phi1 := lat1 * math.Pi / 180
	phi2 := lat2 * math.Pi / 180
	dl := (lon2 - lon1) * math.Pi / 180

	// Great-circle bearing (radians, 0 = north, clockwise).
	x := math.Sin(dl) * math.Cos(phi2)
	y := math.Cos(phi1)*math.Sin(phi2) - math.Sin(phi1)*math.Cos(phi2)*math.Cos(dl)
	bearing := math.Atan2(x, y)

	// Great-circle distance (metres).
	dphi := (lat2 - lat1) * math.Pi / 180
	a := math.Sin(dphi/2)*math.Sin(dphi/2) +
		math.Cos(phi1)*math.Cos(phi2)*math.Sin(dl/2)*math.Sin(dl/2)
	dist := earthRadiusM * 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return NavResult{
		NSMetres: dist * math.Cos(bearing),
		EWMetres: dist * math.Sin(bearing),
	}
}
