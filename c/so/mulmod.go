package etak

// mulmod computes (a * b) % m without 64-bit integer overflow.
//
// Direct multiplication would overflow int64 when a and b are both large:
// ShufflePrime (1.7e9) * TotalCombos (8.1e13) >> int64 max (9.2e18 would overflow).
// The binary (Russian peasant) method avoids this by doubling a repeatedly,
// taking mod m at each step so intermediates stay bounded by 2*m < 2*8.1e13
// which fits comfortably in int64.
//
// O(log b) iterations — approximately 47 iterations for ShufflePrime.
func mulmod(a, b, m int64) int64 {
	var r int64
	a = a % m
	for b > 0 {
		if b&1 != 0 {
			r = (r + a) % m
		}
		a = (a * 2) % m
		b >>= 1
	}
	return r
}
