package service

import (
	"context"
	"errors"

	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/repository"
)

// Galat nilai kelompok (M5-09).
var (
	ErrDilarangLihatKelompok = errors.New("tidak berhak melihat nilai kelompok ini")
	ErrKelompokTidakAda      = errors.New("kelompok tidak ditemukan")
)

type NilaiKelompokService struct {
	repo repository.NilaiKelompokRepo
}

func NewNilaiKelompokService(repo repository.NilaiKelompokRepo) *NilaiKelompokService {
	return &NilaiKelompokService{repo: repo}
}

// Ambil mengembalikan nilai kelompok yang sudah dirilis (GET /api/v1/kelompok/{kode_kelompok}/nilai).
//   - mahasiswa hanya untuk kelompoknya sendiri; kelompok lain, kelompok yang tidak ada, atau
//     mahasiswa tanpa kelompok semuanya 403 supaya keberadaan kelompok tidak bocor (AC-6);
//   - koordinator boleh melihat kelompok mana pun (404 bila tidak ada);
//   - peran lain ditolak.
func (s *NilaiKelompokService) Ambil(ctx context.Context, identitas, peran, kodeKelompok string) (*repository.NilaiKelompok, error) {
	switch peran {
	case "koordinator":
	case "mahasiswa":
		milik, err := s.repo.KelompokMahasiswa(ctx, identitas)
		if errors.Is(err, repository.ErrTidakDitemukan) {
			return nil, ErrDilarangLihatKelompok
		}
		if err != nil {
			return nil, err
		}
		if milik != kodeKelompok {
			return nil, ErrDilarangLihatKelompok
		}
	default:
		return nil, ErrDilarangLihatKelompok
	}

	n, err := s.repo.Ambil(ctx, kodeKelompok)
	if errors.Is(err, repository.ErrTidakDitemukan) {
		return nil, ErrKelompokTidakAda
	}
	return n, err
}
