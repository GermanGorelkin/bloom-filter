package main

import (
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/germangorelkin/bloom-filter"
)

func main() {
	fmt.Println("=== Concurrent Bloom Filter Example ===")
	fmt.Println()

	// Создание thread-safe фильтра
	bf, err := bloom.New(100000, 0.01)
	if err != nil {
		log.Fatal(err)
	}

	var wg sync.WaitGroup
	numWriters := 5
	numReaders := 3
	itemsPerWriter := 1000

	fmt.Printf("Starting %d writers and %d readers...\n\n", numWriters, numReaders)
	start := time.Now()

	// Запускаем writers (concurrent adds)
	for i := 0; i < numWriters; i++ {
		wg.Add(1)
		go func(writerID int) {
			defer wg.Done()
			for j := 0; j < itemsPerWriter; j++ {
				key := fmt.Sprintf("writer-%d:item-%d", writerID, j)
				if err := bf.AddString(key); err != nil {
					log.Printf("Writer %d error: %v", writerID, err)
					return
				}
			}
			fmt.Printf("Writer %d: added %d items\n", writerID, itemsPerWriter)
		}(i)
	}

	// Запускаем readers (concurrent tests)
	for i := 0; i < numReaders; i++ {
		wg.Add(1)
		go func(readerID int) {
			defer wg.Done()
			found := 0
			notFound := 0

			for j := 0; j < itemsPerWriter*2; j++ {
				// Проверяем как существующие, так и несуществующие элементы
				key := fmt.Sprintf("reader-%d:check-%d", readerID, j)
				if bf.TestString(key) {
					found++
				} else {
					notFound++
				}
			}
			fmt.Printf("Reader %d: found=%d, not_found=%d\n", readerID, found, notFound)
		}(i)
	}

	// Ждем завершения всех горутин
	wg.Wait()
	elapsed := time.Since(start)

	fmt.Printf("\nAll goroutines completed in %v\n", elapsed)

	// Финальная статистика
	stats := bf.Stats()
	fmt.Println("\n=== Final Statistics ===")
	fmt.Printf("Total elements: %d\n", stats.Count)
	fmt.Printf("Expected:       %d\n", numWriters*itemsPerWriter)
	fmt.Printf("Load factor:    %.4f\n", stats.LoadFactor)
	fmt.Printf("Memory usage:   %.2f KB\n", float64(stats.MemoryBytes)/1024)

	// Проверяем, что все добавленные элементы действительно в фильтре
	fmt.Println("\n=== Verification ===")
	missingCount := 0
	for i := 0; i < numWriters; i++ {
		for j := 0; j < itemsPerWriter; j++ {
			key := fmt.Sprintf("writer-%d:item-%d", i, j)
			if !bf.TestString(key) {
				missingCount++
			}
		}
	}

	if missingCount > 0 {
		fmt.Printf("WARNING: %d elements are missing (false negatives - this should not happen!)\n", missingCount)
	} else {
		fmt.Println("✓ All added elements found successfully (no false negatives)")
	}
}
