package bloom

import (
	"fmt"
	"testing"
)

// Тестовые данные
var testData = [][]byte{
	[]byte("hello"),
	[]byte("world"),
	[]byte("bloom"),
	[]byte("filter"),
	[]byte("test"),
	[]byte("data"),
	[]byte(""),
	[]byte("a"),
	[]byte("ab"),
	[]byte("abc"),
	[]byte("the quick brown fox jumps over the lazy dog"),
	[]byte("Lorem ipsum dolor sit amet, consectetur adipiscing elit"),
}

func TestMurmurHasher_Hash(t *testing.T) {
	hasher := NewMurmurHasher()

	t.Run("returns correct number of hashes", func(t *testing.T) {
		for k := uint(1); k <= 10; k++ {
			hashes := hasher.Hash([]byte("test"), k)
			if len(hashes) != int(k) {
				t.Errorf("Hash(data, %d) returned %d hashes, want %d", k, len(hashes), k)
			}
		}
	})

	t.Run("generates different hashes for different data", func(t *testing.T) {
		h1 := hasher.Hash([]byte("test1"), 5)
		h2 := hasher.Hash([]byte("test2"), 5)

		allDifferent := false
		for i := 0; i < 5; i++ {
			if h1[i] != h2[i] {
				allDifferent = true
				break
			}
		}

		if !allDifferent {
			t.Error("different data should generate at least some different hashes")
		}
	})

	t.Run("generates different hashes within same data", func(t *testing.T) {
		hashes := hasher.Hash([]byte("test"), 10)

		// Проверяем, что хэши различаются
		seen := make(map[uint64]bool)
		for _, h := range hashes {
			if seen[h] {
				t.Errorf("duplicate hash found: %d", h)
			}
			seen[h] = true
		}
	})

	t.Run("consistent hashing for same data", func(t *testing.T) {
		h1 := hasher.Hash([]byte("test"), 5)
		h2 := hasher.Hash([]byte("test"), 5)

		for i := 0; i < 5; i++ {
			if h1[i] != h2[i] {
				t.Errorf("hash[%d] not consistent: %d != %d", i, h1[i], h2[i])
			}
		}
	})

	t.Run("name returns murmur3", func(t *testing.T) {
		if name := hasher.Name(); name != "murmur3" {
			t.Errorf("Name() = %s, want murmur3", name)
		}
	})
}

func TestFNVHasher_Hash(t *testing.T) {
	hasher := NewFNVHasher()

	t.Run("returns correct number of hashes", func(t *testing.T) {
		for k := uint(1); k <= 10; k++ {
			hashes := hasher.Hash([]byte("test"), k)
			if len(hashes) != int(k) {
				t.Errorf("Hash(data, %d) returned %d hashes, want %d", k, len(hashes), k)
			}
		}
	})

	t.Run("generates different hashes for different data", func(t *testing.T) {
		h1 := hasher.Hash([]byte("test1"), 5)
		h2 := hasher.Hash([]byte("test2"), 5)

		allDifferent := false
		for i := 0; i < 5; i++ {
			if h1[i] != h2[i] {
				allDifferent = true
				break
			}
		}

		if !allDifferent {
			t.Error("different data should generate at least some different hashes")
		}
	})

	t.Run("generates different hashes within same data", func(t *testing.T) {
		hashes := hasher.Hash([]byte("test"), 10)

		seen := make(map[uint64]bool)
		for _, h := range hashes {
			if seen[h] {
				t.Errorf("duplicate hash found: %d", h)
			}
			seen[h] = true
		}
	})

	t.Run("consistent hashing for same data", func(t *testing.T) {
		h1 := hasher.Hash([]byte("test"), 5)
		h2 := hasher.Hash([]byte("test"), 5)

		for i := 0; i < 5; i++ {
			if h1[i] != h2[i] {
				t.Errorf("hash[%d] not consistent: %d != %d", i, h1[i], h2[i])
			}
		}
	})

	t.Run("name returns fnv1a", func(t *testing.T) {
		if name := hasher.Name(); name != "fnv1a" {
			t.Errorf("Name() = %s, want fnv1a", name)
		}
	})
}

func TestXXHasher_Hash(t *testing.T) {
	hasher := NewXXHasher()

	t.Run("returns correct number of hashes", func(t *testing.T) {
		for k := uint(1); k <= 10; k++ {
			hashes := hasher.Hash([]byte("test"), k)
			if len(hashes) != int(k) {
				t.Errorf("Hash(data, %d) returned %d hashes, want %d", k, len(hashes), k)
			}
		}
	})

	t.Run("generates different hashes for different data", func(t *testing.T) {
		h1 := hasher.Hash([]byte("test1"), 5)
		h2 := hasher.Hash([]byte("test2"), 5)

		allDifferent := false
		for i := 0; i < 5; i++ {
			if h1[i] != h2[i] {
				allDifferent = true
				break
			}
		}

		if !allDifferent {
			t.Error("different data should generate at least some different hashes")
		}
	})

	t.Run("generates different hashes within same data", func(t *testing.T) {
		hashes := hasher.Hash([]byte("test"), 10)

		seen := make(map[uint64]bool)
		for _, h := range hashes {
			if seen[h] {
				t.Errorf("duplicate hash found: %d", h)
			}
			seen[h] = true
		}
	})

	t.Run("consistent hashing for same data", func(t *testing.T) {
		h1 := hasher.Hash([]byte("test"), 5)
		h2 := hasher.Hash([]byte("test"), 5)

		for i := 0; i < 5; i++ {
			if h1[i] != h2[i] {
				t.Errorf("hash[%d] not consistent: %d != %d", i, h1[i], h2[i])
			}
		}
	})

	t.Run("name returns xxhash", func(t *testing.T) {
		if name := hasher.Name(); name != "xxhash" {
			t.Errorf("Name() = %s, want xxhash", name)
		}
	})
}

