package etak

import "math"

const earthRadiusM = 6_371_000.0 // mean Earth radius in metres

// destination returns the point reached by travelling distanceM metres from
// (lat, lon) along the given compass bearing (0=N, 90=E, 180=S, 270=W).
// Uses the spherical-Earth destination-point formula.
func destination(lat, lon, bearingDeg, distanceM float64) (float64, float64) {
	d := distanceM / earthRadiusM
	brng := bearingDeg * math.Pi / 180
	φ1 := lat * math.Pi / 180
	λ1 := lon * math.Pi / 180

	φ2 := math.Asin(math.Sin(φ1)*math.Cos(d) +
		math.Cos(φ1)*math.Sin(d)*math.Cos(brng))
	λ2 := λ1 + math.Atan2(
		math.Sin(brng)*math.Sin(d)*math.Cos(φ1),
		math.Cos(d)-math.Sin(φ1)*math.Sin(φ2),
	)

	// Normalise longitude to [-180, 180].
	outLat := φ2 * 180 / math.Pi
	outLon := math.Mod(λ2*180/math.Pi+540, 360) - 180
	return outLat, outLon
}

// bearingBetween returns the initial compass bearing (0–360°) from point A to
// point B along the great-circle route.
func bearingBetween(lat1, lon1, lat2, lon2 float64) float64 {
	φ1 := lat1 * math.Pi / 180
	φ2 := lat2 * math.Pi / 180
	Δλ := (lon2 - lon1) * math.Pi / 180

	x := math.Sin(Δλ) * math.Cos(φ2)
	y := math.Cos(φ1)*math.Sin(φ2) - math.Sin(φ1)*math.Cos(φ2)*math.Cos(Δλ)
	return math.Mod(math.Atan2(x, y)*180/math.Pi+360, 360)
}

// distanceM returns the great-circle distance in metres between two points
// using the Haversine formula.
func distanceM(lat1, lon1, lat2, lon2 float64) float64 {
	φ1 := lat1 * math.Pi / 180
	φ2 := lat2 * math.Pi / 180
	Δφ := (lat2 - lat1) * math.Pi / 180
	Δλ := (lon2 - lon1) * math.Pi / 180
	a := math.Sin(Δφ/2)*math.Sin(Δφ/2) +
		math.Cos(φ1)*math.Cos(φ2)*math.Sin(Δλ/2)*math.Sin(Δλ/2)
	return earthRadiusM * 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
}
