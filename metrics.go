package bloom

import (
	"sync/atomic"
	"time"
)

// Metrics collects filter operation statistics.
// Used only if EnableMetrics=true when creating the filter.
// Uses atomic operations for lock-free updates.
type Metrics struct {
	// Operation counters (atomic)
	adds          atomic.Uint64
	tests         atomic.Uint64
	positiveTests atomic.Uint64

	// Timestamps for throughput calculation (atomic via unix nano)
	lastAddNano  atomic.Int64
	lastTestNano atomic.Int64
}

// NewMetrics creates a new Metrics instance
func NewMetrics() *Metrics {
	m := &Metrics{}
	now := time.Now().UnixNano()
	m.lastAddNano.Store(now)
	m.lastTestNano.Store(now)
	return m
}

// RecordAdd records an element addition operation
func (m *Metrics) RecordAdd() {
	m.adds.Add(1)
	m.lastAddNano.Store(time.Now().UnixNano())
}

// RecordTest records an element test operation
func (m *Metrics) RecordTest(positive bool) {
	m.tests.Add(1)
	if positive {
		m.positiveTests.Add(1)
	}
	m.lastTestNano.Store(time.Now().UnixNano())
}

// Reset resets all metric counters
func (m *Metrics) Reset() {
	m.adds.Store(0)
	m.tests.Store(0)
	m.positiveTests.Store(0)
	now := time.Now().UnixNano()
	m.lastAddNano.Store(now)
	m.lastTestNano.Store(now)
}

// GetAdds returns the number of Add operations
func (m *Metrics) GetAdds() uint64 {
	return m.adds.Load()
}

// GetTests returns the number of Test operations
func (m *Metrics) GetTests() uint64 {
	return m.tests.Load()
}

// GetPositiveTests returns the number of positive Test results
func (m *Metrics) GetPositiveTests() uint64 {
	return m.positiveTests.Load()
}

// GetLastAddTime returns the time of the last Add operation
func (m *Metrics) GetLastAddTime() time.Time {
	return time.Unix(0, m.lastAddNano.Load())
}

// GetLastTestTime returns the time of the last Test operation
func (m *Metrics) GetLastTestTime() time.Time {
	return time.Unix(0, m.lastTestNano.Load())
}

// Stats contains filter statistics
type Stats struct {
	// Filter parameters
	M        uint64 // bitset size in bits
	K        uint   // number of hash functions
	Capacity uint64 // expected number of elements

	// Actual metrics
	Count      uint64  // number of added elements
	BitsSet    uint64  // number of set bits
	LoadFactor float64 // load factor (BitsSet / M)

	// False positive probabilities
	ExpectedFP  float64 // theoretical FP probability (based on parameters)
	EstimatedFP float64 // estimated FP based on actual load

	// Operational metrics (if EnableMetrics=true)
	TotalAdds     uint64
	TotalTests    uint64
	PositiveTests uint64

	// Memory usage
	MemoryBytes uint64 // size in bytes

	// Hash function name
	HasherName string
}
