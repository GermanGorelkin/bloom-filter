package bloom

import "errors"

// Ошибки конфигурации
var (
	// ErrInvalidCapacity возвращается когда capacity <= 0
	ErrInvalidCapacity = errors.New("bloom: capacity must be greater than 0")

	// ErrInvalidFalsePositive возвращается когда false positive rate не в диапазоне (0, 1)
	ErrInvalidFalsePositive = errors.New("bloom: false positive rate must be between 0 and 1")

	// ErrInvalidParameters возвращается при некорректных параметрах m или k
	ErrInvalidParameters = errors.New("bloom: invalid parameters m or k")

	// ErrEmptyData возвращается при попытке добавить/проверить пустые данные
	ErrEmptyData = errors.New("bloom: data cannot be empty")

	// ErrNilHasher возвращается когда hasher == nil
	ErrNilHasher = errors.New("bloom: hasher cannot be nil")

	// ErrIncompatibleFilters возвращается при попытке объединить несовместимые фильтры
	ErrIncompatibleFilters = errors.New("bloom: filters are incompatible for merge")
)
