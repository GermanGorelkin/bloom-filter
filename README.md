# Bloom Filter

[![Go Reference](https://pkg.go.dev/badge/github.com/germangorelkin/bloom-filter.svg)](https://pkg.go.dev/github.com/germangorelkin/bloom-filter)
[![Go Report Card](https://goreportcard.com/badge/github.com/germangorelkin/bloom-filter)](https://goreportcard.com/report/github.com/germangorelkin/bloom-filter)
[![codecov](https://codecov.io/gh/germangorelkin/bloom-filter/branch/main/graph/badge.svg)](https://codecov.io/gh/germangorelkin/bloom-filter)

Высокопроизводительная и гибкая библиотека Bloom Filter для Go с поддержкой concurrent access, метрик и расширяемой архитектурой.

## Особенности

- ✅ **Thread-Safe**: Встроенная синхронизация для безопасного использования в concurrent окружении
- ⚡ **Высокая производительность**: ~30-40 ns/op для Add/Test операций
- 🎯 **Точные расчеты**: Автоматический расчет оптимальных параметров для заданной capacity и FP rate
- 🔧 **Гибкая конфигурация**: Option pattern для настройки всех аспектов фильтра
- 📊 **Метрики**: Опциональный сбор детальной статистики операций
- 🔌 **Расширяемость**: Интерфейсы для кастомных хэш-функций и битовых массивов
- 🚀 **Множество хэшеров**: MurmurHash3 (default), FNV-1a, xxHash, или свой
- 📝 **Логирование**: Pluggable логирование через интерфейс Logger
- ✨ **87.6% test coverage**: Comprehensive тесты включая concurrent и race detector

## Установка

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
    // Создание фильтра для 10000 элементов с 1% false positive rate
    bf, err := bloom.New(10000, 0.01)
    if err != nil {
        log.Fatal(err)
    }
    
    // Добавление элементов
    bf.AddString("user@example.com")
    bf.AddString("admin@example.com")
    
    // Проверка элементов
    fmt.Println(bf.TestString("user@example.com"))   // true
    fmt.Println(bf.TestString("guest@example.com"))  // false (вероятно)
    
    // Статистика
    stats := bf.Stats()
    fmt.Printf("Elements: %d, Load: %.2f%%, FP rate: %.4f\n",
        stats.Count, stats.LoadFactor*100, stats.EstimatedFP)
}
```

## Использование

### Создание фильтра

#### Автоматический расчет параметров

```go
// Базовое создание: capacity и false positive rate
bf, err := bloom.New(10000, 0.01)

// С дополнительными опциями
bf, err := bloom.New(10000, 0.01,
    bloom.WithHasher(bloom.NewXXHasher()),
    bloom.WithMetrics(),
    bloom.WithLogger(bloom.NewStdLogger(bloom.LevelInfo)),
)
```

#### Явное указание параметров

```go
// Для полного контроля над размером битового массива и количеством хэшей
m := uint64(95851)  // размер битового массива
k := uint(7)        // количество хэш-функций

bf, err := bloom.NewWithSize(m, k)
```

### Основные операции

```go
// Добавление элементов
err := bf.Add([]byte("data"))
err = bf.AddString("string data")

// Проверка элементов
exists := bf.Test([]byte("data"))
exists = bf.TestString("string data")

// Очистка фильтра
bf.Reset()

// Получение статистики
stats := bf.Stats()
```

### Конфигурация

#### Выбор хэш-функции

```go
// MurmurHash3 (по умолчанию) - лучший баланс скорости и качества
bf, _ := bloom.New(10000, 0.01)  // использует MurmurHash3

// FNV-1a - хорош для коротких строк
bf, _ := bloom.New(10000, 0.01,
    bloom.WithHasher(bloom.NewFNVHasher()),
)

// xxHash - максимальная производительность
bf, _ := bloom.New(10000, 0.01,
    bloom.WithHasher(bloom.NewXXHasher()),
)

// Кастомная хэш-функция
customHasher := bloom.NewCustomHasher("my-hash", func(data []byte, k uint) []uint64 {
    hashes := make([]uint64, k)
    // ... ваша реализация ...
    return hashes
})

bf, _ := bloom.New(10000, 0.01,
    bloom.WithHasher(customHasher),
)
```

#### Включение метрик

```go
bf, _ := bloom.New(10000, 0.01,
    bloom.WithMetrics(),
)

// ... операции ...

stats := bf.Stats()
fmt.Printf("Total Adds:  %d\n", stats.TotalAdds)
fmt.Printf("Total Tests: %d\n", stats.TotalTests)
fmt.Printf("Positive Tests: %d\n", stats.PositiveTests)
```

#### Логирование

```go
// Встроенный логгер
logger := bloom.NewStdLogger(bloom.LevelInfo)

bf, _ := bloom.New(10000, 0.01,
    bloom.WithLogger(logger),
)

// Или свой логгер, реализующий интерфейс bloom.Logger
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

Фильтр thread-safe по умолчанию:

```go
bf, _ := bloom.New(100000, 0.01)

var wg sync.WaitGroup

// Параллельные writers
for i := 0; i < 10; i++ {
    wg.Add(1)
    go func(id int) {
        defer wg.Done()
        for j := 0; j < 1000; j++ {
            bf.AddString(fmt.Sprintf("writer-%d:item-%d", id, j))
        }
    }(i)
}

// Параллельные readers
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

### Статистика

```go
stats := bf.Stats()

// Параметры фильтра
stats.M           // uint64 - размер битового массива (биты)
stats.K           // uint   - количество хэш-функций
stats.Capacity    // uint64 - ожидаемое количество элементов

// Текущее состояние
stats.Count       // uint64 - количество добавленных элементов
stats.BitsSet     // uint64 - количество установленных бит
stats.LoadFactor  // float64 - заполненность (0.0 - 1.0)

// Вероятности false positive
stats.ExpectedFP  // float64 - теоретическая (на основе параметров)
stats.EstimatedFP // float64 - оценка на основе фактической заполненности

// Метрики (если EnableMetrics=true)
stats.TotalAdds     // uint64 - количество операций Add
stats.TotalTests    // uint64 - количество операций Test
stats.PositiveTests // uint64 - количество положительных Test

// Прочее
stats.MemoryBytes // uint64 - размер в байтах
stats.HasherName  // string - имя хэш-функции
```

## Примеры

Полные рабочие примеры находятся в директории [examples/](examples/):

- [basic](examples/basic/main.go) - базовое использование
- [concurrent](examples/concurrent/main.go) - concurrent access
- [metrics](examples/metrics/main.go) - использование с метриками и логированием
- [custom_hasher](examples/custom_hasher/main.go) - кастомные хэш-функции

Запуск примеров:

```bash
cd examples/basic && go run main.go
cd examples/concurrent && go run main.go
cd examples/metrics && go run main.go
cd examples/custom_hasher && go run main.go
```

## Производительность

Бенчмарки на Apple M3 Pro:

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

### Рекомендации по выбору хэшера:

- **MurmurHash3** (default) - лучший баланс скорости и качества распределения
- **xxHash** - максимальная производительность для больших данных
- **FNV-1a** - простой и быстрый для коротких строк

## Расчет параметров

### Формулы

Библиотека использует стандартные формулы для Bloom фильтров:

**Размер битового массива (m):**
```
m = -n * ln(p) / (ln(2)^2)
```

**Количество хэш-функций (k):**
```
k = (m/n) * ln(2)
```

**Вероятность false positive:**
```
p = (1 - e^(-kn/m))^k
```

Где:
- `n` - ожидаемое количество элементов
- `p` - желаемая вероятность false positive
- `m` - размер битового массива в битах
- `k` - количество хэш-функций

### Примеры параметров

| Capacity | FP Rate | Bits (m) | Memory  | Hash (k) |
|----------|---------|----------|---------|----------|
| 1,000    | 1%      | 9,586    | 1.2 KB  | 7        |
| 10,000   | 1%      | 95,851   | 11.7 KB | 7        |
| 100,000  | 1%      | 958,506  | 117 KB  | 7        |
| 1,000,000| 1%      | 9,585,059| 1.17 MB | 7        |
| 10,000   | 0.1%    | 143,776  | 17.5 KB | 10       |

**Основные выводы:**
- Количество хэш-функций (k) зависит только от FP rate
- Память растет линейно с capacity
- Для FP=1% требуется ~10 бит на элемент
- Для FP=0.1% требуется ~14 бит на элемент

## Архитектура

Библиотека спроектирована с расширяемостью в виду:

### Основные интерфейсы

```go
// Filter - интерфейс для всех типов фильтров
type Filter interface {
    Add(data []byte) error
    AddString(s string) error
    Test(data []byte) bool
    TestString(s string) bool
    Reset()
    Stats() Stats
}

// Hasher - интерфейс для хэш-функций
type Hasher interface {
    Hash(data []byte, k uint) []uint64
    Name() string
}

// BitSet - интерфейс для битового массива
type BitSet interface {
    Set(index uint64)
    Test(index uint64) bool
    Clear()
    Size() uint64
    Count() uint64
}

// Logger - интерфейс для логирования
type Logger interface {
    Info(msg string, keysAndValues ...interface{})
    Error(msg string, err error, keysAndValues ...interface{})
    Debug(msg string, keysAndValues ...interface{})
}
```

Это позволяет легко добавлять:
- Новые типы фильтров (Counting, Scalable, etc.)
- Новые хэш-функции
- Новые реализации битового массива (compressed, mmap, partitioned)
- Интеграцию с любыми системами логирования

## Тестирование

```bash
# Запуск всех тестов
go test ./...

# С race detector
go test -race ./...

# С покрытием
go test -cover ./...

# Бенчмарки
go test -bench=. -benchmem ./...
```

Текущее покрытие: **87.6%**

## Roadmap

### v1.1
- [ ] Serialization (JSON, Binary, Gob)
- [ ] Merge операция для объединения фильтров

### v2.0
- [ ] Counting Bloom Filter (с поддержкой удаления)
- [ ] Scalable Bloom Filter (динамическое расширение)
- [ ] Partitioned Bloom Filter (для distributed систем)
- [ ] TTL/Expiration support

## Лицензия

MIT License - see [LICENSE](LICENSE) file for details

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## Ссылки

- [Bloom filter на Wikipedia](https://en.wikipedia.org/wiki/Bloom_filter)
- [Space/Time Trade-offs in Hash Coding with Allowable Errors (Burton Bloom, 1970)](https://dl.acm.org/doi/10.1145/362686.362692)
- [Go Documentation](https://pkg.go.dev/github.com/germangorelkin/bloom-filter)

## Автор

**German Gorelkin** - [GitHub](https://github.com/germangorelkin)
