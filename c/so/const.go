// Package etak implements 4-word geographic address encoding for embedded targets.
// This is the So-compatible (Solod) port — valid Go that translates to C11.
//
// Key differences from the main etak Go package:
//   - math/big replaced by mulmod() for shuffle arithmetic
//   - map[string]int64 replaced by linear scan for word lookup
//   - regexp replaced by manual parser in ParseUTM
//   - sync.Pool removed (not needed without big.Int)
//   - FuzzySearch excluded (not needed on embedded targets)
//   - Interpolate uses a caller-provided [n]string approach (no dynamic slice)
//
// All encoding output is identical to the main package for all inputs.
package etak

import "math"

// ── Grid constants ────────────────────────────────────────────────────────────

const (
	// DictSize is the number of words in the dictionary.
	DictSize = 3000

	// TotalWords is the number of words in each address.
	TotalWords = 4

	// LatDivs is the number of latitude rows in the sinusoidal grid.
	// Derivation: LatDivs = floor(sqrt(π * 3000^4 / 4)) = 7,976,042
	LatDivs = 7_976_042

	// LonDivsEq is the number of longitude cells in an equatorial row.
	// Each row at latitude φ has floor(LonDivsEq * cos(φ)) cells.
	LonDivsEq = 15_952_084

	// TotalCombos = 3000^4 = 81,000,000,000,000. Fits in int64.
	TotalCombos = int64(81_000_000_000_000)

	// ShufflePrime scatters adjacent grid indices into distant word combos.
	// Must be coprime with TotalCombos. (3000^4 = 2^12·3^4·5^12)
	ShufflePrime = int64(1_711_123_301)

	// ShuffleInv is the modular inverse of ShufflePrime mod TotalCombos.
	// (ShufflePrime * ShuffleInv) % TotalCombos == 1
	ShuffleInv = int64(47_481_854_766_701)
)

// gridFactor = LonDivsEq * LatDivs / π — used by rowStart() for O(1) lookup.
const gridFactor = float64(LonDivsEq) * float64(LatDivs) / math.Pi

// earthRadiusM is the mean Earth radius in metres.
const earthRadiusM = 6_371_000.0

// ── Address length ────────────────────────────────────────────────────────────

// AddrLen is the maximum length of an encoded address including null terminator.
// Worst case: 7+1+7+1+7+1+7 = 31 chars + '\0' = 32 bytes.
const AddrLen = 32
