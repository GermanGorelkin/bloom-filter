package bloom

import (
	"hash/fnv"

	"github.com/cespare/xxhash/v2"
	"github.com/spaolacci/murmur3"
)

// Hasher defines the interface for hash functions.
// Allows using different hash functions and creating custom implementations.
type Hasher interface {
	// Hash returns k hash values for the data.
	// Optimization: generates k hashes from 2 base hashes instead of k hash function calls.
	Hash(data []byte, k uint) []uint64

	// Name returns the name of the hash function for logging and metrics.
	Name() string
}

// MurmurHasher implements Hasher using MurmurHash3.
// MurmurHash3 is the industry standard for Bloom filters:
// - Excellent distribution
// - High performance
// - Low collision rate
type MurmurHasher struct{}

// NewMurmurHasher creates a new MurmurHasher.
func NewMurmurHasher() *MurmurHasher {
	return &MurmurHasher{}
}

// Hash generates k hash values using MurmurHash3.
// Optimization: generates 2 base hashes (128-bit) and combines them to get k hashes.
// Formula: hash_i = h1 + i*h2
func (m *MurmurHasher) Hash(data []byte, k uint) []uint64 {
	// Use 128-bit MurmurHash3 to get two 64-bit hashes
	h1, h2 := murmur3.Sum128(data)

	hashes := make([]uint64, k)
	for i := uint(0); i < k; i++ {
		// Combine two base hashes to get the i-th hash
		hashes[i] = h1 + uint64(i)*h2
	}
	return hashes
}

// Name returns the hash function name.
func (m *MurmurHasher) Name() string {
	return "murmur3"
}

// FNVHasher implements Hasher using FNV-1a.
// FNV-1a is a simple and fast hash function:
// - Works well with short strings
// - Very fast
// - Simple implementation
// - Suitable for small filters
type FNVHasher struct{}

// NewFNVHasher creates a new FNVHasher.
func NewFNVHasher() *FNVHasher {
	return &FNVHasher{}
}

// Hash generates k hash values using FNV-1a.
// To generate multiple hashes, use two FNV hashes with different seed values.
func (f *FNVHasher) Hash(data []byte, k uint) []uint64 {
	// First hash with standard FNV-1a
	h1 := fnv.New64a()
	h1.Write(data)
	hash1 := h1.Sum64()

	// Second hash: add a byte prefix to get a different hash
	h2 := fnv.New64a()
	h2.Write([]byte{0xFF}) // prefix
	h2.Write(data)
	hash2 := h2.Sum64()

	hashes := make([]uint64, k)
	for i := uint(0); i < k; i++ {
		hashes[i] = hash1 + uint64(i)*hash2
	}
	return hashes
}

// Name returns the hash function name.
func (f *FNVHasher) Name() string {
	return "fnv1a"
}

// XXHasher implements Hasher using xxHash.
// xxHash is one of the fastest non-cryptographic hash functions:
// - Exceptional performance
// - Excellent distribution quality
// - Ideal for large data
// - Widely used in production systems
type XXHasher struct{}

// NewXXHasher creates a new XXHasher.
func NewXXHasher() *XXHasher {
	return &XXHasher{}
}

// Hash generates k hash values using xxHash.
// Uses two different seeds to generate two base hashes.
func (x *XXHasher) Hash(data []byte, k uint) []uint64 {
	// Two hashes with different seeds
	hash1 := xxhash.Sum64(data)

	// For the second hash, use xxhash with a prefix
	// (more efficient than creating a new hasher with seed)
	d := xxhash.New()
	d.Write([]byte{0xFF}) // prefix to get a different hash
	d.Write(data)
	hash2 := d.Sum64()

	hashes := make([]uint64, k)
	for i := uint(0); i < k; i++ {
		hashes[i] = hash1 + uint64(i)*hash2
	}
	return hashes
}

// Name returns the hash function name.
func (x *XXHasher) Name() string {
	return "xxhash"
}

// CustomHasher allows using a custom hash function.
// Useful for specific cases or experimenting with new hash functions.
type CustomHasher struct {
	name string
	fn   func([]byte, uint) []uint64
}

// NewCustomHasher creates a CustomHasher with the given function.
//
// Parameters:
//   - name: hash function name for logging
//   - fn: function that takes data and number of hashes, returns a slice of hashes
//
// Returns an error if fn is nil.
//
// Example:
//
//	hasher, err := bloom.NewCustomHasher("my-hash", func(data []byte, k uint) []uint64 {
//	    // your implementation
//	    hashes := make([]uint64, k)
//	    // ... generate hashes ...
//	    return hashes
//	})
//	if err != nil {
//	    log.Fatal(err)
//	}
func NewCustomHasher(name string, fn func([]byte, uint) []uint64) (*CustomHasher, error) {
	if fn == nil {
		return nil, ErrNilHasher
	}
	return &CustomHasher{
		name: name,
		fn:   fn,
	}, nil
}

// Hash calls the custom hash function.
func (c *CustomHasher) Hash(data []byte, k uint) []uint64 {
	return c.fn(data, k)
}

// Name returns the hash function name.
func (c *CustomHasher) Name() string {
	return c.name
}
