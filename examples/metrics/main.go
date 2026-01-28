package main

import (
	"fmt"
	"log"

	"github.com/germangorelkin/bloom-filter"
)

func main() {
	fmt.Println("=== Bloom Filter with Metrics Example ===")
	fmt.Println()

	// Создание фильтра с включенными метриками и логированием
	logger := bloom.NewStdLogger(bloom.LevelInfo)

	bf, err := bloom.New(10000, 0.01,
		bloom.WithMetrics(),
		bloom.WithLogger(logger),
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("\n=== Performing Operations ===")

	// Добавляем элементы
	fmt.Println("\nAdding 100 elements...")
	for i := 0; i < 100; i++ {
		bf.AddString(fmt.Sprintf("user-%d", i))
	}

	// Проверяем существующие элементы (должны быть найдены)
	fmt.Println("Testing 50 existing elements...")
	for i := 0; i < 50; i++ {
		bf.TestString(fmt.Sprintf("user-%d", i))
	}

	// Проверяем несуществующие элементы (могут быть false positives)
	fmt.Println("Testing 50 non-existent elements...")
	falsePositives := 0
	for i := 1000; i < 1050; i++ {
		if bf.TestString(fmt.Sprintf("user-%d", i)) {
			falsePositives++
		}
	}

	// Получаем детальную статистику
	stats := bf.Stats()

	fmt.Println("\n=== Detailed Statistics ===")
	fmt.Println("\nFilter Parameters:")
	fmt.Printf("  Capacity:          %d elements\n", stats.Capacity)
	fmt.Printf("  Bit array size:    %d bits\n", stats.M)
	fmt.Printf("  Hash functions:    %d (%s)\n", stats.K, stats.HasherName)
	fmt.Printf("  Memory usage:      %d bytes (%.2f KB)\n", stats.MemoryBytes, float64(stats.MemoryBytes)/1024)

	fmt.Println("\nCurrent State:")
	fmt.Printf("  Elements added:    %d\n", stats.Count)
	fmt.Printf("  Bits set:          %d / %d\n", stats.BitsSet, stats.M)
	fmt.Printf("  Load factor:       %.4f (%.2f%%)\n", stats.LoadFactor, stats.LoadFactor*100)

	fmt.Println("\nFalse Positive Rates:")
	fmt.Printf("  Expected FP:       %.4f (%.2f%%)\n", stats.ExpectedFP, stats.ExpectedFP*100)
	fmt.Printf("  Estimated FP:      %.4f (%.2f%%)\n", stats.EstimatedFP, stats.EstimatedFP*100)
	fmt.Printf("  Actual FP:         %d / 50 tests (%.2f%%)\n", falsePositives, float64(falsePositives)*2)

	fmt.Println("\nOperation Metrics:")
	fmt.Printf("  Total Adds:        %d\n", stats.TotalAdds)
	fmt.Printf("  Total Tests:       %d\n", stats.TotalTests)
	fmt.Printf("  Positive Tests:    %d\n", stats.PositiveTests)
	fmt.Printf("  Negative Tests:    %d\n", stats.TotalTests-stats.PositiveTests)

	// Демонстрация Reset
	fmt.Println("\n=== Testing Reset ===")
	fmt.Println("Resetting filter...")
	bf.Reset()

	statsAfterReset := bf.Stats()
	fmt.Printf("Elements after reset: %d\n", statsAfterReset.Count)
	fmt.Printf("Bits set after reset: %d\n", statsAfterReset.BitsSet)

	// Проверяем, что ранее добавленные элементы больше не находятся
	stillFound := 0
	for i := 0; i < 10; i++ {
		if bf.TestString(fmt.Sprintf("user-%d", i)) {
			stillFound++
		}
	}
	fmt.Printf("Elements still found: %d / 10 (should be 0 or very few)\n", stillFound)
}
