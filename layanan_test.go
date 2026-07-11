package main

import (
	"math"
	"testing"
)

func TestHitungIPK(t *testing.T) {
	// Table-driven test mendefinisikan skenario dalam bentuk slice of anonymous struct
	tests := []struct {
		name     string
		daftar   []Nilai
		expected float64
	}{
		{
			name: "Skenario Normal",
			daftar: []Nilai{
				{SKS: 3, Mutu: 4.0}, // 12.0
				{SKS: 2, Mutu: 3.0}, // 6.0 -> (18.0 / 5) = 3.60
			},
			expected: 3.60,
		},
		{
			name: "Skenario Sempurna",
			daftar: []Nilai{
				{SKS: 3, Mutu: 4.0}, // 12.0
				{SKS: 4, Mutu: 4.0}, // 16.0 -> (28.0 / 7) = 4.00
			},
			expected: 4.00,
		},
		{
			name:     "Skenario Daftar Kosong",
			daftar:   []Nilai{}, // Menghindari division by zero
			expected: 0.0,
		},
		{
			name: "Skenario SKS Tunggal",
			daftar: []Nilai{
				{SKS: 4, Mutu: 2.5}, // 10.0 -> (10.0 / 4) = 2.50
			},
			expected: 2.50,
		},
		{
			name: "Skenario Bobot Besar",
			daftar: []Nilai{
				{SKS: 144, Mutu: 3.5}, // 504.0
				{SKS: 6, Mutu: 2.0},   // 12.0 -> (516.0 / 150) = 3.44
			},
			expected: 3.44,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := HitungIPK(tc.daftar)

			// Menggunakan epsilon (toleransi kecil) untuk komparasi float64 yang aman
			if math.Abs(got-tc.expected) > 0.001 {
				t.Errorf("HitungIPK() = %.2f, expected %.2f", got, tc.expected)
			}
		})
	}
}
