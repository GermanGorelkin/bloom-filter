package bloom

import "math/bits"

// BitSet определяет интерфейс для битового массива.
// Позволяет заменять реализацию (например, сжатый, mmap, partitioned).
type BitSet interface {
	// Set устанавливает бит с заданным индексом в 1
	Set(index uint64)

	// Test проверяет, установлен ли бит с заданным индексом
	Test(index uint64) bool

	// Clear очищает все биты (устанавливает в 0)
	Clear()

	// Size возвращает размер битового массива в битах
	Size() uint64

	// Count возвращает количество установленных бит
	Count() uint64
}

// StandardBitSet - стандартная реализация BitSet на основе []uint64.
// Использует uint64 для эффективных битовых операций.
type StandardBitSet struct {
	bits []uint64
	size uint64
}

// NewStandardBitSet создает новый StandardBitSet с заданным размером в битах
func NewStandardBitSet(size uint64) *StandardBitSet {
	// Вычисляем количество uint64 слов, необходимых для хранения size бит
	words := (size + 63) / 64
	return &StandardBitSet{
		bits: make([]uint64, words),
		size: size,
	}
}

// Set устанавливает бит с заданным индексом в 1
func (bs *StandardBitSet) Set(index uint64) {
	if index >= bs.size {
		return // игнорируем индексы вне диапазона
	}
	wordIndex := index / 64
	bitIndex := index % 64
	bs.bits[wordIndex] |= (1 << bitIndex)
}

// Test проверяет, установлен ли бит с заданным индексом
func (bs *StandardBitSet) Test(index uint64) bool {
	if index >= bs.size {
		return false // индексы вне диапазона считаются не установленными
	}
	wordIndex := index / 64
	bitIndex := index % 64
	return (bs.bits[wordIndex] & (1 << bitIndex)) != 0
}

// Clear очищает все биты (устанавливает в 0)
func (bs *StandardBitSet) Clear() {
	for i := range bs.bits {
		bs.bits[i] = 0
	}
}

// Size возвращает размер битового массива в битах
func (bs *StandardBitSet) Size() uint64 {
	return bs.size
}

// Count возвращает количество установленных бит (popcount)
func (bs *StandardBitSet) Count() uint64 {
	var count uint64
	for _, word := range bs.bits {
		count += uint64(bits.OnesCount64(word))
	}
	return count
}