func TestCustomHasher(t *testing.T) {
	customFn := func(data []byte, k uint) []uint64 {
		hashes := make([]uint64, k)
		for i := uint(0); i < k; i++ {
			hashes[i] = uint64(i) * 100
		}
		return hashes
	}

	hasher := NewCustomHasher("custom", customFn)

	t.Run("uses custom function", func(t *testing.T) {
		hashes := hasher.Hash([]byte("test"), 5)
		expected := []uint64{0, 100, 200, 300, 400}

		for i := 0; i < 5; i++ {
			if hashes[i] != expected[i] {
				t.Errorf("hash[%d] = %d, want %d", i, hashes[i], expected[i])
			}
		}
	})

	t.Run("name returns custom name", func(t *testing.T) {
		if name := hasher.Name(); name != "custom" {
			t.Errorf("Name() = %s, want custom", name)
		}
	})
}

// Тест распределения хэшей (проверка качества)
func TestHashDistribution(t *testing.T) {
	hashers := []Hasher{
		NewMurmurHasher(),
		NewFNVHasher(),
		NewXXHasher(),
	}

	for _, hasher := range hashers {
		t.Run(hasher.Name(), func(t *testing.T) {
			m := uint64(1000) // размер битового массива
			counts := make([]int, m)

			// Генерируем больше тестовых данных для проверки распределения
			numSamples := 1000
			for i := 0; i < numSamples; i++ {
				data := []byte(fmt.Sprintf("test-data-%d", i))
				hashes := hasher.Hash(data, 5)
				for _, h := range hashes {
					index := h % m
					counts[index]++
				}
			}

			// Подсчитываем статистику распределения
			total := 0
			nonZero := 0
			for _, count := range counts {
				total += count
				if count > 0 {
					nonZero++
				}
			}

			// Проверяем, что распределение не слишком плохое
			// Для 1000 samples * 5 hashes = 5000 total hashes на 1000 buckets
			// Ожидаем использование хотя бы 90% buckets
			utilizationRate := float64(nonZero) / float64(m)
			if utilizationRate < 0.90 {
				t.Errorf("poor hash distribution: only %.2f%% buckets used", utilizationRate*100)
			}

			t.Logf("%s: %d/%d buckets used (%.2f%%), total hashes: %d",
				hasher.Name(), nonZero, m, utilizationRate*100, total)
		})
	}
}

// Бенчмарки для сравнения производительности хэшеров
func BenchmarkMurmurHasher(b *testing.B) {
	hasher := NewMurmurHasher()
	data := []byte("benchmark test data for bloom filter")

	b.Run("k=1", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			hasher.Hash(data, 1)
		}
	})

	b.Run("k=5", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			hasher.Hash(data, 5)
		}
	})

	b.Run("k=10", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			hasher.Hash(data, 10)
		}
	})
}

func BenchmarkFNVHasher(b *testing.B) {
	hasher := NewFNVHasher()
	data := []byte("benchmark test data for bloom filter")

	b.Run("k=1", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			hasher.Hash(data, 1)
		}
	})

	b.Run("k=5", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			hasher.Hash(data, 5)
		}
	})

	b.Run("k=10", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			hasher.Hash(data, 10)
		}
	})
}

func BenchmarkXXHasher(b *testing.B) {
	hasher := NewXXHasher()
	data := []byte("benchmark test data for bloom filter")

	b.Run("k=1", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			hasher.Hash(data, 1)
		}
	})

	b.Run("k=5", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			hasher.Hash(data, 5)
		}
	})

	b.Run("k=10", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			hasher.Hash(data, 10)
		}
	})
}

// Сравнительный бенчмарк всех хэшеров
func BenchmarkHasherComparison(b *testing.B) {
	data := []byte("benchmark test data for bloom filter")
	k := uint(7)

	hashers := []struct {
		name   string
		hasher Hasher
	}{
		{"Murmur3", NewMurmurHasher()},
		{"FNV1a", NewFNVHasher()},
		{"XXHash", NewXXHasher()},
	}

	for _, h := range hashers {
		b.Run(h.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				h.hasher.Hash(data, k)
			}
		})
	}
}

// Бенчмарк с разными размерами данных
func BenchmarkHasherDataSizes(b *testing.B) {
	hasher := NewMurmurHasher()
	k := uint(7)

	sizes := []int{10, 50, 100, 500, 1000, 5000}

	for _, size := range sizes {
		data := make([]byte, size)
		for i := range data {
			data[i] = byte(i % 256)
		}

		b.Run(fmt.Sprintf("size=%d", size), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				hasher.Hash(data, k)
			}
		})
	}
}
