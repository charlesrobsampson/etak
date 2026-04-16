package etak

import (
	"math"
	"strconv"
	"strings"
)

// UTM (Universal Transverse Mercator) coordinate support.
// UTMToLatLon returns (LatLon, error) — struct replaces 3-value return.
// LatLonToUTM, ParseUTM, AddressToUTM return (UTMCoord, error).
// ParseUTM uses a manual parser — regexp is not available in So.

// UTMCoord represents a UTM coordinate.
type UTMCoord struct {
	Zone       int64
	Hemisphere byte // 'N' or 'S'
	Easting    float64
	Northing   float64
}

// WGS84 ellipsoid constants.
const (
	wgs84A   = 6_378_137.0
	wgs84F   = 1.0 / 298.257223563
	wgs84E2  = 2*wgs84F - wgs84F*wgs84F
	wgs84EP2 = wgs84E2 / (1 - wgs84E2)
	utmK0    = 0.9996
	utmE0    = 500_000.0
	utmN0S   = 10_000_000.0
)

// meridionalArc computes the meridional arc from equator to phi (radians).
func meridionalArc(phi float64) float64 {
	e2 := wgs84E2
	return wgs84A * ((1-e2/4-3*e2*e2/64-5*e2*e2*e2/256)*phi -
		(3*e2/8+3*e2*e2/32+45*e2*e2*e2/1024)*math.Sin(2*phi) +
		(15*e2*e2/256+45*e2*e2*e2/1024)*math.Sin(4*phi) -
		(35*e2*e2*e2/3072)*math.Sin(6*phi))
}

// LatLonToUTM converts WGS84 lat/lon to UTM.
// Returns (UTMCoord, error).
func LatLonToUTM(lat, lon float64) (UTMCoord, error) {
	if lat < -80 || lat > 84 {
		return UTMCoord{}, ErrUTMOutOfRange
	}
	if lon < -180 || lon > 180 {
		return UTMCoord{}, ErrLonOutOfRange
	}

	zone := int64((lon+180)/6) + 1
	lon0 := float64(6*(zone-1)-180+3) * math.Pi / 180

	phi := lat * math.Pi / 180
	dLambda := lon*math.Pi/180 - lon0
	sinPhi := math.Sin(phi)
	cosPhi := math.Cos(phi)
	tanPhi := math.Tan(phi)

	N := wgs84A / math.Sqrt(1-wgs84E2*sinPhi*sinPhi)
	T := tanPhi * tanPhi
	C := wgs84EP2 * cosPhi * cosPhi
	A := cosPhi * dLambda
	M := meridionalArc(phi)

	easting := utmK0*N*(A+
		(1-T+C)*A*A*A/6+
		(5-18*T+T*T+72*C-58*wgs84EP2)*A*A*A*A*A/120) + utmE0

	northing := utmK0 * (M + N*tanPhi*(A*A/2+
		(5-T+9*C+4*C*C)*A*A*A*A/24+
		(61-58*T+T*T+600*C-330*wgs84EP2)*A*A*A*A*A*A/720))

	hemi := byte('N')
	if lat < 0 {
		northing += utmN0S
		hemi = 'S'
	}
	return UTMCoord{Zone: zone, Hemisphere: hemi, Easting: easting, Northing: northing}, nil
}

