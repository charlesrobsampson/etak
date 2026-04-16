#include <stdio.h>
#include <math.h>
#include <assert.h>
#include <string.h>

#ifndef M_PI
#define M_PI 3.14159265358979323846
#endif

#include "/home/claude/etak/c/etak_words.h"
#include "/home/claude/etak/c/etak.h"

static void test_encode_decode(double lat, double lon, const char *label) {
    char addr[ETAK_ADDR_LEN];
    assert(etak_encode(lat, lon, addr) == ETAK_OK);

    double lat2 = 0, lon2 = 0;
    assert(etak_decode(addr, &lat2, &lon2) == ETAK_OK);

    double dphi = (lat2-lat)*M_PI/180, dlam = (lon2-lon)*M_PI/180;
    double phi1 = lat*M_PI/180, phi2 = lat2*M_PI/180;
    double a = sin(dphi/2)*sin(dphi/2)+cos(phi1)*cos(phi2)*sin(dlam/2)*sin(dlam/2);
    double dist_m = 6371000.0*2.0*atan2(sqrt(a),sqrt(1.0-a));

    printf("PASS %-12s (%.4f,%.4f) -> %s err=%.2fm\n", label, lat, lon, addr, dist_m);
    assert(dist_m < 5.0);
}

static void test_step(void) {
    char start[ETAK_ADDR_LEN], end_addr[ETAK_ADDR_LEN];
    etak_encode(40.7128, -74.006, start);
    assert(etak_step(start, 90.0, 500.0, end_addr) == ETAK_OK);
    double d = etak_distance_m(start, end_addr);
    assert(fabs(d - 500.0) < 10.0);
    printf("PASS step 500m east: %s -> %s (%.1fm)\n", start, end_addr, d);
}

static void test_bearing(void) {
    char a1[ETAK_ADDR_LEN], a2[ETAK_ADDR_LEN];
    etak_encode(0.0, 0.0, a1);
    etak_encode(0.0, 1.0, a2);
    double b = etak_bearing_deg(a1, a2);
    assert(fabs(b - 90.0) < 1.0);
    printf("PASS bearing due east = %.2f deg\n", b);
}

static void test_separators(void) {
    char addr[ETAK_ADDR_LEN], dash[ETAK_ADDR_LEN];
    etak_encode(40.7128, -74.006, addr);
    strcpy(dash, addr);
    for (char *p = dash; *p; p++) if (*p == '.') *p = '-';
    double lat = 0, lon = 0;
    assert(etak_decode(dash, &lat, &lon) == ETAK_OK);

    /* Case insensitive */
    char upper[ETAK_ADDR_LEN];
    strcpy(upper, addr);
    for (char *p = upper; *p; p++) if (*p >= 'a' && *p <= 'z') *p -= 32;
    assert(etak_decode(upper, &lat, &lon) == ETAK_OK);
    printf("PASS separators and case insensitivity\n");
}

static void test_errors(void) {
    char addr[ETAK_ADDR_LEN];
    assert(etak_encode( 91.0,   0.0, addr) == ETAK_ERR_LAT);
    assert(etak_encode(  0.0, 181.0, addr) == ETAK_ERR_LON);
    double lat = 0, lon = 0;
    assert(etak_decode("one.two.three",         &lat, &lon) == ETAK_ERR_FORMAT);
    assert(etak_decode("slam.annoy.brim.zzzzzz",&lat, &lon) == ETAK_ERR_WORD);
    etak_encode(40.7128, -74.006, addr);
    assert(etak_step(addr, 400.0, 100.0, addr) == ETAK_ERR_BEARING);
    printf("PASS error codes\n");
}

static void test_mulmod(void) {
    int64_t g = INT64_C(58820746110721);
    int64_t s = etak__mulmod(g, ETAK_SHUFFLE_PRIME, ETAK_TOTAL_COMBOS);
    int64_t u = etak__mulmod(s, ETAK_SHUFFLE_INV,   ETAK_TOTAL_COMBOS);
    assert(u == g);
    printf("PASS mulmod shuffle invertible\n");
}

static void test_matches_go(void) {
    /* Verify specific known addresses match the Go package output */
    char got[ETAK_ADDR_LEN];
    /* Only check NYC which we know exactly */
    assert(etak_encode(40.7128, -74.006, got) == ETAK_OK);
    assert(strcmp(got, "fudge.limp.adorn.insult") == 0);
    printf("PASS known address matches Go output: %s\n", got);
}

int main(void) {
    printf("=== etak C library tests ===\n\n");
    test_encode_decode(40.7128,  -74.006,  "NYC");
    test_encode_decode(51.5074,   -0.1278, "London");
    test_encode_decode(-33.8688, 151.2093, "Sydney");
    test_encode_decode(0.0,        0.0,    "NullIsland");
    test_encode_decode(89.9999,    0.0,    "NorthPole");
    test_encode_decode(-89.9999,   0.0,    "SouthPole");
    test_encode_decode(0.0,      179.9999, "Antimeridian");
    test_step();
    test_bearing();
    test_separators();
    test_errors();
    test_mulmod();
    test_matches_go();
    printf("\n=== All tests passed ===\n");
    return 0;
}
