package bloom

import (
	"sync"
	"time"
)

// Metrics собирает статистику операций фильтра.
// Используется только если EnableMetrics=true при создании фильтра.
type Metrics struct {
	mu sync.RWMutex

	// Счетчики операций
	adds          uint64
	tests         uint64
	positiveTests uint64

	// Timestamps для расчета throughput
	lastAdd  time.Time
	lastTest time.Time
}

// NewMetrics создает новый экземпляр Metrics
func NewMetrics() *Metrics {
	now := time.Now()
	return &Metrics{
		lastAdd:  now,
		lastTest: now,
	}
}

// RecordAdd записывает операцию добавления элемента
func (m *Metrics) RecordAdd() {
	m.mu.Lock()
	m.adds++
	m.lastAdd = time.Now()
	m.mu.Unlock()
}

// RecordTest записывает операцию проверки элемента
func (m *Metrics) RecordTest(positive bool) {
	m.mu.Lock()
	m.tests++
	if positive {
		m.positiveTests++
	}
	m.lastTest = time.Now()
	m.mu.Unlock()
}

// Reset сбрасывает все счетчики метрик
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

// GetAdds возвращает количество операций Add
func (m *Metrics) GetAdds() uint64 {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.adds
}

// GetTests возвращает количество операций Test
func (m *Metrics) GetTests() uint64 {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.tests
}

// GetPositiveTests возвращает количество положительных результатов Test
func (m *Metrics) GetPositiveTests() uint64 {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.positiveTests
}

// Stats содержит статистику фильтра
type Stats struct {
	// Параметры фильтра
	M        uint64 // размер битового массива в битах
	K        uint   // количество хэш-функций
	Capacity uint64 // ожидаемое количество элементов

	// Фактические метрики
	Count      uint64  // количество добавленных элементов
	BitsSet    uint64  // количество установленных бит
	LoadFactor float64 // заполненность (BitsSet / M)

	// Вероятности false positive
	ExpectedFP  float64 // теоретическая вероятность FP (на основе параметров)
	EstimatedFP float64 // оценка FP на основе фактической заполненности

	// Операционные метрики (если EnableMetrics=true)
	TotalAdds     uint64
	TotalTests    uint64
	PositiveTests uint64

	// Использование памяти
	MemoryBytes uint64 // размер в байтах

	// Имя хэш-функции
	HasherName string
}
