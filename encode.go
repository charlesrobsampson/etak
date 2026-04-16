package etak

import (
	"math"
	"math/big"
	"strings"
)

const (
	// DictSize is the number of words in the dictionary.
	DictSize = 3000

	// TotalWords is the number of words in each address.
	TotalWords = 4

	// LatDivs is the number of latitude rows in the sinusoidal grid.
	// Chosen so each cell has approximately equal area (~6.3 m²) everywhere.
	//
	// Derivation: we want 2*LatDivs*LonDivsEq/π = 3000^4 (total combos),
	// with LonDivsEq = 2*LatDivs for square cells at the equator.
	// → LatDivs = floor(sqrt(π * 3000^4 / 4)) = 7,976,042
	LatDivs = 7_976_042

	// LonDivsEq is the number of longitude cells in an equatorial row.
	// Each row at latitude φ has floor(LonDivsEq * cos(φ)) cells, giving
	// near-constant physical cell width (~2.51 m) at all latitudes.
	LonDivsEq = 15_952_084

	// TotalCombosStr is 3000^4 as a decimal string.
	TotalCombosStr = "81000000000000"

	// ShufflePrime scatters adjacent grid indices into very different word
	// combinations. Must be coprime with TotalCombos.
	// 3000^4 = 2^12 * 3^4 * 5^12; ShufflePrime shares none of these factors.
	ShufflePrime = 1_711_123_301

	// ShuffleInvStr is the modular inverse of ShufflePrime mod TotalCombos.
	// Satisfies: (ShufflePrime * ShuffleInv) % TotalCombos == 1
	// Computed via: pow(1_711_123_301, -1, 81_000_000_000_000)
	// Unchanged from equirectangular version — shuffle operates on the flat
	// grid index regardless of how that index is constructed.
	ShuffleInvStr = "47481854766701"
)

// GridFactor is LonDivsEq * (LatDivs / π), precomputed for row_start().
// row_start(y) = floor(GridFactor * (sin(φ_bottom(y)) + 1))
const GridFactor = float64(LonDivsEq) * float64(LatDivs) / math.Pi

// Precomputed big.Int constants — allocated once at init, reused on every call.
var (
	totalCombosBig  = new(big.Int)
	shufflePrimeBig = new(big.Int)
	shuffleInvBig   = new(big.Int)
	dictSizeBig     = big.NewInt(DictSize)
)

func init() {
	totalCombosBig.SetString(TotalCombosStr, 10)
	shufflePrimeBig.SetInt64(ShufflePrime)
	shuffleInvBig.SetString(ShuffleInvStr, 10)
}

// rowWidth returns the number of longitude cells in row y.
// Uses the latitude of the row's centre for the cosine calculation.
func rowWidth(y int64) int64 {
	// Centre latitude of row y (radians)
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
//	row_start(y) = floor(GridFactor * (sin(φ_bottom(y)) + 1))
//
// where φ_bottom(y) = -π/2 + y*π/LatDivs is the lower latitude of row y.
func rowStart(y int64) int64 {
	if y == 0 {
		return 0
	}
	phiBottom := -math.Pi/2 + float64(y)*math.Pi/float64(LatDivs)
	return int64(GridFactor * (math.Sin(phiBottom) + 1))
}

// Encode converts a latitude and longitude into a 4-word address using a
// sinusoidal equal-area grid. Every cell covers approximately 6.3 m² of
// Earth's surface regardless of latitude (~2.51 m per side).
//
// Lat must be in [-90, 90] and lon in [-180, 180].
// The returned address uses "." as word separator, e.g. "oak.river.stone.cloud".
func Encode(lat, lon float64) (string, error) {
	if lat < -90 || lat > 90 {
		return "", ErrLatOutOfRange
	}
	if lon < -180 || lon > 180 {
		return "", ErrLonOutOfRange
	}

	// Clamp poles — the topmost/bottommost row exists but the formula
	// needs lat strictly inside (-90, 90) for well-defined row centres.
	if lat >= 90 {
		lat = 90 - 1e-10
	}
	if lat <= -90 {
		lat = -90 + 1e-10
	}

	// Row index (equidistant in latitude).
	y := int64((lat + 90.0) / 180.0 * float64(LatDivs))
	if y >= LatDivs {
		y = LatDivs - 1
	}

	// Column index within row.
	w := rowWidth(y)
	x := int64((lon + 180.0) / 360.0 * float64(w))
	if x >= w {
		x = w - 1
	}
	if x < 0 {
		x = 0
	}

	gridIndex := rowStart(y) + x

	// Shuffle: multiply by ShufflePrime (mod TotalCombos) so neighbouring
	// locations get completely different word combinations.
	idxBig := big.NewInt(gridIndex)
	shuffled := new(big.Int).Mul(idxBig, shufflePrimeBig)
	shuffled.Mod(shuffled, totalCombosBig)

	// Decompose into 4 base-3000 digits (most-significant first).
	res := make([]string, TotalWords)
	tmp := new(big.Int)
	for i := TotalWords - 1; i >= 0; i-- {
		shuffled.DivMod(shuffled, dictSizeBig, tmp)
		res[i] = Words[tmp.Int64()]
	}

	return strings.Join(res, "."), nil
}
