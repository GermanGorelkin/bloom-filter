package bloom

import "errors"

// Configuration errors
var (
	// ErrInvalidCapacity is returned when capacity <= 0
	ErrInvalidCapacity = errors.New("bloom: capacity must be greater than 0")

	// ErrInvalidFalsePositive is returned when false positive rate is not in range (0, 1)
	ErrInvalidFalsePositive = errors.New("bloom: false positive rate must be between 0 and 1")

	// ErrInvalidParameters is returned when m or k parameters are invalid
	ErrInvalidParameters = errors.New("bloom: invalid parameters m or k")

	// ErrEmptyData is returned when attempting to add/test empty data
	ErrEmptyData = errors.New("bloom: data cannot be empty")

	// ErrNilHasher is returned when hasher == nil
	ErrNilHasher = errors.New("bloom: hasher cannot be nil")

	// ErrIncompatibleFilters is returned when attempting to merge incompatible filters
	ErrIncompatibleFilters = errors.New("bloom: filters are incompatible for merge")
)
