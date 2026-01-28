package bloom

import (
	"hash/fnv"

	"github.com/cespare/xxhash/v2"
	"github.com/spaolacci/murmur3"
)

// Hasher определяет интерфейс для хэш-функций.
// Позволяет использовать разные хэш-функции и создавать кастомные реализации.
type Hasher interface {
	// Hash возвращает k хэш-значений для данных.
	// Оптимизация: генерирует k хэшей из 2 базовых вместо k вызовов хэш-функции.
	Hash(data []byte, k uint) []uint64

	// Name возвращает название хэш-функции для логирования и метрик
	Name() string
}

// MurmurHasher реализует Hasher используя MurmurHash3.
// MurmurHash3 - это стандарт индустрии для Bloom фильтров:
// - Отличное распределение
// - Высокая производительность
// - Низкое количество коллизий
type MurmurHasher struct{}

// NewMurmurHasher создает новый MurmurHasher
func NewMurmurHasher() *MurmurHasher {
	return &MurmurHasher{}
}

// Hash генерирует k хэш-значений используя MurmurHash3.
// Оптимизация: генерирует 2 базовых хэша (128 бит) и комбинирует их для получения k хэшей.
// Формула: hash_i = h1 + i*h2
func (m *MurmurHasher) Hash(data []byte, k uint) []uint64 {
	// Используем 128-битный MurmurHash3 для получения двух 64-битных хэшей
	h1, h2 := murmur3.Sum128(data)

	hashes := make([]uint64, k)
	for i := uint(0); i < k; i++ {
		// Комбинируем два базовых хэша для получения i-го хэша
		hashes[i] = h1 + uint64(i)*h2
	}
	return hashes
}

// Name возвращает название хэш-функции
func (m *MurmurHasher) Name() string {
	return "murmur3"
}

// FNVHasher реализует Hasher используя FNV-1a.
// FNV-1a - простая и быстрая хэш-функция:
// - Хорошо работает с короткими строками
// - Очень быстрая
// - Простая реализация
// - Подходит для небольших фильтров
type FNVHasher struct{}

// NewFNVHasher создает новый FNVHasher
func NewFNVHasher() *FNVHasher {
	return &FNVHasher{}
}

// Hash генерирует k хэш-значений используя FNV-1a.
// Для генерации нескольких хэшей используем два FNV хэша с разными начальными значениями.
func (f *FNVHasher) Hash(data []byte, k uint) []uint64 {
	// Первый хэш с стандартным FNV-1a
	h1 := fnv.New64a()
	h1.Write(data)
	hash1 := h1.Sum64()

	// Второй хэш: добавляем байт-префикс для получения другого хэша
	h2 := fnv.New64a()
	h2.Write([]byte{0xFF}) // префикс
	h2.Write(data)
	hash2 := h2.Sum64()

	hashes := make([]uint64, k)
	for i := uint(0); i < k; i++ {
		hashes[i] = hash1 + uint64(i)*hash2
	}
	return hashes
}

// Name возвращает название хэш-функции
func (f *FNVHasher) Name() string {
	return "fnv1a"
}

// XXHasher реализует Hasher используя xxHash.
// xxHash - одна из самых быстрых non-cryptographic хэш-функций:
// - Исключительная производительность
// - Отличное качество распределения
// - Идеально для больших данных
// - Широко используется в production системах
type XXHasher struct{}

// NewXXHasher создает новый XXHasher
func NewXXHasher() *XXHasher {
	return &XXHasher{}
}

// Hash генерирует k хэш-значений используя xxHash.
// Использует два разных seed для генерации двух базовых хэшей.
func (x *XXHasher) Hash(data []byte, k uint) []uint64 {
	// Два хэша с разными seed
	hash1 := xxhash.Sum64(data)

	// Для второго хэша используем xxhash с префиксом
	// (более эффективно чем создавать новый hasher с seed)
	d := xxhash.New()
	d.Write([]byte{0xFF}) // префикс для получения другого хэша
	d.Write(data)
	hash2 := d.Sum64()

	hashes := make([]uint64, k)
	for i := uint(0); i < k; i++ {
		hashes[i] = hash1 + uint64(i)*hash2
	}
	return hashes
}

// Name возвращает название хэш-функции
func (x *XXHasher) Name() string {
	return "xxhash"
}

// CustomHasher позволяет использовать пользовательскую хэш-функцию.
// Полезно для специфичных случаев или экспериментов с новыми хэш-функциями.
type CustomHasher struct {
	name string
	fn   func([]byte, uint) []uint64
}

// NewCustomHasher создает CustomHasher с заданной функцией
//
// Параметры:
//   - name: название хэш-функции для логирования
//   - fn: функция, которая принимает данные и количество хэшей, возвращает slice хэшей
//
// Пример:
//
//	hasher := bloom.NewCustomHasher("my-hash", func(data []byte, k uint) []uint64 {
//	    // ваша реализация
//	    hashes := make([]uint64, k)
//	    // ... генерация хэшей ...
//	    return hashes
//	})
func NewCustomHasher(name string, fn func([]byte, uint) []uint64) *CustomHasher {
	return &CustomHasher{
		name: name,
		fn:   fn,
	}
}

// Hash вызывает пользовательскую хэш-функцию
func (c *CustomHasher) Hash(data []byte, k uint) []uint64 {
	return c.fn(data, k)
}

// Name возвращает название хэш-функции
func (c *CustomHasher) Name() string {
	return c.name
}
