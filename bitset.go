package bloom

import "math/bits"

// BitSet defines the interface for a bit array.
// Allows swapping implementations (e.g., compressed, mmap, partitioned).
type BitSet interface {
	// Set sets the bit at the given index to 1
	Set(index uint64)

	// Test checks if the bit at the given index is set
	Test(index uint64) bool

	// Clear clears all bits (sets them to 0)
	Clear()

	// Size returns the size of the bit array in bits
	Size() uint64

	// Count returns the number of set bits
	Count() uint64
}

// StandardBitSet is the standard implementation of BitSet based on []uint64.
// Uses uint64 for efficient bitwise operations.
type StandardBitSet struct {
	bits []uint64
	size uint64
}

// NewStandardBitSet creates a new StandardBitSet with the given size in bits
func NewStandardBitSet(size uint64) *StandardBitSet {
	// Calculate the number of uint64 words needed to store size bits
	words := (size + 63) / 64
	return &StandardBitSet{
		bits: make([]uint64, words),
		size: size,
	}
}

// Set sets the bit at the given index to 1
func (bs *StandardBitSet) Set(index uint64) {
	if index >= bs.size {
		return // ignore out of range indices
	}
	wordIndex := index / 64
	bitIndex := index % 64
	bs.bits[wordIndex] |= (1 << bitIndex)
}

// Test checks if the bit at the given index is set
func (bs *StandardBitSet) Test(index uint64) bool {
	if index >= bs.size {
		return false // out of range indices are considered unset
	}
	wordIndex := index / 64
	bitIndex := index % 64
	return (bs.bits[wordIndex] & (1 << bitIndex)) != 0
}

// Clear clears all bits (sets them to 0)
func (bs *StandardBitSet) Clear() {
	for i := range bs.bits {
		bs.bits[i] = 0
	}
}

// Size returns the size of the bit array in bits
func (bs *StandardBitSet) Size() uint64 {
	return bs.size
}

// Count returns the number of set bits (popcount)
func (bs *StandardBitSet) Count() uint64 {
	var count uint64
	for _, word := range bs.bits {
		count += uint64(bits.OnesCount64(word))
	}
	return count
}
