package etak

import (
	"math"
	"sort"
	"strings"
)

// FuzzyResult is a candidate location returned by FuzzySearch.
type FuzzyResult struct {
	Address string  // canonical 4-word address
	Lat     float64 // decoded latitude
	Lon     float64 // decoded longitude
	Score   float64 // lower is a better match; 0 = exact
}

// wordCandidate pairs a dictionary word index with its match cost.
type wordCandidate struct {
	idx  int64
	cost float64 // 0 = exact, 1 = simplified match, 2+ = edit-distance
}

const (
	maxCandidatesPerSlot = 6
	maxEditDist          = 2
	defaultHintRadiusKm  = 200.0
)

// simplifiedIndex maps the consonant-skeleton of each word to its dict indices.
// Built once at init; used for fast phonetic lookups in FuzzySearch.
var simplifiedIndex map[string][]int64

func init() {
	simplifiedIndex = make(map[string][]int64, DictSize)
	for i, w := range Words {
		s := simplify(w)
		simplifiedIndex[s] = append(simplifiedIndex[s], int64(i))
	}
}

// FuzzySearch returns up to maxResults candidate locations for a possibly
// garbled 4-word address.
//
// It tolerates:
//   - 1-2 wrong words replaced by phonetically similar dictionary words
//   - words in the wrong order (all 24 permutations of the 4 input words are tried)
//   - mixed separators and letter case (same rules as Decode)
//
// hintLat / hintLon optionally narrow the search to candidates within
// ~200 km of the given point. A coarse hint (1-2 decimal places, i.e. ±1-10 km)
// is enough to disambiguate most similar-sounding combinations. Pass math.NaN()
// for both to disable geographic filtering.
func FuzzySearch(address string, hintLat, hintLon float64, maxResults int) ([]FuzzyResult, error) {
	parts := strings.FieldsFunc(strings.ToLower(address), isSeparator)
	if len(parts) != TotalWords {
		return nil, ErrWrongWordCount
	}

	hasHint := !math.IsNaN(hintLat) && !math.IsNaN(hintLon)

	// Build a shortlist of candidate dictionary words for each input slot.
	candidatesPerSlot := buildCandidates(parts)

	// Try all 24 permutations of the 4 input slots (handles wrong-order errors).
	perms := permutations4()

	type tuple [TotalWords]int64
	seen := make(map[tuple]struct{}, 512)
	var results []FuzzyResult

	for _, perm := range perms {
		permCost := permutationCost(perm)

		var slotOrder [TotalWords][]wordCandidate
		for i := range TotalWords {
			slotOrder[i] = candidatesPerSlot[perm[i]]
		}

		iterateCandidates(slotOrder, func(idxs [TotalWords]int64, substCost float64) {
			t := tuple(idxs)
			if _, dup := seen[t]; dup {
				return
			}
			seen[t] = struct{}{}

			// Use decodeIndices to avoid string build+parse round-trip.
			lat, lon := decodeIndices(idxs)

			hintDist := 0.0
			if hasHint {
				hintDist = haversineKm(hintLat, hintLon, lat, lon)
				if hintDist > defaultHintRadiusKm {
					return
				}
			}

			// Score: substitution errors dominate, permutation errors are secondary,
			// hint distance breaks ties between otherwise equal candidates.
			score := substCost*10 + permCost*5
			if hasHint {
				score += hintDist * 0.01
			}

			// Build the canonical address string only for results we keep.
			addr := Words[idxs[0]] + "." + Words[idxs[1]] + "." + Words[idxs[2]] + "." + Words[idxs[3]]
			results = append(results, FuzzyResult{
				Address: addr,
				Lat:     lat,
				Lon:     lon,
				Score:   score,
			})
		})
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Score < results[j].Score
	})
	if maxResults > 0 && len(results) > maxResults {
		results = results[:maxResults]
	}
	return results, nil
}

