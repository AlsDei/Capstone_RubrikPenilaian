package domain

import "math/big"

// Kriteria memuat bobot satu kriteria; jumlah seluruh bobot dalam satu rubrik = 100.
type Kriteria struct {
	ID    int64
	Bobot int
}

// Penilaian adalah satu penilaian berstatus 'dikirim' dari satu penilai.
type Penilaian struct {
	Penilai string
	Skor    map[int64]int // kriteria_id -> nilai 0..100
}

type HasilKriteria struct {
	KriteriaID     int64
	RataRata       *big.Rat // eksak, belum dibulatkan
	Selisih        int
	PerluKalibrasi bool
}

type HasilGabungan struct {
	NilaiGabungan  *big.Rat        // eksak, skala 0..100, belum dibulatkan
	PerKriteria    []HasilKriteria // urutan sama dengan slice kriteria masukan
	PerluKalibrasi bool            // true bila minimal satu kriteria menyala
}

// HitungGabungan menghitung nilai komponen dari semua penilaian terkirim:
// rata-rata per kriteria, lalu dijumlahkan tertimbang bobot kriteria / 100.
// Tidak ada float; pembulatan dilakukan terpisah oleh BulatDuaDesimal.
func HitungGabungan(kriteria []Kriteria, penilaian []Penilaian) (HasilGabungan, error) {
	if len(penilaian) == 0 {
		return HasilGabungan{}, ErrTidakAdaPenilaian
	}
	totalBobot := 0
	for _, k := range kriteria {
		totalBobot += k.Bobot
	}
	if len(kriteria) == 0 || totalBobot != 100 {
		return HasilGabungan{}, ErrBobotKriteriaTidakValid
	}

	nilai := new(big.Rat)
	hasil := HasilGabungan{PerKriteria: make([]HasilKriteria, 0, len(kriteria))}

	for _, k := range kriteria {
		skor := make([]int, 0, len(penilaian))
		jumlah := 0
		for _, p := range penilaian {
			s, ada := p.Skor[k.ID]
			if !ada {
				return HasilGabungan{}, ErrSkorKriteriaKosong
			}
			if s < 0 || s > 100 {
				return HasilGabungan{}, ErrSkorDiLuarRentang
			}
			skor = append(skor, s)
			jumlah += s
		}

		rata := big.NewRat(int64(jumlah), int64(len(penilaian)))
		selisih, perlu := SelisihKalibrasi(skor)
		hasil.PerKriteria = append(hasil.PerKriteria, HasilKriteria{
			KriteriaID:     k.ID,
			RataRata:       rata,
			Selisih:        selisih,
			PerluKalibrasi: perlu,
		})
		if perlu {
			hasil.PerluKalibrasi = true
		}

		kontribusi := new(big.Rat).Mul(rata, big.NewRat(int64(k.Bobot), 100))
		nilai.Add(nilai, kontribusi)
	}

	hasil.NilaiGabungan = nilai
	return hasil, nil
}

// BulatDuaDesimal membulatkan ke 2 desimal, setengah ke atas, dan mengembalikan
// string seperti "81.50" (siap untuk NUMERIC(5,2) dan NilaiDesimal di openapi).
// Rat.FloatString membulatkan setengah menjauhi nol, setara setengah ke atas
// untuk nilai non-negatif.
func BulatDuaDesimal(r *big.Rat) string {
	return r.FloatString(2)
}
