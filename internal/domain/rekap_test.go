package domain

import "testing"

func TestHitungNilaiAkhir(t *testing.T) {
	tests := []struct {
		name     string
		komponen []KomponenNilai
		want     string
	}{
		{
			name: "empat komponen sama rata 25%",
			komponen: []KomponenNilai{
				{Kode: "user-requirement", BobotKomponen: 25, NilaiGabungan: "80.00"},
				{Kode: "laporan-progress", BobotKomponen: 25, NilaiGabungan: "84.00"},
				{Kode: "laporan-akhir", BobotKomponen: 25, NilaiGabungan: "88.00"},
				{Kode: "presentasi-akhir", BobotKomponen: 25, NilaiGabungan: "92.00"},
			},
			want: "86.00",
		},
		{
			name: "pembulatan setengah ke atas sekali di akhir (tanpa float)",
			komponen: []KomponenNilai{
				{Kode: "k1", BobotKomponen: 25, NilaiGabungan: "80.01"},
				{Kode: "k2", BobotKomponen: 25, NilaiGabungan: "80.01"},
				{Kode: "k3", BobotKomponen: 25, NilaiGabungan: "80.00"},
				{Kode: "k4", BobotKomponen: 25, NilaiGabungan: "80.00"},
			},
			// (80.01*0.25 + 80.01*0.25 + 80.00*0.25 + 80.00*0.25) = 80.005 -> 80.01
			want: "80.01",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := HitungNilaiAkhir(tc.komponen)
			if err != nil {
				t.Fatalf("err = %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestHitungNilaiAkhir_Galat(t *testing.T) {
	if _, err := HitungNilaiAkhir(nil); err != ErrBobotKomponenTidakValid {
		t.Fatalf("err = %v, want ErrBobotKomponenTidakValid", err)
	}
	if _, err := HitungNilaiAkhir([]KomponenNilai{{Kode: "k1", BobotKomponen: 50, NilaiGabungan: "80.00"}}); err != ErrBobotKomponenTidakValid {
		t.Fatalf("err = %v, want ErrBobotKomponenTidakValid", err)
	}
	if _, err := HitungNilaiAkhir([]KomponenNilai{{Kode: "k1", BobotKomponen: 100, NilaiGabungan: "bukan-angka"}}); err != ErrNilaiKomponenTidakValid {
		t.Fatalf("err = %v, want ErrNilaiKomponenTidakValid", err)
	}
}
