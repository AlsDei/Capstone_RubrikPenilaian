package domain

import (
	"errors"
	"testing"
)

func TestSelisihKalibrasi(t *testing.T) {
	tests := []struct {
		nama    string
		skor    []int
		selisih int
		perlu   bool
	}{
		{"kosong", nil, 0, false},
		{"satu penilai", []int{80}, 0, false},
		{"tepat 20", []int{70, 90}, 20, false},
		{"21", []int{70, 91}, 21, true},
		{"tiga penilai", []int{60, 75, 85}, 25, true},
	}
	for _, tc := range tests {
		t.Run(tc.nama, func(t *testing.T) {
			s, p := SelisihKalibrasi(tc.skor)
			if s != tc.selisih || p != tc.perlu {
				t.Fatalf("got (%d,%v), want (%d,%v)", s, p, tc.selisih, tc.perlu)
			}
		})
	}
}

func pen(nama string, s ...int) Penilaian {
	m := map[int64]int{}
	for i, v := range s {
		m[int64(i+1)] = v
	}
	return Penilaian{Penilai: nama, Skor: m}
}

func TestHitungGabungan(t *testing.T) {
	krit := []Kriteria{{1, 32}, {2, 28}, {3, 40}}
	tests := []struct {
		nama      string
		krit      []Kriteria
		pen       []Penilaian
		want      string
		kalibrasi bool
	}{
		{"contoh proposal", krit, []Penilaian{pen("A", 80, 70, 90), pen("B", 90, 75, 80)}, "81.50", false},
		{"selisih 20 aman", krit, []Penilaian{pen("A", 70, 70, 70), pen("B", 90, 70, 70)}, "73.20", false},
		{"selisih 21 menyala", krit, []Penilaian{pen("A", 70, 70, 70), pen("B", 91, 70, 70)}, "", true},
		{"setengah ke atas", []Kriteria{{1, 5}, {2, 95}}, []Penilaian{pen("A", 80, 0), pen("B", 81, 0)}, "4.03", false},
		{"satu penilai", krit, []Penilaian{pen("A", 100, 100, 100)}, "100.00", false},
	}
	for _, tc := range tests {
		t.Run(tc.nama, func(t *testing.T) {
			h, err := HitungGabungan(tc.krit, tc.pen)
			if err != nil {
				t.Fatal(err)
			}
			if h.PerluKalibrasi != tc.kalibrasi {
				t.Fatalf("kalibrasi = %v, want %v", h.PerluKalibrasi, tc.kalibrasi)
			}
			if tc.want != "" {
				if got := BulatDuaDesimal(h.NilaiGabungan); got != tc.want {
					t.Fatalf("nilai = %s, want %s", got, tc.want)
				}
			}
		})
	}
}

func TestHitungGabunganGalat(t *testing.T) {
	krit := []Kriteria{{1, 50}, {2, 50}}
	tests := []struct {
		nama string
		krit []Kriteria
		pen  []Penilaian
		want error
	}{
		{"tanpa penilaian", krit, nil, ErrTidakAdaPenilaian},
		{"bobot bukan 100", []Kriteria{{1, 50}, {2, 40}}, []Penilaian{pen("A", 1, 2)}, ErrBobotKriteriaTidakValid},
		{"tanpa kriteria", nil, []Penilaian{pen("A", 1)}, ErrBobotKriteriaTidakValid},
		{"skor kosong", krit, []Penilaian{pen("A", 80)}, ErrSkorKriteriaKosong},
		{"skor 101", krit, []Penilaian{pen("A", 80, 101)}, ErrSkorDiLuarRentang},
		{"skor negatif", krit, []Penilaian{pen("A", -1, 50)}, ErrSkorDiLuarRentang},
	}
	for _, tc := range tests {
		t.Run(tc.nama, func(t *testing.T) {
			if _, err := HitungGabungan(tc.krit, tc.pen); !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
		})
	}
}
