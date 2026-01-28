package bloom

import (
	"fmt"
	"sync"
	"testing"
)

func TestNew(t *testing.T) {
	t.Run("creates filter with valid parameters", func(t *testing.T) {
		bf, err := New(1000, 0.01)
		if err != nil {
			t.Fatalf("New() error = %v", err)
		}
		if bf == nil {
			t.Fatal("New() returned nil filter")
		}

		stats := bf.Stats()
		if stats.M == 0 {
			t.Error("filter M should not be 0")
		}
		if stats.K == 0 {
			t.Error("filter K should not be 0")
		}
	})

	t.Run("returns error for invalid capacity", func(t *testing.T) {
		_, err := New(0, 0.01)
		if err != ErrInvalidCapacity {
			t.Errorf("New(0, 0.01) error = %v, want %v", err, ErrInvalidCapacity)
		}
	})

	t.Run("returns error for invalid false positive rate", func(t *testing.T) {
		tests := []float64{0, -0.1, 1.0, 1.5}
		for _, fp := range tests {
			_, err := New(1000, fp)
			if err != ErrInvalidFalsePositive {
				t.Errorf("New(1000, %f) error = %v, want %v", fp, err, ErrInvalidFalsePositive)
			}
		}
	})

	t.Run("accepts options", func(t *testing.T) {
		logger := NewStdLogger(LevelInfo)
		hasher := NewFNVHasher()

		bf, err := New(1000, 0.01,
			WithHasher(hasher),
			WithMetrics(),
			WithLogger(logger),
		)
		if err != nil {
			t.Fatalf("New() with options error = %v", err)
		}

		stats := bf.Stats()
		if stats.HasherName != "fnv1a" {
			t.Errorf("hasher name = %s, want fnv1a", stats.HasherName)
		}
	})
}

func TestNewWithSize(t *testing.T) {
	t.Run("creates filter with explicit size", func(t *testing.T) {
		m := uint64(10000)
		k := uint(7)

		bf, err := NewWithSize(m, k)
		if err != nil {
			t.Fatalf("NewWithSize() error = %v", err)
		}

		stats := bf.Stats()
		if stats.M != m {
			t.Errorf("M = %d, want %d", stats.M, m)
		}
		if stats.K != k {
			t.Errorf("K = %d, want %d", stats.K, k)
		}
	})

	t.Run("returns error for invalid parameters", func(t *testing.T) {
		_, err := NewWithSize(0, 5)
		if err != ErrInvalidParameters {
			t.Errorf("error = %v, want %v", err, ErrInvalidParameters)
		}

		_, err = NewWithSize(1000, 0)
		if err != ErrInvalidParameters {
			t.Errorf("error = %v, want %v", err, ErrInvalidParameters)
		}
	})
}

func TestBloomFilter_Add(t *testing.T) {
	bf, _ := New(1000, 0.01)

	t.Run("adds element successfully", func(t *testing.T) {
		err := bf.Add([]byte("test"))
		if err != nil {
			t.Errorf("Add() error = %v", err)
		}

		stats := bf.Stats()
		if stats.Count != 1 {
			t.Errorf("Count = %d, want 1", stats.Count)
		}
	})

	t.Run("returns error for empty data", func(t *testing.T) {
		err := bf.Add([]byte{})
		if err != ErrEmptyData {
			t.Errorf("Add([]) error = %v, want %v", err, ErrEmptyData)
		}
	})

	t.Run("AddString works", func(t *testing.T) {
		err := bf.AddString("test-string")
		if err != nil {
			t.Errorf("AddString() error = %v", err)
		}
	})
}

func TestBloomFilter_Test(t *testing.T) {
	bf, _ := New(1000, 0.01)

	t.Run("returns false for non-existent element", func(t *testing.T) {
		if bf.Test([]byte("nonexistent")) {
			t.Error("Test() = true for non-existent element")
		}
	})

	t.Run("returns true for added element", func(t *testing.T) {
		data := []byte("exists")
		bf.Add(data)

		if !bf.Test(data) {
			t.Error("Test() = false for added element")
		}
	})

	t.Run("TestString works", func(t *testing.T) {
		bf.AddString("string-test")
		if !bf.TestString("string-test") {
			t.Error("TestString() = false for added string")
		}
	})

	t.Run("returns false for empty data", func(t *testing.T) {
		if bf.Test([]byte{}) {
			t.Error("Test([]) should return false")
		}
	})
}

