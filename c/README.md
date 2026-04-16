# etak C Library

Single-header C99 port of the etak encode/decode/navigate functions,
designed for embedded targets (ESP32-C6, Arduino, bare-metal).

## Files

| File | Description |
|---|---|
| `etak.h` | Single-header library — include this |
| `etak_words.h` | Generated word list — include before `etak.h` |
| `gen_words/main.go` | Generator for `etak_words.h` |
| `test_etak.c` | Standalone test suite |

## Usage

```c
#include "etak_words.h"
#include "etak.h"

char addr[ETAK_ADDR_LEN];
etak_encode(40.7128, -74.006, addr);   // "slam.annoy.brim.polar"

double lat, lon;
etak_decode(addr, &lat, &lon);

etak_step(addr, 90.0, 500.0, addr);   // 500 m east
```

## Building (host)

```bash
gcc -O2 -std=c99 -Wall -o myapp myapp.c -lm
```

## Building (ESP-IDF)

Add to your `CMakeLists.txt`:

```cmake
idf_component_register(
    SRCS "main.c"
    INCLUDE_DIRS "." "path/to/etak/c"
)
target_link_libraries(${COMPONENT_LIB} m)
```

Then in `main.c`:

```c
#include "etak_words.h"
#include "etak.h"
```

No `idf_component.yml` or external dependencies needed. The word list
(~20 KB of string data) is placed in flash automatically by the ESP-IDF
linker since it is declared `const`.

## Running tests

```bash
gcc -O2 -std=c99 -Wall -Wextra -o test_etak test_etak.c -lm && ./test_etak
```

## Regenerating the word list

If `words.go` changes, regenerate the header from the repository root:

```bash
go run ./c/gen_words/main.go > c/etak_words.h
```

## API

```c
// Encode lat/lon to a 4-word address. Returns ETAK_OK or ETAK_ERR_LAT/LON.
int etak_encode(double lat, double lon, char *out /* ETAK_ADDR_LEN bytes */);

// Decode a 4-word address to lat/lon. Accepts . - _ or space separators.
// Case-insensitive. Returns ETAK_OK, ETAK_ERR_WORD, or ETAK_ERR_FORMAT.
int etak_decode(const char *address, double *lat, double *lon);

// Travel distance_m metres on bearing_deg (0=N, 90=E) from address.
// Returns ETAK_OK or an error code.
int etak_step(const char *address, double bearing_deg,
             double distance_m, char *out);

// Great-circle distance in metres. Returns negative error code on failure.
double etak_distance_m(const char *addr1, const char *addr2);

// Initial compass bearing 0-360 degrees. Returns negative error code on failure.
double etak_bearing_deg(const char *addr1, const char *addr2);
```

## Notes

- **No dynamic allocation.** All buffers are stack-local or caller-provided.
- **Thread-safe.** No mutable global state.
- **Identical output to the Go package** for all inputs (verified by test suite).
- Word lookup is O(n) linear scan (~30 µs on ESP32-C6). Decode is called
  infrequently on embedded devices so this is never a bottleneck.
- The `mulmod` function handles the 128-bit-equivalent multiply required
  by the shuffle step without overflowing `int64_t`.
