package bloom

// Config содержит параметры конфигурации для создания Bloom фильтра
type Config struct {
	// Capacity - ожидаемое количество элементов
	Capacity uint64

	// FalsePositive - желаемая вероятность ложных срабатываний (должна быть между 0 и 1)
	FalsePositive float64

	// M - размер битового массива в битах (если указано, используется вместо автоматического расчета)
	M uint64

	// K - количество хэш-функций (если указано, используется вместо автоматического расчета)
	K uint

	// Hasher - хэш-функция для использования (по умолчанию MurmurHasher)
	Hasher Hasher

	// ThreadSafe - использовать ли встроенную синхронизацию (по умолчанию true)
	ThreadSafe bool

	// EnableMetrics - включить ли сбор метрик (по умолчанию false)
	EnableMetrics bool

	// Logger - логгер для использования (по умолчанию NoOpLogger)
	Logger Logger
}

// Option определяет функцию для конфигурирования Bloom фильтра
type Option func(*Config)

// WithCapacity устанавливает ожидаемое количество элементов
func WithCapacity(capacity uint64) Option {
	return func(c *Config) {
		c.Capacity = capacity
	}
}

// WithFalsePositive устанавливает желаемую вероятность ложных срабатываний
func WithFalsePositive(fp float64) Option {
	return func(c *Config) {
		c.FalsePositive = fp
	}
}

// WithSize устанавливает размер битового массива и количество хэш-функций явно.
// Используйте эту опцию для полного контроля над параметрами фильтра.
func WithSize(m uint64, k uint) Option {
	return func(c *Config) {
		c.M = m
		c.K = k
	}
}

// WithHasher устанавливает хэш-функцию для использования
//
// Доступные реализации:
//   - NewMurmurHasher() - по умолчанию, лучший баланс скорости и качества
//   - NewFNVHasher() - быстрый, хорош для коротких строк
//   - NewXXHasher() - очень быстрый, отличное распределение
//   - NewCustomHasher() - для своих реализаций
func WithHasher(hasher Hasher) Option {
	return func(c *Config) {
		c.Hasher = hasher
	}
}

// WithThreadSafe включает/выключает встроенную синхронизацию.
// По умолчанию true (thread-safe).
// Отключайте только если вы уверены, что фильтр будет использоваться
// только из одной горутины или у вас есть внешняя синхронизация.
func WithThreadSafe(enabled bool) Option {
	return func(c *Config) {
		c.ThreadSafe = enabled
	}
}

// WithMetrics включает сбор детальных метрик операций.
// Метрики включают счетчики Add/Test операций и позволяют
// анализировать использование фильтра.
func WithMetrics() Option {
	return func(c *Config) {
		c.EnableMetrics = true
	}
}

// WithLogger устанавливает логгер для использования
//
// Доступные реализации:
//   - &NoOpLogger{} - по умолчанию, ничего не логирует
//   - NewStdLogger(level) - простой логгер в stdout
//   - Ваша реализация интерфейса Logger
func WithLogger(logger Logger) Option {
	return func(c *Config) {
		c.Logger = logger
	}
}

// defaultConfig возвращает конфигурацию по умолчанию
func defaultConfig() *Config {
	return &Config{
		ThreadSafe:    true,
		EnableMetrics: false,
		Logger:        &NoOpLogger{},
		Hasher:        nil, // будет установлен MurmurHasher при создании фильтра
	}
}

// validate проверяет корректность конфигурации
func (c *Config) validate() error {
	// Если заданы явные параметры M и K
	if c.M > 0 || c.K > 0 {
		if c.M == 0 {
			return ErrInvalidParameters
		}
		if c.K == 0 {
			return ErrInvalidParameters
		}
		// Явные параметры имеют приоритет, Capacity и FalsePositive не проверяем
		return nil
	}

	// Иначе проверяем Capacity и FalsePositive для автоматического расчета
	if c.Capacity == 0 {
		return ErrInvalidCapacity
	}

	if c.FalsePositive <= 0 || c.FalsePositive >= 1 {
		return ErrInvalidFalsePositive
	}

	return nil
}

// calculateParameters вычисляет M и K на основе Capacity и FalsePositive
func (c *Config) calculateParameters() {
	// Если M и K уже заданы явно, не пересчитываем
	if c.M > 0 && c.K > 0 {
		return
	}

	// Автоматический расчет оптимальных параметров
	c.M = OptimalM(c.Capacity, c.FalsePositive)
	c.K = OptimalK(c.Capacity, c.M)
}
