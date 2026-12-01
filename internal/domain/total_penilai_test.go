package domain

import (
	"errors"
	"testing"
)

func TestHitungTotalPenilai(t *testing.T) {
	kriteria := []Kriteria{{ID: 1, Bobot: 32}, {ID: 2, Bobot: 28}, {ID: 3, Bobot: 40}}

	tests := []struct {
		nama string
		skor map[int64]int
		want string
		err  error
	}{
		{"skor campuran", map[int64]int{1: 80, 2: 70, 3: 70}, "73.20", nil},
		{"skor lain", map[int64]int{1: 80, 2: 70, 3: 90}, "81.20", nil},
		{"semua nol", map[int64]int{1: 0, 2: 0, 3: 0}, "0.00", nil},
		{"semua seratus", map[int64]int{1: 100, 2: 100, 3: 100}, "100.00", nil},
		{"satu kriteria kosong", map[int64]int{1: 80, 2: 70}, "", ErrSkorKriteriaKosong},
		{"skor di atas 100", map[int64]int{1: 101, 2: 70, 3: 70}, "", ErrSkorDiLuarRentang},
		{"skor negatif", map[int64]int{1: -1, 2: 70, 3: 70}, "", ErrSkorDiLuarRentang},
	}
	for _, tc := range tests {
		t.Run(tc.nama, func(t *testing.T) {
			got, err := HitungTotalPenilai(kriteria, tc.skor)
			if !errors.Is(err, tc.err) {
				t.Fatalf("err = %v, want %v", err, tc.err)
			}
			if tc.err == nil && BulatDuaDesimal(got) != tc.want {
				t.Fatalf("total = %s, want %s", BulatDuaDesimal(got), tc.want)
			}
		})
	}
}

func TestHitungTotalPenilaiBobotTidakValid(t *testing.T) {
	skor := map[int64]int{1: 80, 2: 70}
	if _, err := HitungTotalPenilai(nil, skor); !errors.Is(err, ErrBobotKriteriaTidakValid) {
		t.Fatalf("tanpa kriteria: err = %v", err)
	}
	salah := []Kriteria{{ID: 1, Bobot: 50}, {ID: 2, Bobot: 49}}
	if _, err := HitungTotalPenilai(salah, skor); !errors.Is(err, ErrBobotKriteriaTidakValid) {
		t.Fatalf("bobot 99: err = %v", err)
	}
}
