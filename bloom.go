package bloom

import (
	"math"
	"sync"
	"sync/atomic"
)

// Filter определяет интерфейс для всех типов фильтров.
// Позволяет добавлять в будущем другие реализации (Counting, Scalable и т.д.)
type Filter interface {
	// Add добавляет элемент в фильтр
	Add(data []byte) error

	// AddString добавляет строку в фильтр
	AddString(s string) error

	// Test проверяет, возможно ли элемент находится в фильтре
	Test(data []byte) bool

	// TestString проверяет, возможно ли строка находится в фильтре
	TestString(s string) bool

	// Reset очищает фильтр (все элементы удаляются)
	Reset()

	// Stats возвращает статистику фильтра
	Stats() Stats
}

// BloomFilter - классическая реализация Bloom фильтра.
//
// Bloom фильтр - это вероятностная структура данных для проверки принадлежности элемента множеству.
// Ключевые свойства:
//   - Нет false negatives: если элемент был добавлен, Test всегда вернет true
//   - Возможны false positives: Test может вернуть true для элементов, которые не были добавлены
//   - Компактность: использует значительно меньше памяти чем хранение всех элементов
//   - Производительность: O(k) для Add и Test, где k - количество хэш-функций
//
// BloomFilter является thread-safe по умолчанию.
type BloomFilter struct {
	// mu обеспечивает thread-safety для операций с фильтром
	// RLock используется для чтения (Test), Lock для записи (Add, Reset)
	mu sync.RWMutex

	// config содержит конфигурацию фильтра
	config *Config

	// Компоненты фильтра (через интерфейсы для расширяемости)
	bitset BitSet
	hasher Hasher

	// Параметры фильтра
	m uint64 // размер битового массива в битах
	k uint   // количество хэш-функций

	// Observability
	metrics *Metrics // nil если метрики выключены
	logger  Logger

	// Счетчики
	count uint64 // количество добавленных элементов (atomic)

	// threadSafe указывает, используется ли синхронизация
	threadSafe bool
}

// New создает новый Bloom фильтр с автоматическим расчетом параметров.
//
// Параметры:
//   - capacity: ожидаемое количество элементов
//   - falsePositive: желаемая вероятность ложных срабатываний (0 < fp < 1)
//   - opts: дополнительные опции конфигурации
//
// Размер битового массива (m) и количество хэш-функций (k) вычисляются автоматически
// для достижения заданной вероятности false positive при указанной capacity.
//
// Пример:
//
//	// Фильтр для 10000 элементов с 1% вероятностью FP
//	bf, err := bloom.New(10000, 0.01)
//	if err != nil {
//	    log.Fatal(err)
//	}
//
//	// С дополнительными опциями
//	bf, err := bloom.New(10000, 0.01,
//	    bloom.WithHasher(bloom.NewXXHasher()),
//	    bloom.WithMetrics(),
//	    bloom.WithLogger(bloom.NewStdLogger(bloom.LevelInfo)),
//	)
func New(capacity uint64, falsePositive float64, opts ...Option) (*BloomFilter, error) {
	// Создаем базовую конфигурацию
	config := defaultConfig()
	config.Capacity = capacity
	config.FalsePositive = falsePositive

	// Применяем пользовательские опции
	for _, opt := range opts {
		opt(config)
	}

	// Валидируем конфигурацию
	if err := config.validate(); err != nil {
		return nil, err
	}

	// Вычисляем оптимальные параметры
	config.calculateParameters()

	return newFromConfig(config)
}

// NewWithSize создает Bloom фильтр с явно заданными параметрами.
//
// Используйте эту функцию, если хотите полный контроль над размером
// битового массива и количеством хэш-функций.
//
// Параметры:
//   - m: размер битового массива в битах
//   - k: количество хэш-функций
//   - opts: дополнительные опции конфигурации
//
// Пример:
//
//	// Фильтр с точными параметрами
//	bf, err := bloom.NewWithSize(95851, 7)
func NewWithSize(m uint64, k uint, opts ...Option) (*BloomFilter, error) {
	config := defaultConfig()
	config.M = m
	config.K = k

	// Применяем пользовательские опции
	for _, opt := range opts {
		opt(config)
	}

	// Валидируем конфигурацию
	if err := config.validate(); err != nil {
		return nil, err
	}

	return newFromConfig(config)
}

