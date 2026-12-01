package domain

import (
	"errors"
	"strings"
	"unicode/utf8"
)

const (
	// MinPenilaiFinal adalah jumlah minimal penilai yang sudah mengirim agar komponen boleh difinalisasi.
	MinPenilaiFinal = 2

	MinPanjangAlasan  = 10
	MaksPanjangAlasan = 500
)

var (
	ErrBelumLengkap     = errors.New("penilai yang mengirim kurang dari minimum atau masih ada penugasan belum dikirim")
	ErrPerluKalibrasi   = errors.New("masih ada kriteria yang perlu kalibrasi")
	ErrAlasanTidakValid = errors.New("alasan harus 10 sampai 500 karakter setelah trim")
)

// PeriksaKelengkapan: finalisasi memerlukan minimal MinPenilaiFinal penilai yang
// sudah mengirim dan tidak boleh ada penugasan yang belum dikirim (D4 proposal).
func PeriksaKelengkapan(jumlahPenugasan, jumlahDikirim int) error {
	if jumlahDikirim < MinPenilaiFinal || jumlahDikirim < jumlahPenugasan {
		return ErrBelumLengkap
	}
	return nil
}

// ValidasiAlasan memangkas spasi di tepi lalu memeriksa panjangnya dalam karakter
// (bukan byte). Hasilnya adalah alasan yang sudah dipangkas, siap disimpan.
func ValidasiAlasan(alasan string) (string, error) {
	a := strings.TrimSpace(alasan)
	n := utf8.RuneCountInString(a)
	if n < MinPanjangAlasan || n > MaksPanjangAlasan {
		return "", ErrAlasanTidakValid
	}
	return a, nil
}
