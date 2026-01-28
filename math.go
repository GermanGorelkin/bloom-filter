package bloom

import "math"

// OptimalM вычисляет оптимальный размер битового массива (m) на основе
// ожидаемого количества элементов (n) и желаемой вероятности ложных срабатываний (p).
//
// Формула: m = -n * ln(p) / (ln(2)^2)
//
// Параметры:
//   - n: ожидаемое количество элементов
//   - p: желаемая вероятность false positive (должна быть между 0 и 1)
//
// Возвращает размер битового массива в битах.
func OptimalM(n uint64, p float64) uint64 {
	m := -float64(n) * math.Log(p) / (math.Ln2 * math.Ln2)
	return uint64(math.Ceil(m))
}

// OptimalK вычисляет оптимальное количество хэш-функций (k) на основе
// ожидаемого количества элементов (n) и размера битового массива (m).
//
// Формула: k = (m/n) * ln(2)
//
// Параметры:
//   - n: ожидаемое количество элементов
//   - m: размер битового массива в битах
//
// Возвращает оптимальное количество хэш-функций.
func OptimalK(n, m uint64) uint {
	if n == 0 {
		return 1
	}
	k := (float64(m) / float64(n)) * math.Ln2
	result := uint(math.Ceil(k))
	if result == 0 {
		return 1
	}
	return result
}

// EstimateFalsePositiveRate оценивает вероятность false positive для
// заданных параметров фильтра.
//
// Формула: p = (1 - e^(-kn/m))^k
//
// Параметры:
//   - m: размер битового массива в битах
//   - k: количество хэш-функций
//   - n: количество добавленных элементов
//
// Возвращает оценку вероятности false positive.
func EstimateFalsePositiveRate(m uint64, k uint, n uint64) float64 {
	if m == 0 || k == 0 {
		return 1.0
	}
	// p = (1 - e^(-kn/m))^k
	exponent := -float64(k) * float64(n) / float64(m)
	return math.Pow(1-math.Exp(exponent), float64(k))
}

// EstimateCapacity оценивает максимальное количество элементов,
// которое можно добавить в фильтр для достижения заданной вероятности false positive.
//
// Обратная формула от OptimalM:
// n = -m * (ln(2)^2) / ln(p)
//
// Параметры:
//   - m: размер битового массива в битах
//   - k: количество хэш-функций
//   - p: желаемая вероятность false positive
//
// Возвращает оценку максимальной емкости.
func EstimateCapacity(m uint64, p float64) uint64 {
	if p <= 0 || p >= 1 {
		return 0
	}
	// n = -m * (ln(2)^2) / ln(p)
	n := -float64(m) * math.Ln2 * math.Ln2 / math.Log(p)
	return uint64(math.Ceil(n))
}

// MemorySize возвращает размер памяти в байтах, необходимый для
// битового массива размером m бит.
func MemorySize(m uint64) uint64 {
	// Округляем вверх до целого числа uint64 слов
	words := (m + 63) / 64
	return words * 8 // 8 байт на uint64
}