// newFromConfig создает BloomFilter из конфигурации (внутренняя функция)
func newFromConfig(config *Config) (*BloomFilter, error) {
	// Инициализируем компоненты
	bitset := NewStandardBitSet(config.M)

	hasher := config.Hasher
	if hasher == nil {
		hasher = NewMurmurHasher() // по умолчанию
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

	// Логируем создание фильтра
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

// Add добавляет элемент в фильтр.
//
// После добавления элемента, Test для этого элемента всегда будет возвращать true.
// Операция идемпотентна - повторное добавление того же элемента безопасно.
//
// Возвращает ошибку, если data пустой.
func (bf *BloomFilter) Add(data []byte) error {
	if len(data) == 0 {
		return ErrEmptyData
	}

	if bf.threadSafe {
		bf.mu.Lock()
		defer bf.mu.Unlock()
	}

	// Получаем k хэшей для данных
	hashes := bf.hasher.Hash(data, bf.k)

	// Устанавливаем соответствующие биты
	for _, h := range hashes {
		index := h % bf.m
		bf.bitset.Set(index)
	}

	// Увеличиваем счетчик элементов (atomic для корректности)
	atomic.AddUint64(&bf.count, 1)

	// Записываем метрику
	if bf.metrics != nil {
		bf.metrics.RecordAdd()
	}

	return nil
}

// AddString добавляет строку в фильтр (удобный wrapper для Add)
func (bf *BloomFilter) AddString(s string) error {
	return bf.Add([]byte(s))
}

// Test проверяет, возможно ли элемент находится в фильтре.
//
// Возвращаемые значения:
//   - true: элемент возможно находится в фильтре (может быть false positive)
//   - false: элемент точно НЕ находится в фильтре (false negatives невозможны)
//
// Вероятность false positive зависит от параметров фильтра и количества добавленных элементов.
func (bf *BloomFilter) Test(data []byte) bool {
	if len(data) == 0 {
		return false
	}

	if bf.threadSafe {
		bf.mu.RLock()
		defer bf.mu.RUnlock()
	}

	// Получаем k хэшей для данных
	hashes := bf.hasher.Hash(data, bf.k)

	// Проверяем все биты
	for _, h := range hashes {
		index := h % bf.m
		if !bf.bitset.Test(index) {
			// Хотя бы один бит не установлен - элемент точно не в фильтре
			if bf.metrics != nil {
				bf.metrics.RecordTest(false)
			}
			return false
		}
	}

	// Все биты установлены - элемент возможно в фильтре
	if bf.metrics != nil {
		bf.metrics.RecordTest(true)
	}
	return true
}

// TestString проверяет, возможно ли строка находится в фильтре (удобный wrapper для Test)
func (bf *BloomFilter) TestString(s string) bool {
	return bf.Test([]byte(s))
}

// Reset очищает фильтр, удаляя все элементы.
//
// После Reset фильтр возвращается в начальное состояние.
// Все предыдущие Add операции "забываются".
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

// Stats возвращает детальную статистику фильтра.
//
// Включает параметры фильтра, фактическое использование,
// оценки вероятности false positive и операционные метрики (если включены).
func (bf *BloomFilter) Stats() Stats {
	if bf.threadSafe {
		bf.mu.RLock()
		defer bf.mu.RUnlock()
	}

	count := atomic.LoadUint64(&bf.count)
	bitsSet := bf.bitset.Count()
	loadFactor := float64(bitsSet) / float64(bf.m)

	// Теоретическая вероятность FP на основе параметров
	var expectedFP float64
	if bf.config.Capacity > 0 {
		expectedFP = EstimateFalsePositiveRate(bf.m, bf.k, bf.config.Capacity)
	} else {
		// Если capacity не был указан, используем фактический count
		expectedFP = EstimateFalsePositiveRate(bf.m, bf.k, count)
	}

	// Оценка FP на основе фактической заполненности
	// Формула: FP ≈ (bitsSet/m)^k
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

	// Добавляем операционные метрики если они включены
	if bf.metrics != nil {
		stats.TotalAdds = bf.metrics.GetAdds()
		stats.TotalTests = bf.metrics.GetTests()
		stats.PositiveTests = bf.metrics.GetPositiveTests()
	}

	return stats
}