func TestBloomFilter_NoFalseNegatives(t *testing.T) {
	bf, _ := New(1000, 0.01)

	// Добавляем элементы
	elements := []string{
		"apple", "banana", "cherry", "date", "elderberry",
		"fig", "grape", "honeydew", "kiwi", "lemon",
	}

	for _, elem := range elements {
		bf.AddString(elem)
	}

	// Проверяем, что все добавленные элементы находятся
	for _, elem := range elements {
		if !bf.TestString(elem) {
			t.Errorf("False negative for element: %s", elem)
		}
	}
}

func TestBloomFilter_FalsePositiveRate(t *testing.T) {
	// Создаем фильтр с известными параметрами
	capacity := uint64(1000)
	targetFP := 0.01
	bf, _ := New(capacity, targetFP)

	// Добавляем capacity элементов
	for i := uint64(0); i < capacity; i++ {
		bf.AddString(fmt.Sprintf("element-%d", i))
	}

	// Проверяем элементы, которых нет в фильтре
	numTests := 10000
	falsePositives := 0

	for i := 0; i < numTests; i++ {
		// Используем другой префикс для гарантии отсутствия
		if bf.TestString(fmt.Sprintf("nonexistent-%d", i)) {
			falsePositives++
		}
	}

	actualFP := float64(falsePositives) / float64(numTests)

	// FP rate должен быть близок к целевому (допускаем 5x отклонение)
	if actualFP > targetFP*5 {
		t.Errorf("FP rate = %.4f, want < %.4f (target: %.4f)",
			actualFP, targetFP*5, targetFP)
	}

	t.Logf("FP rate: %.4f (target: %.4f, false positives: %d/%d)",
		actualFP, targetFP, falsePositives, numTests)
}

func TestBloomFilter_Reset(t *testing.T) {
	bf, _ := New(1000, 0.01)

	// Добавляем элементы
	for i := 0; i < 100; i++ {
		bf.AddString(fmt.Sprintf("elem-%d", i))
	}

	stats := bf.Stats()
	if stats.Count != 100 {
		t.Errorf("Count before reset = %d, want 100", stats.Count)
	}

	// Сбрасываем фильтр
	bf.Reset()

	stats = bf.Stats()
	if stats.Count != 0 {
		t.Errorf("Count after reset = %d, want 0", stats.Count)
	}
	if stats.BitsSet != 0 {
		t.Errorf("BitsSet after reset = %d, want 0", stats.BitsSet)
	}

	// Проверяем, что ранее добавленные элементы больше не находятся
	for i := 0; i < 100; i++ {
		if bf.TestString(fmt.Sprintf("elem-%d", i)) {
			t.Errorf("Element elem-%d still found after reset", i)
		}
	}
}

func TestBloomFilter_Stats(t *testing.T) {
	bf, _ := New(1000, 0.01)

	// Добавляем элементы
	numElements := 500
	for i := 0; i < numElements; i++ {
		bf.AddString(fmt.Sprintf("elem-%d", i))
	}

	stats := bf.Stats()

	t.Run("count is correct", func(t *testing.T) {
		if stats.Count != uint64(numElements) {
			t.Errorf("Count = %d, want %d", stats.Count, numElements)
		}
	})

	t.Run("load factor is reasonable", func(t *testing.T) {
		if stats.LoadFactor <= 0 || stats.LoadFactor >= 1 {
			t.Errorf("LoadFactor = %f, should be between 0 and 1", stats.LoadFactor)
		}
	})

	t.Run("estimated FP increases with elements", func(t *testing.T) {
		// Создаем пустой фильтр для сравнения
		bf2, _ := New(1000, 0.01)
		emptyStats := bf2.Stats()

		// Заполненный фильтр должен иметь больший FP rate
		if stats.EstimatedFP <= emptyStats.EstimatedFP {
			t.Errorf("EstimatedFP should increase with elements")
		}
	})

	t.Run("memory size is calculated", func(t *testing.T) {
		if stats.MemoryBytes == 0 {
			t.Error("MemoryBytes should not be 0")
		}

		expectedBytes := MemorySize(stats.M)
		if stats.MemoryBytes != expectedBytes {
			t.Errorf("MemoryBytes = %d, want %d", stats.MemoryBytes, expectedBytes)
		}
	})
}

