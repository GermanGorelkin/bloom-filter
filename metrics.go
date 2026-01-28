package bloom

import (
	"sync"
	"time"
)

// Metrics collects filter operation statistics.
// Used only if EnableMetrics=true when creating the filter.
type Metrics struct {
	mu sync.RWMutex

	// Operation counters
	adds          uint64
	tests         uint64
	positiveTests uint64

	// Timestamps for throughput calculation
	lastAdd  time.Time
	lastTest time.Time
}

// NewMetrics creates a new Metrics instance
func NewMetrics() *Metrics {
	now := time.Now()
	return &Metrics{
		lastAdd:  now,
		lastTest: now,
	}
}

// RecordAdd records an element addition operation
func (m *Metrics) RecordAdd() {
	m.mu.Lock()
	m.adds++
	m.lastAdd = time.Now()
	m.mu.Unlock()
}

// RecordTest records an element test operation
func (m *Metrics) RecordTest(positive bool) {
	m.mu.Lock()
	m.tests++
	if positive {
		m.positiveTests++
	}
	m.lastTest = time.Now()
	m.mu.Unlock()
}

// Reset resets all metric counters
func (m *Metrics) Reset() {
	m.mu.Lock()
	m.adds = 0
	m.tests = 0
	m.positiveTests = 0
	now := time.Now()
	m.lastAdd = now
	m.lastTest = now
	m.mu.Unlock()
}

// GetAdds returns the number of Add operations
func (m *Metrics) GetAdds() uint64 {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.adds
}

// GetTests returns the number of Test operations
func (m *Metrics) GetTests() uint64 {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.tests
}

// GetPositiveTests returns the number of positive Test results
func (m *Metrics) GetPositiveTests() uint64 {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.positiveTests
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
