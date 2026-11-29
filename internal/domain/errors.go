package domain

import "errors"

// Galat domain. Dibandingkan dengan errors.Is oleh service.
var (
	ErrTidakAdaPenilaian       = errors.New("tidak ada penilaian terkirim")
	ErrSkorKriteriaKosong      = errors.New("ada penilaian yang belum mengisi semua kriteria")
	ErrSkorDiLuarRentang       = errors.New("skor harus 0 sampai 100")
	ErrBobotKriteriaTidakValid = errors.New("jumlah bobot kriteria bukan 100")
)
