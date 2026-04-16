package etak

import (
	"math"
	"math/big"
	"strings"
	"sync"
)

// bigIntPool recycles big.Int temporaries to reduce GC pressure during
// high-throughput fuzzy searches (which call decodeIndices ~700 times per query).
var bigIntPool = sync.Pool{
	New: func() any { return new(big.Int) },
}

func getBig() *big.Int  { return bigIntPool.Get().(*big.Int) }
func putBig(b *big.Int) { bigIntPool.Put(b) }

// wordIndex maps each dictionary word to its position in Words[].
// Built once at init time; used by Decode and FuzzySearch.
var wordIndex = make(map[string]int64, DictSize)

func init() {
	for i, w := range Words {
		wordIndex[w] = int64(i)
	}
}

// Decode converts a 4-word address back into latitude and longitude.
//
// The address is case-insensitive and accepts ".", "-", "_", or " " as
// word separators. Returns an error if the address is malformed or
// contains words not in the dictionary.
//
// The returned coordinates are the centre of the encoded cell.
func Decode(address string) (lat, lon float64, err error) {
	parts := strings.FieldsFunc(strings.ToLower(address), isSeparator)
	if len(parts) != TotalWords {
		return 0, 0, ErrWrongWordCount
	}

	// Reconstruct the shuffled index in big.Int to avoid int64 overflow.
	// 3000^4 = 81 trillion, which exceeds int64's max of ~9.2 trillion.
	shuffled := new(big.Int)
	for _, word := range parts {
		idx, ok := wordIndex[word]
		if !ok {
			return 0, 0, &ErrUnknownWord{Word: word}
		}
		shuffled.Mul(shuffled, dictSizeBig)
		shuffled.Add(shuffled, big.NewInt(idx))
	}

	// Unshuffle: multiply by the modular inverse of ShufflePrime.
	unshuffled := new(big.Int).Mul(shuffled, shuffleInvBig)
	unshuffled.Mod(unshuffled, totalCombosBig)

	lat, lon = gridIndexToLatLon(unshuffled.Int64())
	return lat, lon, nil
}

// gridIndexToLatLon converts a flat sinusoidal grid index to lat/lon degrees.
// This is the inverse of the encode grid math.
func gridIndexToLatLon(gridIndex int64) (lat, lon float64) {
	// Estimate y from the inverse sine-integral formula:
	//   row_start(y) ≈ GridFactor * (sin(φ_bottom(y)) + 1)
	//   sin(φ_bottom(y)) = gridIndex / GridFactor - 1
	sinPhi := float64(gridIndex)/GridFactor - 1
	if sinPhi > 1 {
		sinPhi = 1
	}
	if sinPhi < -1 {
		sinPhi = -1
	}
	phiApprox := math.Asin(sinPhi)
	y := int64((phiApprox + math.Pi/2) * float64(LatDivs) / math.Pi)

	// The estimate is exact in practice (verified: 0 row error across all
	// latitudes), but clamp and do one guard check for safety.
	if y >= LatDivs {
		y = LatDivs - 1
	}
	if y < 0 {
		y = 0
	}

	// Ensure row_start(y) <= gridIndex < row_start(y+1).
	for y > 0 && rowStart(y) > gridIndex {
		y--
	}
	for y < LatDivs-1 && rowStart(y+1) <= gridIndex {
		y++
	}

	// Column within row.
	x := gridIndex - rowStart(y)
	w := rowWidth(y)
	if x >= w {
		x = w - 1
	}

	// Return the centre of the cell.
	phiCenter := -math.Pi/2 + (float64(y)+0.5)*math.Pi/float64(LatDivs)
	lat = phiCenter * 180.0 / math.Pi
	lon = ((float64(x)+0.5)/float64(w))*360.0 - 180.0
	return
}

// isSeparator reports whether r is an accepted word separator.
func isSeparator(r rune) bool {
	return r == '.' || r == '-' || r == '_' || r == ' '
}

// decodeIndices converts four dictionary word indices directly into lat/lon,
// bypassing string parsing. Used internally by FuzzySearch for speed.
// Reuses big.Int values from a sync.Pool to minimise allocations.
func decodeIndices(idxs [TotalWords]int64) (lat, lon float64) {
	shuffled := getBig()
	defer putBig(shuffled)
	shuffled.SetInt64(0)

	tmp := getBig()
	defer putBig(tmp)

	for _, idx := range idxs {
		shuffled.Mul(shuffled, dictSizeBig)
		tmp.SetInt64(idx)
		shuffled.Add(shuffled, tmp)
	}

	// Unshuffle in-place.
	shuffled.Mul(shuffled, shuffleInvBig)
	shuffled.Mod(shuffled, totalCombosBig)

	lat, lon = gridIndexToLatLon(shuffled.Int64())
	return
}
