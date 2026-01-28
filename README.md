# Bloom Filter

[![Go Reference](https://pkg.go.dev/badge/github.com/germangorelkin/bloom-filter.svg)](https://pkg.go.dev/github.com/germangorelkin/bloom-filter)
[![Go Report Card](https://goreportcard.com/badge/github.com/germangorelkin/bloom-filter)](https://goreportcard.com/report/github.com/germangorelkin/bloom-filter)
[![codecov](https://codecov.io/gh/germangorelkin/bloom-filter/branch/main/graph/badge.svg)](https://codecov.io/gh/germangorelkin/bloom-filter)

High-performance and flexible Bloom Filter library for Go with concurrent access support, metrics, and extensible architecture.

## Features

- ✅ **Thread-Safe**: Built-in synchronization for safe use in concurrent environments
- ⚡ **High Performance**: ~30-40 ns/op for Add/Test operations
- 🎯 **Accurate Calculations**: Automatic calculation of optimal parameters for a given capacity and FP rate
- 🔧 **Flexible Configuration**: Option pattern for configuring all aspects of the filter
- 📊 **Metrics**: Optional collection of detailed operation statistics
- 🔌 **Extensibility**: Interfaces for custom hash functions and bitsets
- 🚀 **Multiple Hashers**: MurmurHash3 (default), FNV-1a, xxHash, or custom
- 📝 **Logging**: Pluggable logging via Logger interface
- ✨ **87.6% test coverage**: Comprehensive tests including concurrent and race detector checks

## Installation

```bash
go get github.com/germangorelkin/bloom-filter
```

## Quick Start

```go
package main

import (
    "fmt"
    "log"
    
    "github.com/germangorelkin/bloom-filter"
)

func main() {
    // Create filter for 10000 elements with 1% false positive rate
    bf, err := bloom.New(10000, 0.01)
    if err != nil {
        log.Fatal(err)
    }
    
    // Add elements
    bf.AddString("user@example.com")
    bf.AddString("admin@example.com")
    
    // Test elements
    fmt.Println(bf.TestString("user@example.com"))   // true
    fmt.Println(bf.TestString("guest@example.com"))  // false (probably)
    
    // Statistics
    stats := bf.Stats()
    fmt.Printf("Elements: %d, Load: %.2f%%, FP rate: %.4f\n",
        stats.Count, stats.LoadFactor*100, stats.EstimatedFP)
}
```

## Usage

### Creating a Filter

#### Automatic Parameter Calculation

```go
// Basic creation: capacity and false positive rate
bf, err := bloom.New(10000, 0.01)

// With additional options
bf, err := bloom.New(10000, 0.01,
    bloom.WithHasher(bloom.NewXXHasher()),
    bloom.WithMetrics(),
    bloom.WithLogger(bloom.NewStdLogger(bloom.LevelInfo)),
)
```

#### Explicit Parameter Specification

```go
// For full control over bitset size and number of hashes
m := uint64(95851)  // bitset size
k := uint(7)        // number of hash functions

bf, err := bloom.NewWithSize(m, k)
```

### Basic Operations

```go
// Add elements
err := bf.Add([]byte("data"))
err = bf.AddString("string data")

// Test elements
exists := bf.Test([]byte("data"))
exists = bf.TestString("string data")

// Reset filter
bf.Reset()

// Get statistics
stats := bf.Stats()
```

### Configuration

#### Choosing a Hash Function

```go
// MurmurHash3 (default) - best balance of speed and quality
bf, _ := bloom.New(10000, 0.01)  // uses MurmurHash3

// FNV-1a - good for short strings
bf, _ := bloom.New(10000, 0.01,
    bloom.WithHasher(bloom.NewFNVHasher()),
)

// xxHash - max performance
bf, _ := bloom.New(10000, 0.01,
    bloom.WithHasher(bloom.NewXXHasher()),
)

// Custom hash function
customHasher := bloom.NewCustomHasher("my-hash", func(data []byte, k uint) []uint64 {
    hashes := make([]uint64, k)
    // ... your implementation ...
    return hashes
})

bf, _ := bloom.New(10000, 0.01,
    bloom.WithHasher(customHasher),
)
```

#### Enabling Metrics

```go
bf, _ := bloom.New(10000, 0.01,
    bloom.WithMetrics(),
)

// ... operations ...

stats := bf.Stats()
fmt.Printf("Total Adds:  %d\n", stats.TotalAdds)
fmt.Printf("Total Tests: %d\n", stats.TotalTests)
fmt.Printf("Positive Tests: %d\n", stats.PositiveTests)
```

#### Logging

```go
// Built-in logger
logger := bloom.NewStdLogger(bloom.LevelInfo)

bf, _ := bloom.New(10000, 0.01,
    bloom.WithLogger(logger),
)

// Or your own logger implementing bloom.Logger interface
type MyLogger struct{}

func (l *MyLogger) Info(msg string, keysAndValues ...interface{}) {
    // ...
}

func (l *MyLogger) Error(msg string, err error, keysAndValues ...interface{}) {
    // ...
}

func (l *MyLogger) Debug(msg string, keysAndValues ...interface{}) {
    // ...
}

bf, _ := bloom.New(10000, 0.01,
    bloom.WithLogger(&MyLogger{}),
)
```

### Concurrent Access

The filter is thread-safe by default:

```go
bf, _ := bloom.New(100000, 0.01)

var wg sync.WaitGroup

// Concurrent writers
for i := 0; i < 10; i++ {
    wg.Add(1)
    go func(id int) {
        defer wg.Done()
        for j := 0; j < 1000; j++ {
            bf.AddString(fmt.Sprintf("writer-%d:item-%d", id, j))
        }
    }(i)
}

// Concurrent readers
for i := 0; i < 5; i++ {
    wg.Add(1)
    go func(id int) {
        defer wg.Done()
        for j := 0; j < 1000; j++ {
            bf.TestString(fmt.Sprintf("reader-%d:check-%d", id, j))
        }
    }(i)
}

wg.Wait()
```

### Statistics

```go
stats := bf.Stats()

// Filter parameters
stats.M           // uint64 - bitset size (bits)
stats.K           // uint   - number of hash functions
stats.Capacity    // uint64 - expected capacity

// Current state
stats.Count       // uint64 - number of added elements
stats.BitsSet     // uint64 - number of set bits
stats.LoadFactor  // float64 - load factor (0.0 - 1.0)

// False positive probabilities
stats.ExpectedFP  // float64 - expected (based on parameters)
stats.EstimatedFP // float64 - estimated (based on actual load)

// Metrics (if EnableMetrics=true)
stats.TotalAdds     // uint64 - number of Add operations
stats.TotalTests    // uint64 - number of Test operations
stats.PositiveTests // uint64 - number of positive Tests

// Misc
stats.MemoryBytes // uint64 - size in bytes
stats.HasherName  // string - hasher name
```

## Examples

Full working examples are located in the [examples/](examples/) directory:

- [basic](examples/basic/main.go) - basic usage
- [concurrent](examples/concurrent/main.go) - concurrent access
- [metrics](examples/metrics/main.go) - usage with metrics and logging
- [custom_hasher](examples/custom_hasher/main.go) - custom hash functions

Running examples:

```bash
cd examples/basic && go run main.go
cd examples/concurrent && go run main.go
cd examples/metrics && go run main.go
cd examples/custom_hasher && go run main.go
```

## Performance

Benchmarks on Apple M3 Pro:

```
BenchmarkBloomFilter_Add-12             34968291   33.89 ns/op   64 B/op   1 allocs/op
BenchmarkBloomFilter_Test-12            47138618   24.51 ns/op   64 B/op   1 allocs/op
BenchmarkBloomFilter_AddParallel-12      5363883   236.0 ns/op  105 B/op   3 allocs/op
BenchmarkBloomFilter_TestParallel-12     8439836   141.2 ns/op  104 B/op   4 allocs/op

Hasher Comparison (k=7):
BenchmarkHasherComparison/Murmur3-12    56764425   20.97 ns/op   64 B/op   1 allocs/op
BenchmarkHasherComparison/FNV1a-12      23787517   49.62 ns/op   64 B/op   1 allocs/op
BenchmarkHasherComparison/XXHash-12     38551946   31.75 ns/op   64 B/op   1 allocs/op
```

### Hasher Selection Recommendations:

- **MurmurHash3** (default) - best balance of speed and distribution quality
- **xxHash** - maximum performance for large data
- **FNV-1a** - simple and fast for short strings

## Parameter Calculation

### Formulas

The library uses standard Bloom filter formulas:

**Bitset Size (m):**
```
m = -n * ln(p) / (ln(2)^2)
```

**Number of Hash Functions (k):**
```
k = (m/n) * ln(2)
```

**False Positive Probability:**
```
p = (1 - e^(-kn/m))^k
```

Where:
- `n` - expected number of elements
- `p` - desired false positive probability
- `m` - bitset size in bits
- `k` - number of hash functions

### Parameter Examples

| Capacity | FP Rate | Bits (m) | Memory  | Hash (k) |
|----------|---------|----------|---------|----------|
| 1,000    | 1%      | 9,586    | 1.2 KB  | 7        |
| 10,000   | 1%      | 95,851   | 11.7 KB | 7        |
| 100,000  | 1%      | 958,506  | 117 KB  | 7        |
| 1,000,000| 1%      | 9,585,059| 1.17 MB | 7        |
| 10,000   | 0.1%    | 143,776  | 17.5 KB | 10       |

**Key Takeaways:**
- Number of hash functions (k) depends only on FP rate
- Memory grows linearly with capacity
- ~10 bits per element required for FP=1%
- ~14 bits per element required for FP=0.1%

## Architecture

The library is designed with extensibility in mind:

### Core Interfaces

```go
// Filter - interface for all filter types
type Filter interface {
    Add(data []byte) error
    AddString(s string) error
    Test(data []byte) bool
    TestString(s string) bool
    Reset()
    Stats() Stats
}

// Hasher - interface for hash functions
type Hasher interface {
    Hash(data []byte, k uint) []uint64
    Name() string
}

// BitSet - interface for bitset
type BitSet interface {
    Set(index uint64)
    Test(index uint64) bool
    Clear()
    Size() uint64
    Count() uint64
}

// Logger - interface for logging
type Logger interface {
    Info(msg string, keysAndValues ...interface{})
    Error(msg string, err error, keysAndValues ...interface{})
    Debug(msg string, keysAndValues ...interface{})
}
```

This makes it easy to add:
- New filter types (Counting, Scalable, etc.)
- New hash functions
- New bitset implementations (compressed, mmap, partitioned)
- Integration with any logging system

## Testing

```bash
# Run all tests
go test ./...

# With race detector
go test -race ./...

# With coverage
go test -cover ./...

# Benchmarks
go test -bench=. -benchmem ./...
```

Current coverage: **87.6%**

## Roadmap

### v1.1
- [ ] Serialization (JSON, Binary, Gob)
- [ ] Merge operation to combine filters

### v2.0
- [ ] Counting Bloom Filter (with deletion support)
- [ ] Scalable Bloom Filter (dynamic expansion)
- [ ] Partitioned Bloom Filter (for distributed systems)
- [ ] TTL/Expiration support

## License

MIT License - see [LICENSE](LICENSE) file for details

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## References

- [Bloom filter on Wikipedia](https://en.wikipedia.org/wiki/Bloom_filter)
- [Space/Time Trade-offs in Hash Coding with Allowable Errors (Burton Bloom, 1970)](https://dl.acm.org/doi/10.1145/362686.362692)
- [Go Documentation](https://pkg.go.dev/github.com/germangorelkin/bloom-filter)

## Author

**German Gorelkin** - [GitHub](https://github.com/germangorelkin)