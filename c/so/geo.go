package etak

import "math"

// geo.go — spherical Earth navigation primitives.
// All functions return at most two values — fully So-compatible as-is.


// destination returns the point reached by travelling distM metres from
// (lat, lon) on bearing bearingDeg. Returns (lat, lon) as (T1, T2).
func destination(lat, lon, bearingDeg, distM float64) (float64, float64) {
	d := distM / earthRadiusM
	brng := bearingDeg * math.Pi / 180
	phi1 := lat * math.Pi / 180
	lam1 := lon * math.Pi / 180

	phi2 := math.Asin(math.Sin(phi1)*math.Cos(d) +
		math.Cos(phi1)*math.Sin(d)*math.Cos(brng))
	lam2 := lam1 + math.Atan2(
		math.Sin(brng)*math.Sin(d)*math.Cos(phi1),
		math.Cos(d)-math.Sin(phi1)*math.Sin(phi2),
	)

	outLat := phi2 * 180 / math.Pi
	outLon := math.Mod(lam2*180/math.Pi+540, 360) - 180
	return outLat, outLon
}

// bearingBetween returns the initial compass bearing (0–360°) from A to B.
func bearingBetween(lat1, lon1, lat2, lon2 float64) float64 {
	phi1 := lat1 * math.Pi / 180
	phi2 := lat2 * math.Pi / 180
	dl := (lon2 - lon1) * math.Pi / 180
	x := math.Sin(dl) * math.Cos(phi2)
	y := math.Cos(phi1)*math.Sin(phi2) - math.Sin(phi1)*math.Cos(phi2)*math.Cos(dl)
	return math.Mod(math.Atan2(x, y)*180/math.Pi+360, 360)
}

// distanceM returns the great-circle distance in metres between two points.
func distanceM(lat1, lon1, lat2, lon2 float64) float64 {
	phi1 := lat1 * math.Pi / 180
	phi2 := lat2 * math.Pi / 180
	dphi := (lat2 - lat1) * math.Pi / 180
	dl := (lon2 - lon1) * math.Pi / 180
	a := math.Sin(dphi/2)*math.Sin(dphi/2) +
		math.Cos(phi1)*math.Cos(phi2)*math.Sin(dl/2)*math.Sin(dl/2)
	return earthRadiusM * 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
}
