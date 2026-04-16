#pragma once
#include "so/builtin/builtin.h"
#include "errors/errors.h"
#include "strconv/strconv.h"
#include "strings/strings.h"

// -- Types --

// NeighborDirection names the 8 compass directions used by Neighbors.
typedef so_int etak_NeighborDirection;

// CellInfo describes the geographic properties of a single etak cell.
typedef struct etak_CellInfo {
    so_String Address;
    double Lat;
    double Lon;
    double WidthM;
    double HeightM;
    double AreaM2;
} etak_CellInfo;

// NavResult holds the north/south and east/west components of a route.
// NSMetres: positive = north, negative = south.
// EWMetres: positive = east,  negative = west.
typedef struct etak_NavResult {
    double NSMetres;
    double EWMetres;
} etak_NavResult;

typedef struct etak_NavResultResult {
    etak_NavResult Val;
    so_Error Err;
} etak_NavResultResult;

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
typedef struct etak_LatLon {
    double Lat;
    double Lon;
} etak_LatLon;

// LatLonResult is the So result wrapper for functions returning (LatLon, error).
typedef struct etak_LatLonResult {
    etak_LatLon val;
    so_Error err;
} etak_LatLonResult;

// GridPos holds a sinusoidal grid cell position (row y, column x).
// Used by decodeToGrid.
typedef struct etak_GridPos {
    int64_t Y;
    int64_t X;
} etak_GridPos;

// GridPosResult is the So result wrapper for functions returning (GridPos, error).
typedef struct etak_GridPosResult {
    etak_GridPos val;
    so_Error err;
} etak_GridPosResult;

// BBox holds the NW and SE corner addresses of a bounding box.
// Used by BoundingBox.
typedef struct etak_BBox {
    so_String NW;
    so_String SE;
} etak_BBox;

// BBoxResult is the So result wrapper for functions returning (BBox, error).
typedef struct etak_BBoxResult {
    etak_BBox val;
    so_Error err;
} etak_BBoxResult;

// CellInfoResult is the So result wrapper for CellSize.
typedef struct etak_CellInfoResult {
    etak_CellInfo val;
    so_Error err;
} etak_CellInfoResult;

// UTMCoordResult is the So result wrapper for UTM functions.
typedef struct etak_UTMCoordResult {
    etak_UTMCoord val;
    so_Error err;
} etak_UTMCoordResult;

// UTM (Universal Transverse Mercator) coordinate support.
// UTMToLatLon returns (LatLon, error) — struct replaces 3-value return.
// LatLonToUTM, ParseUTM, AddressToUTM return (UTMCoord, error).
// ParseUTM uses a manual parser — regexp is not available in So.
// UTMCoord represents a UTM coordinate.
typedef struct etak_UTMCoord {
    int64_t Zone;
    so_byte Hemisphere;
    double Easting;
    double Northing;
} etak_UTMCoord;

// -- Variables and constants --

// ── Grid constants ────────────────────────────────────────────────────────────
extern const so_int etak_DictSize;
extern const so_int etak_TotalWords;
extern const so_int etak_LatDivs;
extern const so_int etak_LonDivsEq;
extern const int64_t etak_TotalCombos;
extern const int64_t etak_ShufflePrime;
extern const int64_t etak_ShuffleInv;

// ── Address length ────────────────────────────────────────────────────────────
// AddrLen is the maximum length of an encoded address including null terminator.
// Worst case: 7+1+7+1+7+1+7 = 31 chars + '\0' = 32 bytes.
extern const so_int etak_AddrLen;

// errors.go defines the sentinel errors for the etak So module.
//
// So only supports package-level sentinel errors created with errors.New.
// Dynamic errors (fmt.Errorf, errors wrapping) are not supported.
// Errors are compared with == (pointer equality, O(1)).
extern so_Error etak_ErrLatOutOfRange;
extern so_Error etak_ErrLonOutOfRange;
extern so_Error etak_ErrWrongWordCount;
extern so_Error etak_ErrUnknownWord;
extern so_Error etak_ErrBearingOutOfRange;
extern so_Error etak_ErrInterpolateCount;
extern so_Error etak_ErrInvalidPlusCode;
extern so_Error etak_ErrUTMOutOfRange;
extern so_Error etak_ErrUTMParse;
extern so_Error etak_ErrUnknownUnit;

