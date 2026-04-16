package etak

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// UTM (Universal Transverse Mercator) coordinate support.
//
// UTM divides the world into 60 six-degree longitude zones numbered 1–60
// westward from 180°. Each zone uses a Transverse Mercator projection.
// Coordinates are expressed as easting (metres east of the zone's false
// origin) and northing (metres north of the equator, or south for the
// southern hemisphere with a 10,000,000 m false northing).
//
// This implementation uses the WGS84 ellipsoid (the same datum as GPS)
// and follows the series expansions in Snyder (1987), accurate to < 1 mm
// within each zone. Accuracy degrades beyond ±3° of the central meridian
// but remains usable across an entire 6° zone.
//
// Coordinate format accepted and produced:
//
//	"18N 583959E 4507351N"    — zone, hemisphere, easting, northing
//	"18N 583959 4507351"      — E/N suffixes optional on input
//
// The hemisphere letter is N (north) or S (south), not the MGRS latitude band.

// UTMCoord represents a UTM coordinate.
type UTMCoord struct {
	Zone       int     // 1–60
	Hemisphere byte    // 'N' or 'S'
	Easting    float64 // metres
	Northing   float64 // metres
}

// String formats the UTM coordinate in standard notation.
func (u UTMCoord) String() string {
	return fmt.Sprintf("%d%c %.0fE %.0fN", u.Zone, u.Hemisphere, u.Easting, u.Northing)
}

// WGS84 ellipsoid constants.
const (
	wgs84A  = 6_378_137.0           // semi-major axis (m)
	wgs84F  = 1.0 / 298.257223563   // flattening
	wgs84B  = wgs84A * (1 - wgs84F) // semi-minor axis (m)
	wgs84E2 = 2*wgs84F - wgs84F*wgs84F // first eccentricity squared
	wgs84EP2 = wgs84E2 / (1 - wgs84E2)  // second eccentricity squared
	utmK0   = 0.9996                // UTM scale factor
	utmE0   = 500_000.0             // false easting (m)
	utmN0S  = 10_000_000.0          // false northing for southern hemisphere (m)
)

// LatLonToUTM converts a WGS84 latitude and longitude to a UTM coordinate.
//
// Note: the UTM system is undefined at the poles (beyond ±84° latitude).
// Inputs outside this range return an error.
//
// Example:
//
//	utm, err := etak.LatLonToUTM(40.7128, -74.0060)
//	// utm.String() == "18N 583959E 4507351N"
func LatLonToUTM(lat, lon float64) (UTMCoord, error) {
	if lat < -80 || lat > 84 {
		return UTMCoord{}, fmt.Errorf("etak: UTM is undefined beyond ±84° latitude (got %.4f)", lat)
	}
	if lon < -180 || lon > 180 {
		return UTMCoord{}, ErrLonOutOfRange
	}

	zone := utmZone(lon)
	lon0 := float64(6*(zone-1)-180+3) * math.Pi / 180 // central meridian

	φ := lat * math.Pi / 180
	dλ := lon*math.Pi/180 - lon0

	sinφ := math.Sin(φ)
	cosφ := math.Cos(φ)
	tanφ := math.Tan(φ)

	N := wgs84A / math.Sqrt(1-wgs84E2*sinφ*sinφ)
	T := tanφ * tanφ
	C := wgs84EP2 * cosφ * cosφ
	A := cosφ * dλ

	// Meridional arc from the equator (Snyder eq 3-21).
	M := meridionalArc(φ)

	easting := utmK0*N*(A+
		(1-T+C)*A*A*A/6+
		(5-18*T+T*T+72*C-58*wgs84EP2)*A*A*A*A*A/120) + utmE0

	northing := utmK0 * (M + N*tanφ*(A*A/2+
		(5-T+9*C+4*C*C)*A*A*A*A/24+
		(61-58*T+T*T+600*C-330*wgs84EP2)*A*A*A*A*A*A/720))

	hemi := byte('N')
	if lat < 0 {
		northing += utmN0S
		hemi = 'S'
	}

	return UTMCoord{Zone: zone, Hemisphere: hemi, Easting: easting, Northing: northing}, nil
}

