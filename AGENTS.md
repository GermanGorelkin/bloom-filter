# AGENTS.md - Bloom Filter Library

This file provides guidelines for AI agents working on the Bloom Filter Go library.

## Build Commands

### Building the library
```bash
go build ./...
```

### Building examples
```bash
cd examples/basic && go build
cd examples/concurrent && go build
cd examples/metrics && go build
cd examples/custom_hasher && go build
```

### Installing dependencies
```bash
go mod download
```

## Test Commands

### Run all tests
```bash
go test ./...
```

### Run tests with race detection
```bash
go test -race ./...
```

### Run tests with coverage
```bash
go test -cover ./...
go test -coverprofile=coverage.txt -covermode=atomic ./...
```

### Run a specific test
```bash
go test -run TestNew ./...
go test -run "TestNew/creates_filter_with_valid_parameters" ./...
```

### Run benchmarks
```bash
go test -bench=. -benchmem ./...
```

### Run a specific benchmark
```bash
go test -bench=BenchmarkAdd ./...
```

## Lint and Code Quality

### golangci-lint
The project uses `golangci-lint` for linting (configured in CI). Run:
```bash
golangci-lint run --timeout=5m
```

### Go vet
```bash
go vet ./...
```

### Static analysis
```bash
go run honnef.co/go/tools/cmd/staticcheck@latest ./...
```

## Code Style Guidelines

### Imports
- Group imports: standard library, third-party packages, local packages
- Use `goimports` to automatically format imports
- Example:
```go
import (
    "math"
    "sync"
    "sync/atomic"

    "github.com/cespare/xxhash/v2"
    "github.com/spaolacci/murmur3"
)
```

### Formatting
- Use `gofmt` or `go fmt` to format code
- Line length: aim for 100 characters, but not strictly enforced
- Use tabs for indentation (Go standard)

### Naming Conventions
- **Interfaces**: Use `-er` suffix where appropriate (e.g., `Hasher`, `Logger`, `BitSet`)
- **Structs**: PascalCase, descriptive names (e.g., `BloomFilter`, `StandardBitSet`)
- **Methods**: PascalCase for exported, camelCase for private
- **Variables**: camelCase, descriptive names
- **Constants**: CamelCase or UPPER_SNAKE_CASE for exported constants
- **Error variables**: Prefix with `Err` (e.g., `ErrInvalidCapacity`)

### Types
- Use Go's built-in types where appropriate
- For Bloom Filter parameters:
  - `m`: `uint64` for bit array size
  - `k`: `uint` for number of hash functions
  - `n`: `uint64` for element count
- Use `atomic` operations for counters in concurrent contexts

### Error Handling
- Define error variables in `errors.go` with descriptive messages
- Use `errors.New` for static error messages
- Return errors from public functions that can fail
- Validate parameters at function entry and return appropriate errors
- Document errors in function comments

### Thread Safety
- Use `sync.RWMutex` for thread-safe operations
- Lock with `Lock()` for write operations (`Add`, `Reset`)
- Lock with `RLock()` for read operations (`Test`)
- Use `defer mu.Unlock()` or `defer mu.RUnlock()`
- Use atomic operations for counters (`atomic.AddUint64`, `atomic.LoadUint64`)

### Documentation
- Document all exported types, functions, and methods
- Use GoDoc-style comments (start with name of entity)
- Include examples in comments where helpful
- Write comprehensive README and architecture docs

### Testing Patterns
- Use table-driven tests for multiple test cases
- Use `t.Run` for subtests to organize test output
- Test both success and error cases
- Include property-based tests for statistical properties
- Test concurrent access with race detector enabled
- Benchmark critical operations

## Project-Specific Conventions

### Interface Design
The library is built around these core interfaces for extensibility:

1. **`Filter`** - Main interface for all filter types
2. **`BitSet`** - Interface for bit array implementations
3. **`Hasher`** - Interface for hash functions
4. **`Logger`** - Interface for structured logging

When adding new implementations, follow the existing patterns:
- Implement the appropriate interface
- Provide a constructor function (e.g., `NewCustomHasher`)
- Add comprehensive tests

### Option Pattern
Configuration uses functional options:
- Define `Option` type: `type Option func(*Config)`
- Create `WithXxx` functions that return `Option`
- Apply options in constructor functions
- Example: `WithHasher(hasher)`, `WithMetrics()`

### Hash Function Optimization
Hash functions generate `k` hashes from 2 base hashes for performance:
```go
func (m *MurmurHasher) Hash(data []byte, k uint) []uint64 {
    h1, h2 := murmur3.Sum128(data)
    hashes := make([]uint64, k)
    for i := uint(0); i < k; i++ {
        hashes[i] = h1 + uint64(i)*h2
    }
    return hashes
}
```

### Bit Array Implementation
- Use `[]uint64` for bit storage (not `[]byte`)
- Calculate word index: `index / 64`
- Calculate bit index: `index % 64`
- Use bitwise operations: `|` for set, `&` for test

### Metrics Collection
- Metrics are optional (nil check before recording)
- Use pointer to `Metrics` struct (nil if disabled)
- Record operations: `RecordAdd()`, `RecordTest(positive bool)`
- No performance overhead when metrics disabled

### Language
- Documentation is primarily in Russian (README, comments)
- Code identifiers and error messages in English
- Maintain consistency with existing codebase

## CI/CD Pipeline

The project uses GitHub Actions with three workflows:
1. **Test** - Runs tests on multiple OS/Go versions with race detection and coverage
2. **Lint** - Runs `golangci-lint` for code quality
3. **Build** - Builds library and examples

## Development Workflow

1. **Make changes** - Follow code style guidelines
2. **Run tests** - Ensure all tests pass: `go test ./...`
3. **Run race detector** - `go test -race ./...`
4. **Run linter** - `golangci-lint run`
5. **Check coverage** - Aim for >80% coverage
6. **Update documentation** - Keep README and examples current

## Useful References

- [Effective Go](https://golang.org/doc/effective_go)
- [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)
- [Project README](/README.md) - Comprehensive documentation
- [Architecture Plan](/.plans/2026-01-08_001.md) - Detailed design decisions