/**
 * etak.h — 4-word geographic address encoder/decoder for embedded targets.
 *
 * A single-header C99 port of the etak Go package (encode + decode + navigate).
 * Designed for ESP32-C6 / ESP-IDF but works on any C99 platform with
 * 64-bit integer support (int64_t).
 *
 * USAGE
 *   #include "etak_words.h"   // generated word list — include first
 *   #include "etak.h"
 *
 *   char addr[ETAK_ADDR_LEN];
 *   etak_encode(40.7128, -74.006, addr);          // -> "slam.annoy.brim.polar"
 *
 *   double lat, lon;
 *   etak_decode("slam.annoy.brim.polar", &lat, &lon);
 *
 *   etak_step("slam.annoy.brim.polar", 90.0, 500.0, addr);  // 500 m east
 *
 * DESIGN NOTES
 *   No dynamic memory allocation. No dependencies beyond <math.h> and <string.h>.
 *   Thread-safe (no mutable global state).
 *
 *   Uses a sinusoidal equal-area grid: every cell covers ~6.3 m² regardless
 *   of latitude (~2.51 m per side). The number of longitude columns in each
 *   row decreases with cos(lat), keeping physical cell width constant.
 *
 *   Word lookup uses linear scan (O(n)). At n=3000 with ~5-char strings this
 *   takes ~30 µs on ESP32-C6. Decode is called infrequently enough that this
 *   is never a bottleneck.
 *
 *   The shuffle multiply (gridIndex × PRIME mod TOTAL_COMBOS) would overflow
 *   int64_t, so we use mulmod() — a binary method that keeps all intermediates
 *   within range.
 *
 * ENCODING PARAMETERS (must match Go package exactly)
 *   Grid:      LatDivs=7,976,042  LonDivsEq=15,952,084  (~2.51 m cell side)
 *   GridFactor = LonDivsEq * LatDivs / π  (precomputed for row_start)
 *   Shuffle:   gridIndex × 1,711,123,301  (mod 81,000,000,000,000)
 *   Inverse:   shuffled  × 47,481,854,766,701  (mod 81,000,000,000,000)
 */
#pragma once

#include <stdint.h>
#include <string.h>
#include <math.h>

