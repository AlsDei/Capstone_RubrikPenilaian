package service

import (
	"context"
	"errors"

	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/repository"
)

// HasilService melayani pembacaan hasil untuk koordinator (aksi finalisasi ada di FinalisasiService).
type HasilService struct {
	repo repository.HasilRepo
}

func NewHasilService(repo repository.HasilRepo) *HasilService {
	return &HasilService{repo: repo}
}

// Daftar menerjemahkan halaman ke limit dan offset. halaman dan perHalaman sudah divalidasi handler.
func (s *HasilService) Daftar(ctx context.Context, kodeKelompok, komponen string, halaman, perHalaman int) ([]repository.HasilItem, int, error) {
	return s.repo.Daftar(ctx, repository.FilterHasil{
		KodeKelompok: kodeKelompok,
		Komponen:     komponen,
		Limit:        perHalaman,
		Offset:       (halaman - 1) * perHalaman,
	})
}

// Detail mengembalikan rincian hasil; ErrTidakDitemukan dari repository menjadi ErrHasilTidakAda.
func (s *HasilService) Detail(ctx context.Context, kodeKelompok, komponen string) (*repository.HasilDetail, error) {
	d, err := s.repo.Detail(ctx, kodeKelompok, komponen)
	if errors.Is(err, repository.ErrTidakDitemukan) {
		return nil, ErrHasilTidakAda
	}
	return d, err
}
