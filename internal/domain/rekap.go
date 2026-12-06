package domain

import (
	"errors"
	"math/big"
)

var (
	ErrBobotKomponenTidakValid = errors.New("jumlah bobot komponen bukan 100")
	ErrNilaiKomponenTidakValid = errors.New("format nilai komponen tidak valid")
)

// KomponenNilai merepresentasikan satu komponen beserta bobotnya dan nilai gabungannya sebagai string desimal eksak
type KomponenNilai struct {
	Kode          string
	BobotKomponen int
	NilaiGabungan string
}

// HitungNilaiAkhir menghitung nilai akhir: sum(nilai_gabungan * bobot_komponen / 100) memakai big.Rat tanpa float, lalu membulatkan sekali di akhir (setengah ke atas, 2 desimal).
func HitungNilaiAkhir(komponen []KomponenNilai) (string, error) {
	if len(komponen) == 0 {
		return "", ErrBobotKomponenTidakValid
	}
	totalBobot := 0
	total := new(big.Rat)

	for _, k := range komponen {
		totalBobot += k.BobotKomponen
		nilaiRat, ok := new(big.Rat).SetString(k.NilaiGabungan)
		if !ok {
			return "", ErrNilaiKomponenTidakValid
		}
		bobotRat := big.NewRat(int64(k.BobotKomponen), 100)
		total.Add(total, new(big.Rat).Mul(nilaiRat, bobotRat))
	}

	if totalBobot != 100 {
		return "", ErrBobotKomponenTidakValid
	}
	return BulatDuaDesimal(total), nil
}
