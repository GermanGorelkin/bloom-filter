package main

import (
	"fmt"
	"log"

	"github.com/germangorelkin/bloom-filter"
)

func main() {
	fmt.Println("=== Basic Bloom Filter Example ===")
	fmt.Println()

	// Создание фильтра для 10000 элементов с 1% вероятностью false positive
	bf, err := bloom.New(10000, 0.01)
	if err != nil {
		log.Fatal(err)
	}

	// Добавление элементов
	fmt.Println("Adding elements...")
	users := []string{
		"user:alice@example.com",
		"user:bob@example.com",
		"user:charlie@example.com",
		"user:diana@example.com",
	}

	for _, user := range users {
		if err := bf.AddString(user); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("  Added: %s\n", user)
	}

	// Проверка существующих элементов
	fmt.Println("\nTesting existing elements:")
	for _, user := range users {
		exists := bf.TestString(user)
		fmt.Printf("  %s: %v\n", user, exists)
	}

	// Проверка несуществующих элементов
	fmt.Println("\nTesting non-existent elements:")
	nonExistent := []string{
		"user:eve@example.com",
		"user:frank@example.com",
	}

	for _, user := range nonExistent {
		exists := bf.TestString(user)
		fmt.Printf("  %s: %v\n", user, exists)
	}

	// Получение статистики
	fmt.Println("\n=== Filter Statistics ===")
	stats := bf.Stats()
	fmt.Printf("Capacity:       %d\n", stats.Capacity)
	fmt.Printf("Elements added: %d\n", stats.Count)
	fmt.Printf("Bits set:       %d / %d\n", stats.BitsSet, stats.M)
	fmt.Printf("Load factor:    %.4f\n", stats.LoadFactor)
	fmt.Printf("Hash functions: %d (%s)\n", stats.K, stats.HasherName)
	fmt.Printf("Memory usage:   %d bytes (%.2f KB)\n", stats.MemoryBytes, float64(stats.MemoryBytes)/1024)
	fmt.Printf("Expected FP:    %.4f (%.2f%%)\n", stats.ExpectedFP, stats.ExpectedFP*100)
	fmt.Printf("Estimated FP:   %.4f (%.2f%%)\n", stats.EstimatedFP, stats.EstimatedFP*100)
}
