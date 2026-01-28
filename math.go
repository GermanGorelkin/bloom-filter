package bloom

import "math"

// OptimalM calculates the optimal bitset size (m) based on
// the expected number of elements (n) and the desired false positive probability (p).
//
// Formula: m = -n * ln(p) / (ln(2)^2)
//
// Parameters:
//   - n: expected number of elements
//   - p: desired false positive probability (must be between 0 and 1)
//
// Returns the bitset size in bits.
func OptimalM(n uint64, p float64) uint64 {
	m := -float64(n) * math.Log(p) / (math.Ln2 * math.Ln2)
	return uint64(math.Ceil(m))
}

// OptimalK calculates the optimal number of hash functions (k) based on
// the expected number of elements (n) and the bitset size (m).
//
// Formula: k = (m/n) * ln(2)
//
// Parameters:
//   - n: expected number of elements
//   - m: bitset size in bits
//
// Returns the optimal number of hash functions.
func OptimalK(n, m uint64) uint {
	if n == 0 {
		return 1
	}
	k := (float64(m) / float64(n)) * math.Ln2
	result := uint(math.Ceil(k))
	if result == 0 {
		return 1
	}
	return result
}

// EstimateFalsePositiveRate estimates the false positive probability for
// the given filter parameters.
//
// Formula: p = (1 - e^(-kn/m))^k
//
// Parameters:
//   - m: bitset size in bits
//   - k: number of hash functions
//   - n: number of added elements
//
// Returns the estimated false positive probability.
func EstimateFalsePositiveRate(m uint64, k uint, n uint64) float64 {
	if m == 0 || k == 0 {
		return 1.0
	}
	// p = (1 - e^(-kn/m))^k
	exponent := -float64(k) * float64(n) / float64(m)
	return math.Pow(1-math.Exp(exponent), float64(k))
}

// EstimateCapacity estimates the maximum number of elements
// that can be added to the filter to achieve the specified false positive probability.
//
// Inverse formula of OptimalM:
// n = -m * (ln(2)^2) / ln(p)
//
// Parameters:
//   - m: bitset size in bits
//   - p: desired false positive probability
//
// Returns the estimated maximum capacity.
func EstimateCapacity(m uint64, p float64) uint64 {
	if p <= 0 || p >= 1 {
		return 0
	}
	// n = -m * (ln(2)^2) / ln(p)
	n := -float64(m) * math.Ln2 * math.Ln2 / math.Log(p)
	return uint64(math.Ceil(n))
}

// MemorySize returns the memory size in bytes required for
// a bitset of size m bits.
func MemorySize(m uint64) uint64 {
	// Round up to integer number of uint64 words
	words := (m + 63) / 64
	return words * 8 // 8 bytes per uint64
}
