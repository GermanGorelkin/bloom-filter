package bloom

// Config contains configuration parameters for creating a Bloom filter
type Config struct {
	// Capacity - expected number of elements
	Capacity uint64

	// FalsePositive - desired false positive probability (must be between 0 and 1)
	FalsePositive float64

	// M - bitset size in bits (if specified, used instead of automatic calculation)
	M uint64

	// K - number of hash functions (if specified, used instead of automatic calculation)
	K uint

	// Hasher - hash function to use (default is MurmurHasher)
	Hasher Hasher

	// ThreadSafe - whether to use built-in synchronization (default is true)
	ThreadSafe bool

	// EnableMetrics - whether to enable metric collection (default is false)
	EnableMetrics bool

	// Logger - logger to use (default is NoOpLogger)
	Logger Logger
}

// Option defines a function for configuring the Bloom filter
type Option func(*Config)

// WithCapacity sets the expected number of elements
func WithCapacity(capacity uint64) Option {
	return func(c *Config) {
		c.Capacity = capacity
	}
}

// WithFalsePositive sets the desired false positive probability
func WithFalsePositive(fp float64) Option {
	return func(c *Config) {
		c.FalsePositive = fp
	}
}

// WithSize sets the bitset size and number of hash functions explicitly.
// Use this option for full control over filter parameters.
func WithSize(m uint64, k uint) Option {
	return func(c *Config) {
		c.M = m
		c.K = k
	}
}

// WithHasher sets the hash function to use
//
// Available implementations:
//   - NewMurmurHasher() - default, best balance of speed and quality
//   - NewFNVHasher() - fast, good for short strings
//   - NewXXHasher() - very fast, excellent distribution
//   - NewCustomHasher() - for custom implementations
func WithHasher(hasher Hasher) Option {
	return func(c *Config) {
		c.Hasher = hasher
	}
}

// WithThreadSafe enables/disables built-in synchronization.
// Default is true (thread-safe).
// Disable only if you are sure that the filter will be used
// from only one goroutine or if you have external synchronization.
func WithThreadSafe(enabled bool) Option {
	return func(c *Config) {
		c.ThreadSafe = enabled
	}
}

// WithMetrics enables collection of detailed operation metrics.
// Metrics include Add/Test operation counters and allow
// analyzing filter usage.
func WithMetrics() Option {
	return func(c *Config) {
		c.EnableMetrics = true
	}
}

// WithLogger sets the logger to use
//
// Available implementations:
//   - &NoOpLogger{} - default, logs nothing
//   - NewStdLogger(level) - simple logger to stdout
//   - Your implementation of the Logger interface
func WithLogger(logger Logger) Option {
	return func(c *Config) {
		c.Logger = logger
	}
}

// defaultConfig returns the default configuration
func defaultConfig() *Config {
	return &Config{
		ThreadSafe:    true,
		EnableMetrics: false,
		Logger:        &NoOpLogger{},
		Hasher:        nil, // MurmurHasher will be set when creating the filter
	}
}

// validate checks the configuration correctness
func (c *Config) validate() error {
	// If explicit parameters M and K are set
	if c.M > 0 || c.K > 0 {
		if c.M == 0 {
			return ErrInvalidParameters
		}
		if c.K == 0 {
			return ErrInvalidParameters
		}
		// Explicit parameters take precedence, Capacity and FalsePositive are not checked
		return nil
	}

	// Otherwise check Capacity and FalsePositive for automatic calculation
	if c.Capacity == 0 {
		return ErrInvalidCapacity
	}

	if c.FalsePositive <= 0 || c.FalsePositive >= 1 {
		return ErrInvalidFalsePositive
	}

	return nil
}

// calculateParameters calculates M and K based on Capacity and FalsePositive
func (c *Config) calculateParameters() {
	// If M and K are already explicitly set, do not recalculate
	if c.M > 0 && c.K > 0 {
		return
	}

	// Automatic calculation of optimal parameters
	c.M = OptimalM(c.Capacity, c.FalsePositive)
	c.K = OptimalK(c.Capacity, c.M)
}
