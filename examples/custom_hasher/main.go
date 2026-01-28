package main

import (
	"fmt"
	"hash/crc32"
	"log"

	"github.com/germangorelkin/bloom-filter"
)

func main() {
	fmt.Println("=== Custom Hasher Example ===")
	fmt.Println()

	// Example 1: Using built-in FNV hasher
	fmt.Println("Example 1: Using FNV hasher")
	bf1, err := bloom.New(10000, 0.01,
		bloom.WithHasher(bloom.NewFNVHasher()),
	)
	if err != nil {
		log.Fatal(err)
	}

	bf1.AddString("test")
	stats1 := bf1.Stats()
	fmt.Printf("  Hasher: %s\n", stats1.HasherName)
	fmt.Printf("  Test('test'): %v\n\n", bf1.TestString("test"))

	// Example 2: Using xxHash (fastest)
	fmt.Println("Example 2: Using xxHash (fastest)")
	bf2, err := bloom.New(10000, 0.01,
		bloom.WithHasher(bloom.NewXXHasher()),
	)
	if err != nil {
		log.Fatal(err)
	}

	bf2.AddString("test")
	stats2 := bf2.Stats()
	fmt.Printf("  Hasher: %s\n", stats2.HasherName)
	fmt.Printf("  Test('test'): %v\n\n", bf2.TestString("test"))

	// Example 3: Custom hash function (CRC32)
	fmt.Println("Example 3: Custom hash function (CRC32)")

	// Create a custom hasher based on CRC32
	customHasher, err := bloom.NewCustomHasher("crc32", func(data []byte, k uint) []uint64 {
		// Use CRC32 to generate base hashes
		crc32Table := crc32.MakeTable(crc32.IEEE)
		hash1 := uint64(crc32.Checksum(data, crc32Table))

		// For the second hash, add a prefix
		prefixed := append([]byte{0xFF}, data...)
		hash2 := uint64(crc32.Checksum(prefixed, crc32Table))

		// Generate k hashes from two base hashes
		hashes := make([]uint64, k)
		for i := uint(0); i < k; i++ {
			hashes[i] = hash1 + uint64(i)*hash2
		}
		return hashes
	})
	if err != nil {
		log.Fatal(err)
	}

	bf3, err := bloom.New(10000, 0.01,
		bloom.WithHasher(customHasher),
	)
	if err != nil {
		log.Fatal(err)
	}

	bf3.AddString("test")
	stats3 := bf3.Stats()
	fmt.Printf("  Hasher: %s\n", stats3.HasherName)
	fmt.Printf("  Test('test'): %v\n\n", bf3.TestString("test"))

	// Performance comparison (simple test)
	fmt.Println("=== Performance Comparison ===")

	hashers := []struct {
		name   string
		hasher bloom.Hasher
	}{
		{"MurmurHash3 (default)", bloom.NewMurmurHasher()},
		{"FNV1a", bloom.NewFNVHasher()},
		{"xxHash", bloom.NewXXHasher()},
		{"CRC32 (custom)", customHasher},
	}

	numElements := 1000
	data := make([]string, numElements)
	for i := 0; i < numElements; i++ {
		data[i] = fmt.Sprintf("element-%d", i)
	}

	for _, h := range hashers {
		bf, _ := bloom.New(uint64(numElements), 0.01, bloom.WithHasher(h.hasher))

		// Add all elements
		for _, elem := range data {
			bf.AddString(elem)
		}

		// Test all elements
		for _, elem := range data {
			bf.TestString(elem)
		}

		stats := bf.Stats()
		fmt.Printf("%-25s Load: %.4f, Memory: %d bytes\n",
			h.name+":", stats.LoadFactor, stats.MemoryBytes)
	}

	fmt.Println("\n💡 Tip: Use MurmurHash3 (default) for best balance of speed and quality.")
	fmt.Println("         Use xxHash for maximum performance.")
	fmt.Println("         Use custom hashers for specific requirements.")
}
