package bloom

import "testing"

func TestStandardBitSet_SetAndTest(t *testing.T) {
	bs := NewStandardBitSet(1000)

	// Check that all bits are initially unset
	for i := uint64(0); i < 1000; i++ {
		if bs.Test(i) {
			t.Errorf("bit %d should not be set initially", i)
		}
	}

	// Set several bits
	testIndices := []uint64{0, 1, 63, 64, 65, 127, 128, 500, 999}
	for _, idx := range testIndices {
		bs.Set(idx)
	}

	// Check that the set bits are actually set
	for _, idx := range testIndices {
		if !bs.Test(idx) {
			t.Errorf("bit %d should be set", idx)
		}
	}

	// Check that other bits are not set
	for i := uint64(2); i < 63; i++ {
		if bs.Test(i) {
			t.Errorf("bit %d should not be set", i)
		}
	}
}

func TestStandardBitSet_OutOfBounds(t *testing.T) {
	bs := NewStandardBitSet(100)

	// Attempt to set a bit out of range (should not panic)
	bs.Set(100)
	bs.Set(1000)

	// Attempt to check a bit out of range (should return false)
	if bs.Test(100) {
		t.Error("Test(100) should return false for size=100")
	}
	if bs.Test(1000) {
		t.Error("Test(1000) should return false for size=100")
	}
}

func TestStandardBitSet_Clear(t *testing.T) {
	bs := NewStandardBitSet(1000)

	// Set several bits
	for i := uint64(0); i < 100; i++ {
		bs.Set(i)
	}

	// Check that bits are set
	count := bs.Count()
	if count != 100 {
		t.Errorf("Count() = %d, want 100", count)
	}

	// Clear all bits
	bs.Clear()

	// Check that all bits are cleared
	count = bs.Count()
	if count != 0 {
		t.Errorf("Count() after Clear() = %d, want 0", count)
	}

	for i := uint64(0); i < 100; i++ {
		if bs.Test(i) {
			t.Errorf("bit %d should not be set after Clear()", i)
		}
	}
}

func TestStandardBitSet_Size(t *testing.T) {
	tests := []uint64{64, 65, 100, 1000, 10000}

	for _, size := range tests {
		bs := NewStandardBitSet(size)
		if bs.Size() != size {
			t.Errorf("Size() = %d, want %d", bs.Size(), size)
		}
	}
}

func TestStandardBitSet_Count(t *testing.T) {
	bs := NewStandardBitSet(1000)

	// Initially the count should be 0
	if count := bs.Count(); count != 0 {
		t.Errorf("Count() = %d, want 0", count)
	}

	// Set 10 bits
	for i := uint64(0); i < 10; i++ {
		bs.Set(i)
	}

	if count := bs.Count(); count != 10 {
		t.Errorf("Count() = %d, want 10", count)
	}

	// Set already set bits (should not increase the count)
	for i := uint64(0); i < 10; i++ {
		bs.Set(i)
	}

	if count := bs.Count(); count != 10 {
		t.Errorf("Count() after re-setting = %d, want 10", count)
	}

	// Set another 5 bits
	for i := uint64(10); i < 15; i++ {
		bs.Set(i)
	}

	if count := bs.Count(); count != 15 {
		t.Errorf("Count() = %d, want 15", count)
	}
}

func TestStandardBitSet_AllBits(t *testing.T) {
	// Test with setting all bits
	size := uint64(256)
	bs := NewStandardBitSet(size)

	for i := uint64(0); i < size; i++ {
		bs.Set(i)
	}

	// Check that all bits are set
	for i := uint64(0); i < size; i++ {
		if !bs.Test(i) {
			t.Errorf("bit %d should be set", i)
		}
	}

	if count := bs.Count(); count != size {
		t.Errorf("Count() = %d, want %d", count, size)
	}
}

func TestStandardBitSet_WordBoundaries(t *testing.T) {
	// Test on 64-bit word boundaries
	bs := NewStandardBitSet(256)

	// Set bits at word boundaries
	boundaries := []uint64{0, 63, 64, 127, 128, 191, 192, 255}
	for _, idx := range boundaries {
		bs.Set(idx)
	}

	for _, idx := range boundaries {
		if !bs.Test(idx) {
			t.Errorf("bit %d (word boundary) should be set", idx)
		}
	}

	if count := bs.Count(); count != uint64(len(boundaries)) {
		t.Errorf("Count() = %d, want %d", count, len(boundaries))
	}
}

// Benchmarks
func BenchmarkBitSet_Set(b *testing.B) {
	bs := NewStandardBitSet(100000)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		bs.Set(uint64(i % 100000))
	}
}

func BenchmarkBitSet_Test(b *testing.B) {
	bs := NewStandardBitSet(100000)
	// Pre-set some bits
	for i := uint64(0); i < 10000; i++ {
		bs.Set(i)
	}
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		bs.Test(uint64(i % 100000))
	}
}

func BenchmarkBitSet_Count(b *testing.B) {
	bs := NewStandardBitSet(100000)
	// Set half of the bits
	for i := uint64(0); i < 50000; i++ {
		bs.Set(i)
	}
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		bs.Count()
	}
}

func BenchmarkBitSet_Clear(b *testing.B) {
	bs := NewStandardBitSet(100000)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		// Set some bits before Clear
		for j := uint64(0); j < 1000; j++ {
			bs.Set(j)
		}
		bs.Clear()
	}
}