func TestBloomFilter_WithMetrics(t *testing.T) {
	bf, _ := New(1000, 0.01, WithMetrics())

	// Выполняем операции
	bf.AddString("test1")
	bf.AddString("test2")
	bf.TestString("test1") // true
	bf.TestString("test3") // false
	bf.TestString("test2") // true

	stats := bf.Stats()

	if stats.TotalAdds != 2 {
		t.Errorf("TotalAdds = %d, want 2", stats.TotalAdds)
	}
	if stats.TotalTests != 3 {
		t.Errorf("TotalTests = %d, want 3", stats.TotalTests)
	}
	if stats.PositiveTests != 2 {
		t.Errorf("PositiveTests = %d, want 2", stats.PositiveTests)
	}
}

// Тесты на concurrent access
func TestBloomFilter_ConcurrentAdd(t *testing.T) {
	bf, _ := New(10000, 0.01)

	numGoroutines := 10
	elementsPerGoroutine := 100
	var wg sync.WaitGroup

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < elementsPerGoroutine; j++ {
				bf.AddString(fmt.Sprintf("g%d-elem%d", id, j))
			}
		}(i)
	}

	wg.Wait()

	stats := bf.Stats()
	expected := uint64(numGoroutines * elementsPerGoroutine)
	if stats.Count != expected {
		t.Errorf("Count = %d, want %d", stats.Count, expected)
	}
}

func TestBloomFilter_ConcurrentTest(t *testing.T) {
	bf, _ := New(10000, 0.01)

	// Предварительно добавляем элементы
	for i := 0; i < 1000; i++ {
		bf.AddString(fmt.Sprintf("elem-%d", i))
	}

	numGoroutines := 10
	testsPerGoroutine := 100
	var wg sync.WaitGroup

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < testsPerGoroutine; j++ {
				// Проверяем существующие элементы
				bf.TestString(fmt.Sprintf("elem-%d", j))
			}
		}(i)
	}

	wg.Wait()
}

func TestBloomFilter_ConcurrentMixed(t *testing.T) {
	bf, _ := New(10000, 0.01)

	var wg sync.WaitGroup

	// Writers
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				bf.AddString(fmt.Sprintf("writer%d-elem%d", id, j))
			}
		}(i)
	}

	// Readers
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				bf.TestString(fmt.Sprintf("reader%d-test%d", id, j))
			}
		}(i)
	}

	wg.Wait()
}

// Тест с race detector
// Запустите: go test -race
func TestBloomFilter_RaceDetector(t *testing.T) {
	bf, _ := New(1000, 0.01)

	done := make(chan bool)

	// Concurrent writes
	go func() {
		for i := 0; i < 100; i++ {
			bf.AddString(fmt.Sprintf("w1-%d", i))
		}
		done <- true
	}()

	go func() {
		for i := 0; i < 100; i++ {
			bf.AddString(fmt.Sprintf("w2-%d", i))
		}
		done <- true
	}()

	// Concurrent reads
	go func() {
		for i := 0; i < 100; i++ {
			bf.TestString(fmt.Sprintf("r1-%d", i))
		}
		done <- true
	}()

	// Wait for all goroutines
	for i := 0; i < 3; i++ {
		<-done
	}
}

// Бенчмарки
func BenchmarkBloomFilter_Add(b *testing.B) {
	bf, _ := New(uint64(b.N), 0.01)
	data := []byte("benchmark-test-data")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		bf.Add(data)
	}
}

func BenchmarkBloomFilter_Test(b *testing.B) {
	bf, _ := New(10000, 0.01)

	// Предварительно добавляем элементы
	for i := 0; i < 5000; i++ {
		bf.AddString(fmt.Sprintf("elem-%d", i))
	}

	data := []byte("test-element")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		bf.Test(data)
	}
}

func BenchmarkBloomFilter_AddParallel(b *testing.B) {
	bf, _ := New(uint64(b.N), 0.01)

	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			bf.AddString(fmt.Sprintf("elem-%d", i))
			i++
		}
	})
}

func BenchmarkBloomFilter_TestParallel(b *testing.B) {
	bf, _ := New(10000, 0.01)

	// Предварительно добавляем элементы
	for i := 0; i < 5000; i++ {
		bf.AddString(fmt.Sprintf("elem-%d", i))
	}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			bf.TestString(fmt.Sprintf("elem-%d", i))
			i++
		}
	})
}
