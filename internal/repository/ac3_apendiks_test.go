package repository

import (
	"math/big"
	"testing"

	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/domain"
)

// AC-3: nilai akhir sesuai rumus Apendiks 2.1.2 (Rubrik Penilaian Capstone Project):
// Nilai Akhir = jumlah(Bobot Aspek (%) x Skor Aspek / 100), 4 asesmen x 25%, 12 aspek.
// Bobot di bawah disalin dari tabel apendiks (persen dari nilai akhir), sebagai pembanding
// yang tidak bergantung pada seed. Skor aspek hanyalah contoh pilihan tim penguji, bukan
// angka dari dosen; yang dibuktikan adalah rumusnya.
var apendiksAspek = []struct {
	komponen string
	nama     string // awalan nama kriteria di seed
	bobot    int    // persen dari nilai akhir menurut apendiks
	skor     int
}{
	{"user-requirement", "1.1", 8, 90}, {"user-requirement", "1.2", 7, 80}, {"user-requirement", "1.3", 10, 70},
	{"laporan-progress", "2.1", 8, 85}, {"laporan-progress", "2.2", 7, 60}, {"laporan-progress", "2.3", 10, 75},
	{"laporan-akhir", "3.1", 10, 88}, {"laporan-akhir", "3.2", 10, 66}, {"laporan-akhir", "3.3", 5, 100},
	{"presentasi-akhir", "4.1", 5, 0}, {"presentasi-akhir", "4.2", 10, 79}, {"presentasi-akhir", "4.3", 10, 91},
}

func TestAC3_NilaiAkhirSesuaiRumusApendiks(t *testing.T) {
	db := bukaDBTes(t)

	// Hitungan langsung menurut apendiks: sum(bobot x skor / 100), tepat dengan big.Rat.
	harapan := new(big.Rat)
	sumBobot := 0
	for _, a := range apendiksAspek {
		harapan.Add(harapan, big.NewRat(int64(a.bobot*a.skor), 100))
		sumBobot += a.bobot
	}
	if sumBobot != 100 {
		t.Fatalf("bobot apendiks berjumlah %d, want 100", sumBobot)
	}

	// Hitungan sistem: bobot kriteria dan bobot komponen dari seed, lewat fungsi domain yang dipakai server.
	var komponen []domain.KomponenNilai
	for _, kode := range []string{"user-requirement", "laporan-progress", "laporan-akhir", "presentasi-akhir"} {
		var bobotKomponen int
		var rubrikID int64
		if err := db.QueryRow(`SELECT bobot_komponen, rubrik_id FROM komponen WHERE kode = $1`, kode).Scan(&bobotKomponen, &rubrikID); err != nil {
			t.Fatal(err)
		}
		rows, err := db.Query(`SELECT id, bobot, nama FROM kriteria WHERE rubrik_id = $1 ORDER BY id`, rubrikID)
		if err != nil {
			t.Fatal(err)
		}
		var kriteria []domain.Kriteria
		skor := map[int64]int{}
		for rows.Next() {
			var k domain.Kriteria
			var nama string
			if err := rows.Scan(&k.ID, &k.Bobot, &nama); err != nil {
				t.Fatal(err)
			}
			kriteria = append(kriteria, k)
			ditemukan := false
			for _, a := range apendiksAspek {
				if a.komponen == kode && len(nama) >= 3 && nama[:3] == a.nama {
					skor[k.ID] = a.skor
					// Bobot seed = bobot apendiks x 4 (bobot per komponen berjumlah 100).
					if k.Bobot != a.bobot*4 {
						t.Errorf("bobot seed %s = %d, want %d (apendiks %d%% x 4)", a.nama, k.Bobot, a.bobot*4, a.bobot)
					}
					ditemukan = true
				}
			}
			if !ditemukan {
				t.Errorf("kriteria seed %q tidak ada di apendiks", nama)
			}
		}
		rows.Close()
		total, err := domain.HitungTotalPenilai(kriteria, skor)
		if err != nil {
			t.Fatal(err)
		}
		komponen = append(komponen, domain.KomponenNilai{Kode: kode, BobotKomponen: bobotKomponen, NilaiGabungan: total.FloatString(2)})
	}

	got, err := domain.HitungNilaiAkhir(komponen)
	if err != nil {
		t.Fatal(err)
	}
	if want := domain.BulatDuaDesimal(harapan); got != want {
		t.Fatalf("nilai akhir sistem = %s, rumus apendiks = %s", got, want)
	}
}