// Direction constants.
extern const double etak_North;
extern const double etak_NorthEast;
extern const double etak_East;
extern const double etak_SouthEast;
extern const double etak_South;
extern const double etak_SouthWest;
extern const double etak_West;
extern const double etak_NorthWest;
extern const etak_NeighborDirection etak_DirN;
extern const etak_NeighborDirection etak_DirNE;
extern const etak_NeighborDirection etak_DirE;
extern const etak_NeighborDirection etak_DirSE;
extern const etak_NeighborDirection etak_DirS;
extern const etak_NeighborDirection etak_DirSW;
extern const etak_NeighborDirection etak_DirW;
extern const etak_NeighborDirection etak_DirNW;

// -- Functions and methods --

// Decode converts a 4-word address to lat/lon.
// Returns a LatLonResult — So requires {T}Result structs for (struct, error) returns.
etak_LatLonResult etak_Decode(so_String address);

// Encode converts a latitude/longitude to a 4-word etak address.
//
// Uses a sinusoidal equal-area grid: every cell covers ~6.3 m² (~2.51 m per
// side) regardless of latitude. Output is identical to the main Go package.
so_R_str_err etak_Encode(double lat, double lon);

// Step returns the address reached by travelling from addr on bearingDeg
// for distance in the given unit.
so_R_str_err etak_Step(so_String addr, double bearingDeg, double distance, so_String unit);

// Distance returns the great-circle distance between two addresses in the
// given unit.
so_R_f64_err etak_Distance(so_String addr1, so_String addr2, so_String unit);

// Bearing returns the initial compass bearing (0–360°) from addr1 to addr2.
so_R_f64_err etak_Bearing(so_String addr1, so_String addr2);

// Neighbors fills out with the 8 addresses immediately adjacent to addr.
// The caller provides the [8]string output array.
//
// At the geographic poles the cardinal direction across the pole wraps to the
// antipodal longitude in the same polar row. Diagonal directions from the pole
// are taken from the nearest sub-polar row at the antipodal offset.
// A cell is never listed as its own neighbor.
so_Error etak_Neighbors(so_String addr, so_String (*out)[8]);

// GridStep returns the address reached by moving dNorth rows and dEast cells.
so_R_str_err etak_GridStep(so_String addr, int64_t dNorth, int64_t dEast);

// BoundingBox returns the NW and SE corners of the rectangle containing all
// cells within radius of addr.
// Returns (BBox, error) — struct wraps the two corner strings.
etak_BBoxResult etak_BoundingBox(so_String addr, double radius, so_String unit);

// CellSize returns the geographic dimensions of the cell at addr.
// Returns (CellInfo, error).
etak_CellInfoResult etak_CellSize(so_String addr);

// Interpolate returns n evenly-spaced addresses along the great-circle from
// addr1 to addr2, including both endpoints. n must be >= 2.
so_R_slice_err etak_Interpolate(so_String addr1, so_String addr2, so_int n);

// Nav returns the N/S and E/W components (in metres) of the route from addr1 to addr2.
etak_NavResultResult etak_Nav(so_String addr1, so_String addr2);

// LatLonToPlusCode encodes lat/lon to a full 10-character Plus Code.
so_R_str_err etak_LatLonToPlusCode(double lat, double lon);

// PlusCodeToLatLon decodes a 10-character Plus Code to lat/lon.
// Returns (LatLon, error) — struct wraps the two float64 values.
etak_LatLonResult etak_PlusCodeToLatLon(so_String code);

// AddressToPlusCode converts an etak address to a Plus Code.
so_R_str_err etak_AddressToPlusCode(so_String addr);

// PlusCodeToAddress converts a Plus Code to an etak address.
so_R_str_err etak_PlusCodeToAddress(so_String code);

// IsPlusCode reports whether s looks like a valid Plus Code.
bool etak_IsPlusCode(so_String s);

// LatLonToUTM converts WGS84 lat/lon to UTM.
// Returns (UTMCoord, error).
etak_UTMCoordResult etak_LatLonToUTM(double lat, double lon);

// UTMToLatLon converts a UTM coordinate to WGS84 lat/lon.
// Returns (LatLon, error) — struct replaces the 3-value (float64, float64, error) return.
etak_LatLonResult etak_UTMToLatLon(etak_UTMCoord u);

// ParseUTM parses a UTM string without regexp.
// Accepts: "18N 583959E 4507351N", "18N 583959 4507351", "18 N 583959.5 4507351"
etak_UTMCoordResult etak_ParseUTM(so_String s);

// IsUTM reports whether s looks like a UTM coordinate string.
bool etak_IsUTM(so_String s);

// AddressToUTM converts an etak address to UTM.
etak_UTMCoordResult etak_AddressToUTM(so_String addr);

// UTMToAddress converts a UTM coordinate to an etak address.
so_R_str_err etak_UTMToAddress(etak_UTMCoord u);
