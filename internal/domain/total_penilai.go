package domain

import "math/big"

// HitungTotalPenilai menghitung total nilai satu penilai: sum(skor x bobot) / 100.
// Semua kriteria rubrik harus berskor 0 sampai 100, dan bobot harus berjumlah 100.
// Bobot dan skor bilangan bulat, sehingga hasilnya selalu tepat dua desimal
// (tidak ada pembulatan); gunakan BulatDuaDesimal untuk menuliskannya.
func HitungTotalPenilai(kriteria []Kriteria, skor map[int64]int) (*big.Rat, error) {
	if len(kriteria) == 0 {
		return nil, ErrBobotKriteriaTidakValid
	}
	jumlahBobot := 0
	total := new(big.Rat)
	for _, k := range kriteria {
		jumlahBobot += k.Bobot
		s, ada := skor[k.ID]
		if !ada {
			return nil, ErrSkorKriteriaKosong
		}
		if s < 0 || s > 100 {
			return nil, ErrSkorDiLuarRentang
		}
		total.Add(total, big.NewRat(int64(s)*int64(k.Bobot), 100))
	}
	if jumlahBobot != 100 {
		return nil, ErrBobotKriteriaTidakValid
	}
	return total, nil
}
