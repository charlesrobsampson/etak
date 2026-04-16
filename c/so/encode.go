package etak

import "math"

// rowWidth returns the number of longitude cells in sinusoidal grid row y.
// Uses the latitude of the row's centre for the cosine calculation.
func rowWidth(y int64) int64 {
	phiCenter := -math.Pi/2 + (float64(y)+0.5)*math.Pi/float64(LatDivs)
	w := int64(float64(LonDivsEq) * math.Cos(phiCenter))
	if w < 1 {
		return 1
	}
	return w
}

// rowStart returns the cumulative cell count for all rows before row y.
// Uses the sine-integral formula for O(1) computation:
//
//	row_start(y) = floor(gridFactor * (sin(φ_bottom(y)) + 1))
func rowStart(y int64) int64 {
	if y == 0 {
		return 0
	}
	phiBottom := -math.Pi/2 + float64(y)*math.Pi/float64(LatDivs)
	return int64(gridFactor * (math.Sin(phiBottom) + 1))
}

// Encode converts a latitude/longitude to a 4-word etak address.
//
// Uses a sinusoidal equal-area grid: every cell covers ~6.3 m² (~2.51 m per
// side) regardless of latitude. Output is identical to the main Go package.
func Encode(lat, lon float64) (string, error) {
	if lat < -90 || lat > 90 {
		return "", ErrLatOutOfRange
	}
	if lon < -180 || lon > 180 {
		return "", ErrLonOutOfRange
	}

	// Clamp poles away from the singularity.
	if lat >= 90 {
		lat = 90 - 1e-10
	}
	if lat <= -90 {
		lat = -90 + 1e-10
	}

	// Row index — equidistant in latitude degrees.
	y := int64((lat + 90.0) / 180.0 * float64(LatDivs))
	if y >= LatDivs {
		y = LatDivs - 1
	}

	// Column index within the sinusoidal row.
	w := rowWidth(y)
	x := int64((lon + 180.0) / 360.0 * float64(w))
	if x >= w {
		x = w - 1
	}
	if x < 0 {
		x = 0
	}

	gridIndex := rowStart(y) + x

	// Shuffle: mulmod replaces math/big. Same mathematical result.
	shuffled := mulmod(gridIndex, ShufflePrime, TotalCombos)

	// Decompose into 4 base-3000 digits, most-significant first.
	var parts [TotalWords]string
	for i := TotalWords - 1; i >= 0; i-- {
		parts[i] = words[shuffled%DictSize]
		shuffled /= DictSize
	}

	return parts[0] + "." + parts[1] + "." + parts[2] + "." + parts[3], nil
}
