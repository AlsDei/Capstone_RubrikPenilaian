package domain

import "errors"

// Status adalah status satu komponen kelompok (hasil_komponen.status).
type Status string

const (
	StatusBerjalan Status = "berjalan"
	StatusFinal    Status = "final"
	StatusDirilis  Status = "dirilis"
)

var (
	ErrStatusTidakValid = errors.New("status komponen tidak valid untuk aksi ini")
	ErrBelumFinal       = errors.New("komponen belum final")
)

// PeriksaFinalisasi: finalisasi hanya dari berjalan.
func PeriksaFinalisasi(s Status) error {
	if s != StatusBerjalan {
		return ErrStatusTidakValid
	}
	return nil
}

// PeriksaBukaKembali: buka kembali hanya dari final. Komponen yang sudah
// dirilis tidak dapat dibuka kembali (D4 proposal).
func PeriksaBukaKembali(s Status) error {
	if s != StatusFinal {
		return ErrStatusTidakValid
	}
	return nil
}

// PeriksaRilis: rilis hanya dari final. Dari berjalan galatnya ErrBelumFinal,
// dari dirilis (sudah pernah dirilis) ErrStatusTidakValid.
func PeriksaRilis(s Status) error {
	switch s {
	case StatusFinal:
		return nil
	case StatusBerjalan:
		return ErrBelumFinal
	default:
		return ErrStatusTidakValid
	}
}