// UTMToLatLon converts a UTM coordinate to WGS84 lat/lon.
// Returns (LatLon, error) — struct replaces the 3-value (float64, float64, error) return.
func UTMToLatLon(u UTMCoord) (LatLon, error) {
	if u.Zone < 1 || u.Zone > 60 {
		return LatLon{}, ErrUTMParse
	}

	lon0 := float64(6*(u.Zone-1)-180+3) * math.Pi / 180
	x := u.Easting - utmE0
	y := u.Northing
	if u.Hemisphere == 'S' || u.Hemisphere == 's' {
		y -= utmN0S
	}

	M := y / utmK0
	mu := M / (wgs84A * (1 - wgs84E2/4 - 3*wgs84E2*wgs84E2/64 - 5*wgs84E2*wgs84E2*wgs84E2/256))

	e1 := (1 - math.Sqrt(1-wgs84E2)) / (1 + math.Sqrt(1-wgs84E2))
	phi1 := mu +
		(3*e1/2-27*e1*e1*e1/32)*math.Sin(2*mu) +
		(21*e1*e1/16-55*e1*e1*e1*e1/32)*math.Sin(4*mu) +
		(151*e1*e1*e1/96)*math.Sin(6*mu) +
		(1097*e1*e1*e1*e1/512)*math.Sin(8*mu)

	N1 := wgs84A / math.Sqrt(1-wgs84E2*math.Sin(phi1)*math.Sin(phi1))
	T1 := math.Tan(phi1) * math.Tan(phi1)
	C1 := wgs84EP2 * math.Cos(phi1) * math.Cos(phi1)
	R1 := wgs84A * (1 - wgs84E2) / math.Pow(1-wgs84E2*math.Sin(phi1)*math.Sin(phi1), 1.5)
	D := x / (N1 * utmK0)

	phi := phi1 - (N1*math.Tan(phi1)/R1)*(D*D/2-
		(5+3*T1+10*C1-4*C1*C1-9*wgs84EP2)*D*D*D*D/24+
		(61+90*T1+298*C1+45*T1*T1-252*wgs84EP2-3*C1*C1)*D*D*D*D*D*D/720)

	lambda := lon0 + (D-
		(1+2*T1+C1)*D*D*D/6+
		(5-2*C1+28*T1-3*C1*C1+8*wgs84EP2+24*T1*T1)*D*D*D*D*D/120)/math.Cos(phi1)

	return LatLon{
		Lat: phi * 180 / math.Pi,
		Lon: lambda * 180 / math.Pi,
	}, nil
}

// ParseUTM parses a UTM string without regexp.
// Accepts: "18N 583959E 4507351N", "18N 583959 4507351", "18 N 583959.5 4507351"
func ParseUTM(s string) (UTMCoord, error) {
	s = strings.TrimSpace(s)

	// Consume zone digits.
	i := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	if i == 0 || i > 2 {
		return UTMCoord{}, ErrUTMParse
	}
	zone, err := strconv.ParseInt(s[:i], 10, 64)
	if err != nil || zone < 1 || zone > 60 {
		return UTMCoord{}, ErrUTMParse
	}
	s = strings.TrimSpace(s[i:])

	// Consume hemisphere letter.
	if len(s) == 0 {
		return UTMCoord{}, ErrUTMParse
	}
	hemi := s[0]
	if hemi != 'N' && hemi != 'S' && hemi != 'n' && hemi != 's' {
		return UTMCoord{}, ErrUTMParse
	}
	if hemi >= 'a' {
		hemi -= 32
	}
	s = strings.TrimSpace(s[1:])

	// Consume easting.
	j := 0
	for j < len(s) && (s[j] == '.' || (s[j] >= '0' && s[j] <= '9')) {
		j++
	}
	if j == 0 {
		return UTMCoord{}, ErrUTMParse
	}
	easting, err := strconv.ParseFloat(s[:j], 64)
	if err != nil {
		return UTMCoord{}, ErrUTMParse
	}
	s = strings.TrimSpace(s[j:])
	if len(s) > 0 && (s[0] == 'E' || s[0] == 'e') {
		s = strings.TrimSpace(s[1:])
	}

	// Consume northing.
	k := 0
	for k < len(s) && (s[k] == '.' || (s[k] >= '0' && s[k] <= '9')) {
		k++
	}
	if k == 0 {
		return UTMCoord{}, ErrUTMParse
	}
	northing, err := strconv.ParseFloat(s[:k], 64)
	if err != nil {
		return UTMCoord{}, ErrUTMParse
	}

	return UTMCoord{Zone: zone, Hemisphere: hemi, Easting: easting, Northing: northing}, nil
}

// IsUTM reports whether s looks like a UTM coordinate string.
func IsUTM(s string) bool {
	_, err := ParseUTM(s)
	return err == nil
}

// AddressToUTM converts an etak address to UTM.
func AddressToUTM(addr string) (UTMCoord, error) {
	ll, err := Decode(addr)
	if err != nil {
		return UTMCoord{}, err
	}
	return LatLonToUTM(ll.Lat, ll.Lon)
}

// UTMToAddress converts a UTM coordinate to an etak address.
func UTMToAddress(u UTMCoord) (string, error) {
	ll, err := UTMToLatLon(u)
	if err != nil {
		return "", err
	}
	return Encode(ll.Lat, ll.Lon)
}
