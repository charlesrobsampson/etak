package etak

import (
	"fmt"
	"strings"
)

// toMetres converts a distance value in the given unit to metres.
// Accepted unit strings (case-insensitive):
//
//	Metric:   m, meter, metre, meters, metres
//	          km, kilometer, kilometre, kilometers, kilometres
//	Imperial: ft, foot, feet
//	          yd, yard, yards
//	          mi, mile, miles
//	Nautical: nm, nmi, nauticalmile, nauticalmiles
func toMetres(value float64, unit string) (float64, error) {
	factor, err := unitFactor(unit)
	if err != nil {
		return 0, err
	}
	return value * factor, nil
}

// unitFactor returns the conversion factor from the given unit to metres.
func unitFactor(unit string) (float64, error) {
	switch strings.ToLower(strings.TrimSpace(unit)) {
	case "m", "meter", "metre", "meters", "metres":
		return 1, nil
	case "km", "kilometer", "kilometre", "kilometers", "kilometres":
		return 1_000, nil
	case "ft", "foot", "feet":
		return 0.3048, nil
	case "yd", "yard", "yards":
		return 0.9144, nil
	case "mi", "mile", "miles":
		return 1_609.344, nil
	case "nm", "nmi", "nauticalmile", "nauticalmiles":
		return 1_852, nil
	default:
		return 0, fmt.Errorf("etak: unknown unit %q — accepted: m, km, ft, yd, mi, nm", unit)
	}
}

// fromMetres converts a distance in metres to the given output unit.
func fromMetres(metres float64, unit string) (float64, error) {
	factor, err := unitFactor(unit)
	if err != nil {
		return 0, err
	}
	return metres / factor, nil
}
