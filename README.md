# etak

A Go package for encoding geographic coordinates as memorable 4-word addresses.

Named after *etak* — the Micronesian navigational concept where the navigator
considers themselves stationary and the world is described relative to them.
The entire ocean, memorized as a coordinate system centered on a person. A
fitting name for a tool that re-expresses raw coordinates as something
human-centered and memorable.

## Resolution

~3.1 m at the equator. 3000⁴ = 81 trillion unique addresses cover every
point on Earth's surface.

## Install

```bash
go get github.com/charlesrobsampson/etak
```

## Usage

```go
import "github.com/charlesrobsampson/etak"

// Encode coordinates
addr, err := etak.Encode(40.7128, -74.0060)
// addr == "slam.annoy.brim.polar"

// Decode back to coordinates
lat, lon, err := etak.Decode("slam.annoy.brim.polar")

// Fuzzy search — tolerates wrong word order and misheard words
results, err := etak.FuzzySearch("slm.anoy.brim.polr", math.NaN(), math.NaN(), 5)

// With a coarse location hint to narrow results
results, err := etak.FuzzySearch("slm.anoy.brim.polr", 40.7, -74.0, 5)

// Navigate — travel 500 m east
next, err := etak.Step("slam.annoy.brim.polar", 90, 500, "m")

// Distance between two addresses
d, err := etak.Distance("slam.annoy.brim.polar", "other.four.word.addr", "km")

// Bearing from one address to another
b, err := etak.Bearing("slam.annoy.brim.polar", "other.four.word.addr")

// 8 adjacent grid cells
neighbors, err := etak.Neighbors("slam.annoy.brim.polar")

// Format conversions
code, err := etak.AddressToPlusCode("slam.annoy.brim.polar")
utm, err  := etak.AddressToUTM("slam.annoy.brim.polar")
addr, err  = etak.PlusCodeToAddress("87G7PX7V+4J")
addr, err  = etak.UTMToAddress(etak.UTMCoord{Zone: 18, Hemisphere: 'N', Easting: 583959, Northing: 4507351})
```

## Accepted input formats (Decode)

```
etak address   slam.annoy.brim.polar   (. - _ or space as separator, case-insensitive)
Plus Code       87G7PX7V+4J
UTM             18N 583959E 4507351N
lat/lon         40.7128, -74.006
```

## CLI

The command-line tool for this package is **e4**:

```bash
go install github.com/charlesrobsampson/e4@latest
```

The CLI is named `e4` (short for etak, with the 4 referencing the four-word
encoding) for easy use at the terminal. See the
[e4 repository](https://github.com/charlesrobsampson/e4) for full usage.

## C library

An embedded-friendly single-header C port is included in `c/` for use with
ESP32-C6 and other microcontrollers via ESP-IDF. See [`c/README.md`](c/README.md).

## Supported units (Step, Distance)

`m`, `km`, `ft`, `yd`, `mi`, `nm`

## No external dependencies

The package has no external dependencies and works fully offline.
