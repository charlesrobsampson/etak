package etak

import "strings"

// units.go — distance unit conversion.
// switch is not supported in So; replaced with if/else if chains.

func toMetres(value float64, unit string) (float64, error) {
	f, err := unitFactor(unit)
	if err != nil {
		return 0, err
	}
	return value * f, nil
}

func fromMetres(metres float64, unit string) (float64, error) {
	f, err := unitFactor(unit)
	if err != nil {
		return 0, err
	}
	return metres / f, nil
}

// unitFactor returns the conversion factor from unit to metres.
// Uses if/else if instead of switch — switch is not supported in So.
func unitFactor(unit string) (float64, error) {
	u := strings.ToLower(strings.TrimSpace(unit))
	if u == "m" || u == "meter" || u == "metre" || u == "meters" || u == "metres" {
		return 1, nil
	}
	if u == "km" || u == "kilometer" || u == "kilometre" || u == "kilometers" || u == "kilometres" {
		return 1_000, nil
	}
	if u == "ft" || u == "foot" || u == "feet" {
		return 0.3048, nil
	}
	if u == "yd" || u == "yard" || u == "yards" {
		return 0.9144, nil
	}
	if u == "mi" || u == "mile" || u == "miles" {
		return 1_609.344, nil
	}
	if u == "nm" || u == "nmi" || u == "nauticalmile" || u == "nauticalmiles" {
		return 1_852, nil
	}
	return 0, ErrUnknownUnit
}
