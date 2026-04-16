package etak

import "fmt"

// Sentinel errors returned by Encode and Decode.
var (
	ErrLatOutOfRange = fmt.Errorf("etak: latitude must be in [-90, 90]")
	ErrLonOutOfRange = fmt.Errorf("etak: longitude must be in [-180, 180]")
	ErrWrongWordCount = fmt.Errorf("etak: address must contain exactly %d words", TotalWords)
)

// ErrUnknownWord is returned when Decode encounters a word not in the dictionary.
type ErrUnknownWord struct {
	Word string
}

func (e *ErrUnknownWord) Error() string {
	return fmt.Sprintf("etak: %q is not in the dictionary", e.Word)
}

// Navigation errors.
var (
	ErrBearingOutOfRange = fmt.Errorf("etak: bearing must be in [0, 360]")
	ErrInterpolateCount  = fmt.Errorf("etak: Interpolate requires n ≥ 2")
)

// Format conversion errors.
var (
	ErrInvalidPlusCode = fmt.Errorf("etak: invalid Plus Code format")
	ErrUTMOutOfRange   = fmt.Errorf("etak: UTM is undefined beyond ±84° latitude")
)