// UTMToLatLon converts a UTM coordinate to WGS84 latitude and longitude.
//
// Example:
//
//	lat, lon, err := etak.UTMToLatLon(etak.UTMCoord{Zone: 18, Hemisphere: 'N', Easting: 583959, Northing: 4507351})
func UTMToLatLon(u UTMCoord) (lat, lon float64, err error) {
	if u.Zone < 1 || u.Zone > 60 {
		return 0, 0, fmt.Errorf("etak: UTM zone must be 1–60, got %d", u.Zone)
	}
	h := u.Hemisphere
	if h != 'N' && h != 'S' && h != 'n' && h != 's' {
		return 0, 0, fmt.Errorf("etak: UTM hemisphere must be N or S, got %q", h)
	}

	lon0 := float64(6*(u.Zone-1)-180+3) * math.Pi / 180

	x := u.Easting - utmE0
	y := u.Northing
	if u.Hemisphere == 'S' || u.Hemisphere == 's' {
		y -= utmN0S
	}

	// Footpoint latitude (Snyder eq 8-20).
	M := y / utmK0
	mu := M / (wgs84A * (1 - wgs84E2/4 - 3*wgs84E2*wgs84E2/64 - 5*wgs84E2*wgs84E2*wgs84E2/256))

	e1 := (1 - math.Sqrt(1-wgs84E2)) / (1 + math.Sqrt(1-wgs84E2))
	φ1 := mu +
		(3*e1/2-27*e1*e1*e1/32)*math.Sin(2*mu) +
		(21*e1*e1/16-55*e1*e1*e1*e1/32)*math.Sin(4*mu) +
		(151*e1*e1*e1/96)*math.Sin(6*mu) +
		(1097*e1*e1*e1*e1/512)*math.Sin(8*mu)

	N1 := wgs84A / math.Sqrt(1-wgs84E2*math.Sin(φ1)*math.Sin(φ1))
	T1 := math.Tan(φ1) * math.Tan(φ1)
	C1 := wgs84EP2 * math.Cos(φ1) * math.Cos(φ1)
	R1 := wgs84A * (1 - wgs84E2) / math.Pow(1-wgs84E2*math.Sin(φ1)*math.Sin(φ1), 1.5)
	D := x / (N1 * utmK0)

	φ := φ1 - (N1*math.Tan(φ1)/R1)*(D*D/2-
		(5+3*T1+10*C1-4*C1*C1-9*wgs84EP2)*D*D*D*D/24+
		(61+90*T1+298*C1+45*T1*T1-252*wgs84EP2-3*C1*C1)*D*D*D*D*D*D/720)

	λ := lon0 + (D-
		(1+2*T1+C1)*D*D*D/6+
		(5-2*C1+28*T1-3*C1*C1+8*wgs84EP2+24*T1*T1)*D*D*D*D*D/120)/math.Cos(φ1)

	lat = φ * 180 / math.Pi
	lon = λ * 180 / math.Pi
	return lat, lon, nil
}

// ParseUTM parses a UTM string in common notations:
//
//	"18N 583959E 4507351N"
//	"18N 583959 4507351"
//	"18 N 583959.5 4507351.0"
func ParseUTM(s string) (UTMCoord, error) {
	s = strings.TrimSpace(s)
	re := regexp.MustCompile(`(?i)^(\d{1,2})\s*([NS])\s+([\d.]+)\s*[EW]?\s+([\d.]+)\s*[NS]?$`)
	m := re.FindStringSubmatch(s)
	if m == nil {
		return UTMCoord{}, fmt.Errorf("etak: cannot parse UTM %q — expected format: \"18N 583959 4507351\"", s)
	}
	zone, _ := strconv.Atoi(m[1])
	if zone < 1 || zone > 60 {
		return UTMCoord{}, fmt.Errorf("etak: UTM zone %d out of range 1–60", zone)
	}
	hemi := strings.ToUpper(m[2])[0]
	e, _ := strconv.ParseFloat(m[3], 64)
	n, _ := strconv.ParseFloat(m[4], 64)
	return UTMCoord{Zone: zone, Hemisphere: hemi, Easting: e, Northing: n}, nil
}

// UTMToAddress converts a UTM coordinate to a etak address.
//
// Example:
//
//	addr, err := etak.UTMToAddress(etak.UTMCoord{Zone: 18, Hemisphere: 'N', Easting: 583959, Northing: 4507351})
func UTMToAddress(u UTMCoord) (string, error) {
	lat, lon, err := UTMToLatLon(u)
	if err != nil {
		return "", err
	}
	return Encode(lat, lon)
}

// AddressToUTM converts a etak address to a UTM coordinate.
//
// Example:
//
//	utm, err := etak.AddressToUTM("slam.annoy.brim.polar")
func AddressToUTM(addr string) (UTMCoord, error) {
	lat, lon, err := Decode(addr)
	if err != nil {
		return UTMCoord{}, err
	}
	return LatLonToUTM(lat, lon)
}

// IsUTM reports whether s looks like a UTM coordinate string.
func IsUTM(s string) bool {
	re := regexp.MustCompile(`(?i)^\d{1,2}\s*[NS]\s+[\d.]+\s*[EW]?\s+[\d.]+`)
	return re.MatchString(strings.TrimSpace(s))
}

// utmZone returns the UTM zone number for a given longitude.
func utmZone(lon float64) int {
	z := int((lon+180)/6) + 1
	if z > 60 {
		z = 60
	}
	return z
}

// meridionalArc computes the meridional arc distance from the equator to
// latitude φ (radians) using the WGS84 ellipsoid (Snyder eq 3-21).
func meridionalArc(φ float64) float64 {
	e2 := wgs84E2
	return wgs84A * ((1-e2/4-3*e2*e2/64-5*e2*e2*e2/256)*φ -
		(3*e2/8+3*e2*e2/32+45*e2*e2*e2/1024)*math.Sin(2*φ) +
		(15*e2*e2/256+45*e2*e2*e2/1024)*math.Sin(4*φ) -
		(35*e2*e2*e2/3072)*math.Sin(6*φ))
}
