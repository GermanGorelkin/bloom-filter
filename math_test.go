package bloom

import (
	"math"
	"testing"
)

func TestOptimalM(t *testing.T) {
	tests := []struct {
		name string
		n    uint64
		p    float64
		want uint64
	}{
		{
			name: "1000 elements with 1% FP",
			n:    1000,
			p:    0.01,
			want: 9586, // ~9585.06
		},
		{
			name: "10000 elements with 1% FP",
			n:    10000,
			p:    0.01,
			want: 95851, // ~95850.58
		},
		{
			name: "100000 elements with 1% FP",
			n:    100000,
			p:    0.01,
			want: 958506, // ~958505.76
		},
		{
			name: "10000 elements with 0.1% FP",
			n:    10000,
			p:    0.001,
			want: 143776, // ~143775.87
		},
		{
			name: "small filter",
			n:    100,
			p:    0.05,
			want: 625, // ~624.50
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := OptimalM(tt.n, tt.p)
			// Допускаем погрешность ±1 из-за округления
			if diff := math.Abs(float64(got) - float64(tt.want)); diff > 1 {
				t.Errorf("OptimalM(%d, %f) = %d, want %d (diff: %f)", tt.n, tt.p, got, tt.want, diff)
			}
		})
	}
}

func TestOptimalK(t *testing.T) {
	tests := []struct {
		name string
		n    uint64
		m    uint64
		want uint
	}{
		{
			name: "1000 elements, m=9586",
			n:    1000,
			m:    9586,
			want: 7, // ~6.64
		},
		{
			name: "10000 elements, m=95851",
			n:    10000,
			m:    95851,
			want: 7, // ~6.64
		},
		{
			name: "10000 elements, m=143776 (0.1% FP)",
			n:    10000,
			m:    143776,
			want: 10, // ~9.97
		},
		{
			name: "edge case: n=0",
			n:    0,
			m:    1000,
			want: 1, // защита от деления на 0
		},
		{
			name: "edge case: result would be 0",
			n:    1000000,
			m:    100,
			want: 1, // минимум 1
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := OptimalK(tt.n, tt.m)
			if got != tt.want {
				t.Errorf("OptimalK(%d, %d) = %d, want %d", tt.n, tt.m, got, tt.want)
			}
		})
	}
}

func TestEstimateFalsePositiveRate(t *testing.T) {
	tests := []struct {
		name string
		m    uint64
		k    uint
		n    uint64
		want float64
	}{
		{
			name: "1000 elements with optimal params",
			m:    9586,
			k:    7,
			n:    1000,
			want: 0.01, // ~1%
		},
		{
			name: "10000 elements with optimal params",
			m:    95851,
			k:    7,
			n:    10000,
			want: 0.01, // ~1%
		},
		{
			name: "empty filter",
			m:    10000,
			k:    5,
			n:    0,
			want: 0.0, // 0 элементов = 0 FP
		},
		{
			name: "edge case: m=0",
			m:    0,
			k:    5,
			n:    100,
			want: 1.0, // максимальная вероятность FP
		},
		{
			name: "edge case: k=0",
			m:    10000,
			k:    0,
			n:    100,
			want: 1.0, // максимальная вероятность FP
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := EstimateFalsePositiveRate(tt.m, tt.k, tt.n)
			// Допускаем погрешность ±20% для нормальных случаев
			// или точное совпадение для edge cases
			if tt.want == 0.0 || tt.want == 1.0 {
				if math.Abs(got-tt.want) > 0.0001 {
					t.Errorf("EstimateFalsePositiveRate(%d, %d, %d) = %f, want %f",
						tt.m, tt.k, tt.n, got, tt.want)
				}
			} else {
				diff := math.Abs(got-tt.want) / tt.want
				if diff > 0.2 {
					t.Errorf("EstimateFalsePositiveRate(%d, %d, %d) = %f, want %f (diff: %.2f%%)",
						tt.m, tt.k, tt.n, got, tt.want, diff*100)
				}
			}
		})
	}
}

func TestEstimateCapacity(t *testing.T) {
	tests := []struct {
		name string
		m    uint64
		k    uint
		p    float64
		want uint64
	}{
		{
			name: "m=9586, k=7, p=0.01",
			m:    9586,
			k:    7,
			p:    0.01,
			want: 1000, // примерно
		},
		{
			name: "m=95851, k=7, p=0.01",
			m:    95851,
			k:    7,
			p:    0.01,
			want: 10000, // примерно
		},
		{
			name: "edge case: p=0",
			m:    10000,
			k:    5,
			p:    0.0,
			want: 0,
		},
		{
			name: "edge case: p=1",
			m:    10000,
			k:    5,
			p:    1.0,
			want: 0,
		},
		{
			name: "edge case: p<0",
			m:    10000,
			k:    5,
			p:    -0.1,
			want: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := EstimateCapacity(tt.m, tt.p)
			if tt.want == 0 {
				// Edge cases должны возвращать 0
				if got != 0 {
					t.Errorf("EstimateCapacity(%d, %d, %f) = %d, want 0", tt.m, tt.k, tt.p, got)
				}
			} else {
				// Допускаем погрешность ±20%
				diff := math.Abs(float64(got)-float64(tt.want)) / float64(tt.want)
				if diff > 0.2 {
					t.Errorf("EstimateCapacity(%d, %d, %f) = %d, want %d (diff: %.2f%%)",
						tt.m, tt.k, tt.p, got, tt.want, diff*100)
				}
			}
		})
	}
}

func TestMemorySize(t *testing.T) {
	tests := []struct {
		name string
		m    uint64
		want uint64
	}{
		{
			name: "64 bits = 8 bytes",
			m:    64,
			want: 8,
		},
		{
			name: "65 bits = 16 bytes (rounds up)",
			m:    65,
			want: 16,
		},
		{
			name: "128 bits = 16 bytes",
			m:    128,
			want: 16,
		},
		{
			name: "1000 bits",
			m:    1000,
			want: 128, // 16 * 8
		},
		{
			name: "0 bits",
			m:    0,
			want: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MemorySize(tt.m)
			if got != tt.want {
				t.Errorf("MemorySize(%d) = %d, want %d", tt.m, got, tt.want)
			}
		})
	}
}

// Бенчмарки
func BenchmarkOptimalM(b *testing.B) {
	for i := 0; i < b.N; i++ {
		OptimalM(10000, 0.01)
	}
}

func BenchmarkOptimalK(b *testing.B) {
	for i := 0; i < b.N; i++ {
		OptimalK(10000, 95851)
	}
}

func BenchmarkEstimateFalsePositiveRate(b *testing.B) {
	for i := 0; i < b.N; i++ {
		EstimateFalsePositiveRate(95851, 7, 10000)
	}
}