#ifdef __cplusplus
extern "C" {
#endif

/* ── Constants ────────────────────────────────────────────────────────────── */

#define ETAK_TOTAL_WORDS   4
#define ETAK_LAT_DIVS      INT64_C(7976042)
#define ETAK_LON_DIVS_EQ   INT64_C(15952084)
#define ETAK_TOTAL_COMBOS  INT64_C(81000000000000)
#define ETAK_SHUFFLE_PRIME INT64_C(1711123301)
#define ETAK_SHUFFLE_INV   INT64_C(47481854766701)

/* GridFactor = LonDivsEq * LatDivs / π
 * Used by row_start() for O(1) cumulative-cell computation.
 * Computed as double to avoid integer overflow (product is ~1.27e14). */
#define ETAK_GRID_FACTOR \
    ((double)ETAK_LON_DIVS_EQ * (double)ETAK_LAT_DIVS / M_PI)

/** Maximum encoded address length including null terminator.
 *  Worst case: 7+1+7+1+7+1+7 = 31 chars + '\0' = 32 bytes. */
#define ETAK_ADDR_LEN 32

/** Return codes */
#define ETAK_OK           0
#define ETAK_ERR_LAT     -1   /**< Latitude outside [-90, 90]    */
#define ETAK_ERR_LON     -2   /**< Longitude outside [-180, 180] */
#define ETAK_ERR_WORD    -3   /**< Unknown word in address       */
#define ETAK_ERR_FORMAT  -4   /**< Wrong number of words         */
#define ETAK_ERR_BEARING -5   /**< Bearing outside [0, 360]      */

#define ETAK_PI          M_PI
#define ETAK_EARTH_R_M   6371000.0
#define ETAK__D2R(d)     ((d) * ETAK_PI / 180.0)
#define ETAK__R2D(r)     ((r) * 180.0 / ETAK_PI)

/* ── mulmod: overflow-safe modular multiply ──────────────────────────────── */

/**
 * Compute (a × b) % m without 64-bit overflow using the binary method.
 * O(log b) iterations — about 47 for our constants.
 */
static inline int64_t etak__mulmod(int64_t a, int64_t b, int64_t m) {
    int64_t r = 0;
    a %= m;
    while (b > 0) {
        if (b & 1) r = (r + a) % m;
        a = (a * 2) % m;
        b >>= 1;
    }
    return r;
}

/* ── Sinusoidal grid helpers ─────────────────────────────────────────────── */

/**
 * etak__row_width: number of longitude cells in row y.
 *
 * Uses the latitude of the row centre: φ_centre = -π/2 + (y+0.5)·π/LatDivs
 * w_y = max(1, floor(LonDivsEq · cos(φ_centre)))
 */
static inline int64_t etak__row_width(int64_t y) {
    double phi_centre = -ETAK_PI / 2.0
                      + ((double)y + 0.5) * ETAK_PI / (double)ETAK_LAT_DIVS;
    int64_t w = (int64_t)((double)ETAK_LON_DIVS_EQ * cos(phi_centre));
    return w < 1 ? 1 : w;
}

/**
 * etak__row_start: cumulative cell count for all rows 0 … y-1.
 *
 * Uses the sine-integral formula for O(1) computation:
 *   row_start(y) = floor(GridFactor · (sin(φ_bottom(y)) + 1))
 * where φ_bottom(y) = -π/2 + y·π/LatDivs.
 */
static inline int64_t etak__row_start(int64_t y) {
    if (y == 0) return 0;
    double phi_bottom = -ETAK_PI / 2.0
                      + (double)y * ETAK_PI / (double)ETAK_LAT_DIVS;
    return (int64_t)(ETAK_GRID_FACTOR * (sin(phi_bottom) + 1.0));
}

/**
 * etak__grid_to_latlon: convert a flat sinusoidal grid index to lat/lon.
 *
 * Inverts row_start using arcsin for O(1) row estimation, then recovers
 * the column and computes cell-centre coordinates.
 */
static inline void etak__grid_to_latlon(int64_t gi, double *lat, double *lon) {
    /* Estimate row from inverse sine-integral. */
    double sin_phi = (double)gi / ETAK_GRID_FACTOR - 1.0;
    if (sin_phi >  1.0) sin_phi =  1.0;
    if (sin_phi < -1.0) sin_phi = -1.0;
    double phi_approx = asin(sin_phi);
    int64_t y = (int64_t)((phi_approx + ETAK_PI / 2.0)
                           * (double)ETAK_LAT_DIVS / ETAK_PI);
    if (y >= ETAK_LAT_DIVS) y = ETAK_LAT_DIVS - 1;
    if (y < 0) y = 0;

    /* Guard: ensure row_start(y) <= gi < row_start(y+1). */
    while (y > 0 && etak__row_start(y) > gi) y--;
    while (y < ETAK_LAT_DIVS - 1 && etak__row_start(y + 1) <= gi) y++;

    int64_t x = gi - etak__row_start(y);
    int64_t w = etak__row_width(y);
    if (x >= w) x = w - 1;
    if (x < 0)  x = 0;

    double phi_centre = -ETAK_PI / 2.0
                      + ((double)y + 0.5) * ETAK_PI / (double)ETAK_LAT_DIVS;
    *lat = ETAK__R2D(phi_centre);
    *lon = ((double)(x) + 0.5) / (double)w * 360.0 - 180.0;
}

/* ── Word lookup ─────────────────────────────────────────────────────────── */

/**
 * Return the dictionary index of word, or -1 if not found.
 * Linear scan because etak_words[] is in encoding order.
 */
static inline int32_t etak__word_index(const char *word) {
    for (int32_t i = 0; i < ETAK_DICT_SIZE; i++) {
        if (strcmp(etak_words[i], word) == 0) return i;
    }
    return -1;
}

/* ── Encode ──────────────────────────────────────────────────────────────── */

/**
 * etak_encode: convert latitude/longitude to a 4-word address.
 *
 * Uses a sinusoidal equal-area grid: every cell covers ~6.3 m² (~2.51 m per
 * side) regardless of latitude. Cells at the poles are no smaller or larger
 * than cells at the equator.
 *
 * @param lat  Latitude  in degrees [-90, 90]
 * @param lon  Longitude in degrees [-180, 180]
 * @param out  Output buffer, at least ETAK_ADDR_LEN bytes
 * @return     ETAK_OK, ETAK_ERR_LAT, or ETAK_ERR_LON
 */
static inline int etak_encode(double lat, double lon, char *out) {
    if (lat < -90.0 || lat > 90.0)   return ETAK_ERR_LAT;
    if (lon < -180.0 || lon > 180.0) return ETAK_ERR_LON;

    /* Clamp poles away from the singularity. */
    if (lat >=  90.0) lat =  90.0 - 1e-10;
    if (lat <= -90.0) lat = -90.0 + 1e-10;

    /* Row index — equidistant in latitude degrees. */
    int64_t y = (int64_t)((lat + 90.0) / 180.0 * (double)ETAK_LAT_DIVS);
    if (y >= ETAK_LAT_DIVS) y = ETAK_LAT_DIVS - 1;

    /* Column index within the sinusoidal row. */
    int64_t w = etak__row_width(y);
    int64_t x = (int64_t)((lon + 180.0) / 360.0 * (double)w);
    if (x >= w) x = w - 1;
    if (x < 0)  x = 0;

    int64_t grid = etak__row_start(y) + x;

    /* Shuffle: scatter adjacent indices into distant word combinations. */
    int64_t shuf = etak__mulmod(grid, ETAK_SHUFFLE_PRIME, ETAK_TOTAL_COMBOS);

    /* Decompose into 4 base-3000 digits, most-significant first. */
    const char *parts[ETAK_TOTAL_WORDS];
    for (int i = ETAK_TOTAL_WORDS - 1; i >= 0; i--) {
        parts[i] = etak_words[shuf % ETAK_DICT_SIZE];
        shuf /= ETAK_DICT_SIZE;
    }

    out[0] = '\0';
    for (int i = 0; i < ETAK_TOTAL_WORDS; i++) {
        if (i > 0) {
            size_t n = strlen(out);
            out[n] = '.'; out[n + 1] = '\0';
        }
        strncat(out, parts[i], ETAK_ADDR_LEN - strlen(out) - 1);
    }
    return ETAK_OK;
}

/* ── Decode ──────────────────────────────────────────────────────────────── */

/**
 * etak_decode: convert a 4-word address back to latitude/longitude.
 *
 * Accepts '.' '-' '_' or ' ' as word separators. Case-insensitive.
 * Returns the centre of the encoded grid cell.
 *
 * @param address  Null-terminated input string
 * @param lat      Output latitude  (degrees, cell centre)
 * @param lon      Output longitude (degrees, cell centre)
 * @return         ETAK_OK, ETAK_ERR_WORD, or ETAK_ERR_FORMAT
 */
static inline int etak_decode(const char *address, double *lat, double *lon) {
    *lat = 0.0; *lon = 0.0;

    char buf[ETAK_ADDR_LEN];
    strncpy(buf, address, sizeof(buf) - 1);
    buf[sizeof(buf) - 1] = '\0';

    /* Lowercase in place. */
    for (char *p = buf; *p; p++) {
        if (*p >= 'A' && *p <= 'Z') *p += ('a' - 'A');
    }

    /* Split on separator characters. */
    const char *parts[ETAK_TOTAL_WORDS];
    int n = 0;
    char *tok = buf;
    for (char *p = buf; ; p++) {
        char c = *p;
        if (c == '.' || c == '-' || c == '_' || c == ' ' || c == '\0') {
            if (p > tok) {
                if (n >= ETAK_TOTAL_WORDS) return ETAK_ERR_FORMAT;
                parts[n++] = tok;
                *p = '\0';
            }
            if (c == '\0') break;
            tok = p + 1;
        }
    }
    if (n != ETAK_TOTAL_WORDS) return ETAK_ERR_FORMAT;

    /* Reconstruct the shuffled base-3000 value. */
    int64_t shuf = 0;
    for (int i = 0; i < ETAK_TOTAL_WORDS; i++) {
        int32_t idx = etak__word_index(parts[i]);
        if (idx < 0) return ETAK_ERR_WORD;
        shuf = shuf * ETAK_DICT_SIZE + (int64_t)idx;
    }

    /* Unshuffle. */
    int64_t gi = etak__mulmod(shuf, ETAK_SHUFFLE_INV, ETAK_TOTAL_COMBOS);

    etak__grid_to_latlon(gi, lat, lon);
    return ETAK_OK;
}

/* ── Navigation ──────────────────────────────────────────────────────────── */

/**
 * etak_step: travel distance_m metres on bearing_deg from address.
 *
 * @param address     Source 4-word address
 * @param bearing_deg Compass bearing 0–360° (0=N, 90=E, 180=S, 270=W)
 * @param distance_m  Distance in metres
 * @param out         Output buffer, at least ETAK_ADDR_LEN bytes
 * @return            ETAK_OK or an error code
 */
static inline int etak_step(const char *address, double bearing_deg,
                             double distance_m, char *out) {
    if (bearing_deg < 0.0 || bearing_deg > 360.0) return ETAK_ERR_BEARING;

    double lat = 0.0, lon = 0.0;
    int rc = etak_decode(address, &lat, &lon);
    if (rc != ETAK_OK) return rc;

    double d    = distance_m / ETAK_EARTH_R_M;
    double brng = ETAK__D2R(bearing_deg);
    double phi1 = ETAK__D2R(lat);
    double lam1 = ETAK__D2R(lon);

    double phi2 = asin(sin(phi1) * cos(d) + cos(phi1) * sin(d) * cos(brng));
    double lam2 = lam1 + atan2(sin(brng) * sin(d) * cos(phi1),
                                cos(d) - sin(phi1) * sin(phi2));

    double lat2 = ETAK__R2D(phi2);
    double lon2 = fmod(ETAK__R2D(lam2) + 540.0, 360.0) - 180.0;
    return etak_encode(lat2, lon2, out);
}

/**
 * etak_distance_m: great-circle distance in metres between two addresses.
 * Returns a negative ETAK_ERR_* code (cast to double) on failure.
 */
static inline double etak_distance_m(const char *addr1, const char *addr2) {
    double lat1 = 0.0, lon1 = 0.0, lat2 = 0.0, lon2 = 0.0;
    if (etak_decode(addr1, &lat1, &lon1) != ETAK_OK) return (double)ETAK_ERR_WORD;
    if (etak_decode(addr2, &lat2, &lon2) != ETAK_OK) return (double)ETAK_ERR_WORD;

    double dphi = ETAK__D2R(lat2 - lat1);
    double dlam = ETAK__D2R(lon2 - lon1);
    double phi1 = ETAK__D2R(lat1);
    double phi2 = ETAK__D2R(lat2);
    double a = sin(dphi / 2) * sin(dphi / 2) +
               cos(phi1) * cos(phi2) * sin(dlam / 2) * sin(dlam / 2);
    return ETAK_EARTH_R_M * 2.0 * atan2(sqrt(a), sqrt(1.0 - a));
}

/**
 * etak_bearing_deg: initial compass bearing (0–360°) from addr1 to addr2.
 * Returns a negative ETAK_ERR_* code (cast to double) on failure.
 */
static inline double etak_bearing_deg(const char *addr1, const char *addr2) {
    double lat1 = 0.0, lon1 = 0.0, lat2 = 0.0, lon2 = 0.0;
    if (etak_decode(addr1, &lat1, &lon1) != ETAK_OK) return (double)ETAK_ERR_WORD;
    if (etak_decode(addr2, &lat2, &lon2) != ETAK_OK) return (double)ETAK_ERR_WORD;

    double phi1 = ETAK__D2R(lat1), phi2 = ETAK__D2R(lat2);
    double dlam = ETAK__D2R(lon2 - lon1);
    double x = sin(dlam) * cos(phi2);
    double y = cos(phi1) * sin(phi2) - sin(phi1) * cos(phi2) * cos(dlam);
    return fmod(ETAK__R2D(atan2(x, y)) + 360.0, 360.0);
}

#ifdef __cplusplus
}
#endif
