package etak

import "solod.dev/so/errors"

// errors.go defines the sentinel errors for the etak So module.
//
// So only supports package-level sentinel errors created with errors.New.
// Dynamic errors (fmt.Errorf, errors wrapping) are not supported.
// Errors are compared with == (pointer equality, O(1)).

var (
	ErrLatOutOfRange     = errors.New("etak: latitude must be in [-90, 90]")
	ErrLonOutOfRange     = errors.New("etak: longitude must be in [-180, 180]")
	ErrWrongWordCount    = errors.New("etak: address must contain exactly 4 words")
	ErrUnknownWord       = errors.New("etak: unknown word in address")
	ErrBearingOutOfRange = errors.New("etak: bearing must be in [0, 360]")
	ErrInterpolateCount  = errors.New("etak: Interpolate requires n >= 2")
	ErrInvalidPlusCode   = errors.New("etak: invalid Plus Code")
	ErrUTMOutOfRange     = errors.New("etak: UTM undefined beyond +/-84 degrees latitude")
	ErrUTMParse          = errors.New("etak: cannot parse UTM string")
	ErrUnknownUnit       = errors.New("etak: unknown distance unit")
)
