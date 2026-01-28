package bloom

import (
	"math"
	"sync"
	"sync/atomic"
)

// Filter defines the interface for all filter types.
// Allows adding other implementations in the future (Counting, Scalable, etc.)
type Filter interface {
	// Add adds an element to the filter
	Add(data []byte) error

	// AddString adds a string to the filter
	AddString(s string) error

	// Test checks if an element is possibly in the filter
	Test(data []byte) bool

	// TestString checks if a string is possibly in the filter
	TestString(s string) bool

	// Reset clears the filter (all elements are removed)
	Reset()

	// Stats returns the filter statistics
	Stats() Stats
}

// BloomFilter is a classic Bloom filter implementation.
//
// A Bloom filter is a probabilistic data structure for testing set membership.
// Key properties:
//   - No false negatives: if an element was added, Test will always return true
//   - False positives are possible: Test may return true for elements that were not added
//   - Compactness: uses significantly less memory than storing all elements
//   - Performance: O(k) for Add and Test, where k is the number of hash functions
//
// BloomFilter is thread-safe by default.
type BloomFilter struct {
	// mu ensures thread-safety for filter operations
	// RLock is used for reading (Test), Lock for writing (Add, Reset)
	mu sync.RWMutex

	// config contains the filter configuration
	config *Config

	// Filter components (via interfaces for extensibility)
	bitset BitSet
	hasher Hasher

	// Filter parameters
	m uint64 // bitset size in bits
	k uint   // number of hash functions

	// Observability
	metrics *Metrics // nil if metrics are disabled
	logger  Logger

	// Counters
	count uint64 // number of added elements (atomic)

	// threadSafe indicates if synchronization is used
	threadSafe bool
}

// New creates a new Bloom filter with automatic parameter calculation.
//
// Parameters:
//   - capacity: expected number of elements
//   - falsePositive: desired false positive probability (0 < fp < 1)
//   - opts: additional configuration options
//
// The bitset size (m) and number of hash functions (k) are calculated automatically
// to achieve the specified false positive probability at the given capacity.
//
// Example:
//
//	// Filter for 10000 elements with 1% FP probability
//	bf, err := bloom.New(10000, 0.01)
//	if err != nil {
//	    log.Fatal(err)
//	}
//
//	// With additional options
//	bf, err := bloom.New(10000, 0.01,
//	    bloom.WithHasher(bloom.NewXXHasher()),
//	    bloom.WithMetrics(),
//	    bloom.WithLogger(bloom.NewStdLogger(bloom.LevelInfo)),
//	)
func New(capacity uint64, falsePositive float64, opts ...Option) (*BloomFilter, error) {
	// Create base configuration
	config := defaultConfig()
	config.Capacity = capacity
	config.FalsePositive = falsePositive

	// Apply user options
	for _, opt := range opts {
		opt(config)
	}

	// Validate configuration
	if err := config.validate(); err != nil {
		return nil, err
	}

	// Calculate optimal parameters
	config.calculateParameters()

	return newFromConfig(config)
}

// NewWithSize creates a Bloom filter with explicitly specified parameters.
//
// Use this function if you want full control over the bitset size
// and the number of hash functions.
//
// Parameters:
//   - m: bitset size in bits
//   - k: number of hash functions
//   - opts: additional configuration options
//
// Example:
//
//	// Filter with exact parameters
//	bf, err := bloom.NewWithSize(95851, 7)
func NewWithSize(m uint64, k uint, opts ...Option) (*BloomFilter, error) {
	config := defaultConfig()
	config.M = m
	config.K = k

	// Apply user options
	for _, opt := range opts {
		opt(config)
	}

	// Validate configuration
	if err := config.validate(); err != nil {
		return nil, err
	}

	return newFromConfig(config)
}

// newFromConfig creates a BloomFilter from configuration (internal function)
func newFromConfig(config *Config) (*BloomFilter, error) {
	// Initialize components
	bitset := NewStandardBitSet(config.M)

	hasher := config.Hasher
	if hasher == nil {
		hasher = NewMurmurHasher() // default
	}

	var metrics *Metrics
	if config.EnableMetrics {
		metrics = NewMetrics()
	}

	logger := config.Logger
	if logger == nil {
		logger = &NoOpLogger{}
	}

	bf := &BloomFilter{
		config:     config,
		bitset:     bitset,
		hasher:     hasher,
		m:          config.M,
		k:          config.K,
		metrics:    metrics,
		logger:     logger,
		count:      0,
		threadSafe: config.ThreadSafe,
	}

	// Log filter creation
	logger.Info("bloom filter created",
		"m", config.M,
		"k", config.K,
		"capacity", config.Capacity,
		"expected_fp", config.FalsePositive,
		"hasher", hasher.Name(),
		"thread_safe", config.ThreadSafe,
		"metrics_enabled", config.EnableMetrics,
	)

	return bf, nil
}

