package bloom

import "testing"

func TestStandardBitSet_SetAndTest(t *testing.T) {
	bs := NewStandardBitSet(1000)

	// Проверяем, что все биты изначально не установлены
	for i := uint64(0); i < 1000; i++ {
		if bs.Test(i) {
			t.Errorf("bit %d should not be set initially", i)
		}
	}

	// Устанавливаем несколько бит
	testIndices := []uint64{0, 1, 63, 64, 65, 127, 128, 500, 999}
	for _, idx := range testIndices {
		bs.Set(idx)
	}

	// Проверяем, что установленные биты действительно установлены
	for _, idx := range testIndices {
		if !bs.Test(idx) {
			t.Errorf("bit %d should be set", idx)
		}
	}

	// Проверяем, что другие биты не установлены
	for i := uint64(2); i < 63; i++ {
		if bs.Test(i) {
			t.Errorf("bit %d should not be set", i)
		}
	}
}

func TestStandardBitSet_OutOfBounds(t *testing.T) {
	bs := NewStandardBitSet(100)

	// Попытка установить бит вне диапазона (не должна паниковать)
	bs.Set(100)
	bs.Set(1000)

	// Попытка проверить бит вне диапазона (должна вернуть false)
	if bs.Test(100) {
		t.Error("Test(100) should return false for size=100")
	}
	if bs.Test(1000) {
		t.Error("Test(1000) should return false for size=100")
	}
}

func TestStandardBitSet_Clear(t *testing.T) {
	bs := NewStandardBitSet(1000)

	// Устанавливаем несколько бит
	for i := uint64(0); i < 100; i++ {
		bs.Set(i)
	}

	// Проверяем, что биты установлены
	count := bs.Count()
	if count != 100 {
		t.Errorf("Count() = %d, want 100", count)
	}

	// Очищаем все биты
	bs.Clear()

	// Проверяем, что все биты очищены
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

	// Изначально счетчик должен быть 0
	if count := bs.Count(); count != 0 {
		t.Errorf("Count() = %d, want 0", count)
	}

	// Устанавливаем 10 бит
	for i := uint64(0); i < 10; i++ {
		bs.Set(i)
	}

	if count := bs.Count(); count != 10 {
		t.Errorf("Count() = %d, want 10", count)
	}

	// Устанавливаем уже установленные биты (не должно увеличивать счетчик)
	for i := uint64(0); i < 10; i++ {
		bs.Set(i)
	}

	if count := bs.Count(); count != 10 {
		t.Errorf("Count() after re-setting = %d, want 10", count)
	}

	// Устанавливаем еще 5 бит
	for i := uint64(10); i < 15; i++ {
		bs.Set(i)
	}

	if count := bs.Count(); count != 15 {
		t.Errorf("Count() = %d, want 15", count)
	}
}

func TestStandardBitSet_AllBits(t *testing.T) {
	// Тест с установкой всех бит
	size := uint64(256)
	bs := NewStandardBitSet(size)

	for i := uint64(0); i < size; i++ {
		bs.Set(i)
	}

	// Проверяем, что все биты установлены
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
	// Тест на границах 64-битных слов
	bs := NewStandardBitSet(256)

	// Устанавливаем биты на границах слов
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

// Бенчмарки
func BenchmarkBitSet_Set(b *testing.B) {
	bs := NewStandardBitSet(100000)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		bs.Set(uint64(i % 100000))
	}
}

func BenchmarkBitSet_Test(b *testing.B) {
	bs := NewStandardBitSet(100000)
	// Предварительно устанавливаем некоторые биты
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
	// Устанавливаем половину бит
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
		// Устанавливаем некоторые биты перед Clear
		for j := uint64(0); j < 1000; j++ {
			bs.Set(j)
		}
		bs.Clear()
	}
}
