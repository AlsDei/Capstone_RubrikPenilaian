package domain

import "testing"

func TestPeranBolehMenilai(t *testing.T) {
	tests := []struct {
		peran string
		want  bool
	}{
		{"dosen", true},
		{"mitra", true},
		{"koordinator", false},
		{"mahasiswa", false},
		{"", false},
		{"DOSEN", false},
	}
	for _, tc := range tests {
		t.Run(tc.peran, func(t *testing.T) {
			if got := PeranBolehMenilai(tc.peran); got != tc.want {
				t.Fatalf("PeranBolehMenilai(%q) = %v, want %v", tc.peran, got, tc.want)
			}
		})
	}
}

func TestMaksPenilaiPerKomponen(t *testing.T) {
	if MaksPenilaiPerKomponen != 4 {
		t.Fatalf("MaksPenilaiPerKomponen = %d, proposal M5-03 menetapkan 4", MaksPenilaiPerKomponen)
	}
}
