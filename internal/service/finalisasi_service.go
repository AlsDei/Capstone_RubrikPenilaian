package service

import (
	"context"
	"errors"

	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/domain"
	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/repository"
)

var ErrHasilTidakAda = errors.New("hasil komponen tidak ditemukan")

type FinalisasiService struct {
	repo repository.FinalisasiRepo
}

func NewFinalisasiService(repo repository.FinalisasiRepo) *FinalisasiService {
	return &FinalisasiService{repo: repo}
}

func (s *FinalisasiService) Finalisasi(ctx context.Context, aktor, kodeKelompok, komponen string) (*repository.HasilItem, error) {
	h, err := s.repo.Finalisasi(ctx, aktor, kodeKelompok, komponen)
	return h, petakanGalatHasil(err)
}

// BukaKembali memvalidasi alasan (10-500 karakter setelah trim) sebelum membuka transaksi.
func (s *FinalisasiService) BukaKembali(ctx context.Context, aktor, kodeKelompok, komponen, alasan string) (*repository.HasilItem, error) {
	alasan, err := domain.ValidasiAlasan(alasan)
	if err != nil {
		return nil, err
	}
	h, err := s.repo.BukaKembali(ctx, aktor, kodeKelompok, komponen, alasan)
	return h, petakanGalatHasil(err)
}

func (s *FinalisasiService) Rilis(ctx context.Context, aktor, kodeKelompok, komponen string) (*repository.HasilItem, error) {
	h, err := s.repo.Rilis(ctx, aktor, kodeKelompok, komponen)
	return h, petakanGalatHasil(err)
}

// petakanGalatHasil menerjemahkan galat repository; galat domain diteruskan apa adanya.
func petakanGalatHasil(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, repository.ErrTidakDitemukan):
		return ErrHasilTidakAda
	case errors.Is(err, repository.ErrSedangDiproses):
		return ErrSedangDiproses
	case errors.Is(err, domain.ErrSkorKriteriaKosong):
		// penilaian berstatus dikirim tetapi skornya tidak lengkap: belum siap difinalisasi
		return domain.ErrBelumLengkap
	default:
		return err
	}
}
