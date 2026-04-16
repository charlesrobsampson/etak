package etak

// types.go defines the result structs required by Solod's two-value return rule.
//
// So supports two multi-return patterns:
//   (T, error) — requires a {T}Result struct with fields: val T; err error
//   (T1, T2)   — two non-error values, no struct needed
//
// All three-value returns (e.g. float64, float64, error) are replaced by a
// single struct carrying both values, returned as (Struct, error).

// LatLon holds a geographic coordinate pair.
// Used wherever the main package returns (float64, float64) with an error.
type LatLon struct {
	Lat float64
	Lon float64
}

// LatLonResult is the So result wrapper for functions returning (LatLon, error).
type LatLonResult struct {
	val LatLon
	err error
}

// GridPos holds a sinusoidal grid cell position (row y, column x).
// Used by decodeToGrid.
type GridPos struct {
	Y int64
	X int64
}

// GridPosResult is the So result wrapper for functions returning (GridPos, error).
type GridPosResult struct {
	val GridPos
	err error
}

// BBox holds the NW and SE corner addresses of a bounding box.
// Used by BoundingBox.
type BBox struct {
	NW string
	SE string
}

// BBoxResult is the So result wrapper for functions returning (BBox, error).
type BBoxResult struct {
	val BBox
	err error
}

// CellInfoResult is the So result wrapper for CellSize.
type CellInfoResult struct {
	val CellInfo
	err error
}

// UTMCoordResult is the So result wrapper for UTM functions.
type UTMCoordResult struct {
	val UTMCoord
	err error
}