// Add adds an element to the filter.
//
// After adding an element, Test for that element will always return true.
// The operation is idempotent - adding the same element repeatedly is safe.
//
// Returns an error if data is empty.
func (bf *BloomFilter) Add(data []byte) error {
	if len(data) == 0 {
		return ErrEmptyData
	}

	if bf.threadSafe {
		bf.mu.Lock()
		defer bf.mu.Unlock()
	}

	// Get k hashes for data
	hashes := bf.hasher.Hash(data, bf.k)

	// Set corresponding bits
	for _, h := range hashes {
		index := h % bf.m
		bf.bitset.Set(index)
	}

	// Increment element counter (atomic for correctness)
	atomic.AddUint64(&bf.count, 1)

	// Record metric
	if bf.metrics != nil {
		bf.metrics.RecordAdd()
	}

	return nil
}

// AddString adds a string to the filter (convenient wrapper for Add)
func (bf *BloomFilter) AddString(s string) error {
	return bf.Add([]byte(s))
}

// Test checks if an element is possibly in the filter.
//
// Return values:
//   - true: element is possibly in the filter (may be a false positive)
//   - false: element is definitely NOT in the filter (false negatives are impossible)
//
// The false positive probability depends on the filter parameters and the number of added elements.
func (bf *BloomFilter) Test(data []byte) bool {
	if len(data) == 0 {
		return false
	}

	if bf.threadSafe {
		bf.mu.RLock()
		defer bf.mu.RUnlock()
	}

	// Get k hashes for data
	hashes := bf.hasher.Hash(data, bf.k)

	// Check all bits
	for _, h := range hashes {
		index := h % bf.m
		if !bf.bitset.Test(index) {
			// At least one bit is not set - element is definitely not in the filter
			if bf.metrics != nil {
				bf.metrics.RecordTest(false)
			}
			return false
		}
	}

	// All bits are set - element is possibly in the filter
	if bf.metrics != nil {
		bf.metrics.RecordTest(true)
	}
	return true
}

// TestString checks if a string is possibly in the filter (convenient wrapper for Test)
func (bf *BloomFilter) TestString(s string) bool {
	return bf.Test([]byte(s))
}

// Reset clears the filter, removing all elements.
//
// After Reset, the filter returns to its initial state.
// All previous Add operations are "forgotten".
func (bf *BloomFilter) Reset() {
	if bf.threadSafe {
		bf.mu.Lock()
		defer bf.mu.Unlock()
	}

	bf.bitset.Clear()
	atomic.StoreUint64(&bf.count, 0)

	if bf.metrics != nil {
		bf.metrics.Reset()
	}

	bf.logger.Info("bloom filter reset")
}

// Stats returns detailed filter statistics.
//
// Includes filter parameters, actual usage,
// estimated false positive probability, and operational metrics (if enabled).
func (bf *BloomFilter) Stats() Stats {
	if bf.threadSafe {
		bf.mu.RLock()
		defer bf.mu.RUnlock()
	}

	count := atomic.LoadUint64(&bf.count)
	bitsSet := bf.bitset.Count()
	loadFactor := float64(bitsSet) / float64(bf.m)

	// Theoretical FP based on parameters
	var expectedFP float64
	if bf.config.Capacity > 0 {
		expectedFP = EstimateFalsePositiveRate(bf.m, bf.k, bf.config.Capacity)
	} else {
		// If capacity was not specified, use actual count
		expectedFP = EstimateFalsePositiveRate(bf.m, bf.k, count)
	}

	// Estimated FP based on actual load
	// Formula: FP ≈ (bitsSet/m)^k
	estimatedFP := math.Pow(loadFactor, float64(bf.k))

	stats := Stats{
		M:           bf.m,
		K:           bf.k,
		Capacity:    bf.config.Capacity,
		Count:       count,
		BitsSet:     bitsSet,
		LoadFactor:  loadFactor,
		ExpectedFP:  expectedFP,
		EstimatedFP: estimatedFP,
		MemoryBytes: MemorySize(bf.m),
		HasherName:  bf.hasher.Name(),
	}

	// Add operational metrics if enabled
	if bf.metrics != nil {
		stats.TotalAdds = bf.metrics.GetAdds()
		stats.TotalTests = bf.metrics.GetTests()
		stats.PositiveTests = bf.metrics.GetPositiveTests()
	}

	return stats
}