// buildCandidates returns, for each slot, an ordered list of candidate
// dictionary words with their match costs.
func buildCandidates(parts []string) [TotalWords][]wordCandidate {
	var out [TotalWords][]wordCandidate

	for slot, input := range parts {
		inSet := make(map[int64]struct{}, maxCandidatesPerSlot)
		var candidates []wordCandidate

		// Tier 0: exact match (cost 0).
		if idx, ok := wordIndex[input]; ok {
			candidates = append(candidates, wordCandidate{idx, 0})
			inSet[idx] = struct{}{}
		}

		// Tier 1: simplified (consonant-skeleton) match (cost 1).
		inputSim := simplify(input)
		for _, idx := range simplifiedIndex[inputSim] {
			if _, seen := inSet[idx]; seen {
				continue
			}
			candidates = append(candidates, wordCandidate{idx, 1})
			inSet[idx] = struct{}{}
		}

		// Tier 2: edit-distance ≤ maxEditDist (cost = edit distance).
		// Only computed if we still need candidates.
		if len(candidates) < maxCandidatesPerSlot {
			type distWord struct {
				idx  int64
				dist int
			}
			var byDist []distWord
			for idx, w := range Words {
				if _, seen := inSet[int64(idx)]; seen {
					continue
				}
				d := levenshtein(input, w)
				if d <= maxEditDist {
					byDist = append(byDist, distWord{int64(idx), d})
				}
			}
			sort.Slice(byDist, func(i, j int) bool { return byDist[i].dist < byDist[j].dist })
			for _, dw := range byDist {
				if len(candidates) >= maxCandidatesPerSlot {
					break
				}
				if _, seen := inSet[dw.idx]; seen {
					continue
				}
				candidates = append(candidates, wordCandidate{dw.idx, float64(dw.dist)})
				inSet[dw.idx] = struct{}{}
			}
		}

		// Fallback: if we found nothing, use the first word in the dict so that
		// permutations of the other slots can still produce valid results.
		if len(candidates) == 0 {
			candidates = append(candidates, wordCandidate{0, float64(maxEditDist + 1)})
		}

		out[slot] = candidates
	}
	return out
}

// iterateCandidates calls f for every element of the Cartesian product of
// the four candidate slices, passing the word indices and total substitution cost.
func iterateCandidates(slots [TotalWords][]wordCandidate, f func([TotalWords]int64, float64)) {
	for _, c0 := range slots[0] {
		for _, c1 := range slots[1] {
			for _, c2 := range slots[2] {
				for _, c3 := range slots[3] {
					f(
						[TotalWords]int64{c0.idx, c1.idx, c2.idx, c3.idx},
						c0.cost+c1.cost+c2.cost+c3.cost,
					)
				}
			}
		}
	}
}

// permutations4 returns all 24 permutations of [0,1,2,3].
func permutations4() [24][TotalWords]int {
	return [24][TotalWords]int{
		{0, 1, 2, 3}, {0, 1, 3, 2}, {0, 2, 1, 3}, {0, 2, 3, 1},
		{0, 3, 1, 2}, {0, 3, 2, 1}, {1, 0, 2, 3}, {1, 0, 3, 2},
		{1, 2, 0, 3}, {1, 2, 3, 0}, {1, 3, 0, 2}, {1, 3, 2, 0},
		{2, 0, 1, 3}, {2, 0, 3, 1}, {2, 1, 0, 3}, {2, 1, 3, 0},
		{2, 3, 0, 1}, {2, 3, 1, 0}, {3, 0, 1, 2}, {3, 0, 2, 1},
		{3, 1, 0, 2}, {3, 1, 2, 0}, {3, 2, 0, 1}, {3, 2, 1, 0},
	}
}

// permutationCost returns how many positions differ from the identity [0,1,2,3].
func permutationCost(perm [TotalWords]int) float64 {
	n := 0
	for i, v := range perm {
		if v != i {
			n++
		}
	}
	return float64(n)
}

// simplify reduces a word to a consonant skeleton for phonetic matching.
// The first character is always kept. Vowels after position 0 are dropped.
// Consecutive duplicate characters are collapsed.
// e.g. "stone" → "stn", "cloud" → "cld", "boulder" → "bldr"
func simplify(w string) string {
	w = strings.ToLower(w)
	var b strings.Builder
	prev := rune(0)
	for i, c := range w {
		if i == 0 || !isVowel(c) {
			if c != prev {
				b.WriteRune(c)
				prev = c
			}
		}
	}
	return b.String()
}

func isVowel(c rune) bool {
	return c == 'a' || c == 'e' || c == 'i' || c == 'o' || c == 'u'
}

// levenshtein computes the edit distance between two strings.
// Returns 99 early if the lengths differ by more than 3.
func levenshtein(a, b string) int {
	if intAbs(len(a)-len(b)) > 3 {
		return 99
	}
	m, n := len(a), len(b)
	row := make([]int, n+1)
	for j := range row {
		row[j] = j
	}
	for i := 1; i <= m; i++ {
		prev := i
		for j := 1; j <= n; j++ {
			val := row[j-1]
			if a[i-1] != b[j-1] {
				val = intMin3(row[j]+1, prev+1, val+1)
			}
			row[j-1] = prev
			prev = val
		}
		row[n] = prev
	}
	return row[n]
}

func intAbs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func intMin3(a, b, c int) int {
	if a < b {
		if a < c {
			return a
		}
		return c
	}
	if b < c {
		return b
	}
	return c
}

// haversineKm returns the great-circle distance in kilometres between two points.
func haversineKm(lat1, lon1, lat2, lon2 float64) float64 {
	const R = 6371.0
	dLat := (lat2 - lat1) * math.Pi / 180
	dLon := (lon2 - lon1) * math.Pi / 180
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180)*math.Cos(lat2*math.Pi/180)*
			math.Sin(dLon/2)*math.Sin(dLon/2)
	return R * 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
}
