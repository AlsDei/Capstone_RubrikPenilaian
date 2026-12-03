package service

import (
	"context"
	"errors"
	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/repository"
	"unicode/utf8"
	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/domain"
)

var (
	ErrPenugasanTidakAda = errors.New("penugasan tidak ditemukan")
	ErrBukanMilikPenilai = errors.New("penugasan bukan milik penilai ini")
	ErrNilaiTerkunci     = errors.New("nilai komponen sudah final atau dirilis")
	ErrSedangDiproses    = errors.New("komponen sedang diproses transaksi lain")
	ErrSkorTidakValid    = errors.New("skor atau kriteria tidak valid")
)

type PenilaianService struct {
	repo repository.PenilaianRepo
}

func NewPenilaianService(repo repository.PenilaianRepo) *PenilaianService {
	return &PenilaianService{repo: repo}
}

func (s *PenilaianService) ListTugas(ctx context.Context, penilai string, halaman, perHalaman int) ([]repository.TugasItem, int, error) {
	offset := (halaman - 1) * perHalaman
	return s.repo.ListTugasByPenilai(ctx, penilai, perHalaman, offset)
}

func (s *PenilaianService) GetPenilaian(ctx context.Context, penugasanID int64, aktor, peran string) (*repository.PenilaianDetail, error) {
	d, err := s.repo.GetPenilaianDetail(ctx, penugasanID)
	if err != nil {
		return nil, err
	}
	if d == nil {
		return nil, ErrPenugasanTidakAda
	}
	// Penilai hanya boleh melihat penugasannya sendiri, koordinator boleh semua.
	if peran != "koordinator" && d.Penilai != aktor {
		return nil, ErrBukanMilikPenilai
	}
	return d, nil
}

func (s *PenilaianService) SimpanDraf(ctx context.Context, penugasanID int64, aktor, catatan string, skor []repository.SkorItem) (*repository.PenilaianDetail, error) {
	if err := validasiInputPenilaian(catatan, skor); err != nil {
		return nil, err
	}
	d, err := s.repo.SimpanDrafTx(ctx, penugasanID, aktor, catatan, skor)
	return d, mapRepoErr(err)
}

func (s *PenilaianService) KirimPenilaian(ctx context.Context, penugasanID int64, aktor string, catatan *string, skor []repository.SkorItem) (*repository.PenilaianDetail, error) {
	if catatan != nil {
		if err := validasiInputPenilaian(*catatan, skor); err != nil {
			return nil, err
		}
	} else if len(skor) > 0 {
		if err := validasiInputPenilaian("", skor); err != nil {
			return nil, err
		}
	}
	d, err := s.repo.KirimPenilaianTx(ctx, penugasanID, aktor, catatan, skor)
	return d, mapRepoErr(err)
}

func validasiInputPenilaian(catatan string, skor []repository.SkorItem) error {
	if utf8.RuneCountInString(catatan) > 2000 {
		return ErrSkorTidakValid
	}
	seen := make(map[int64]bool, len(skor))
	for _, s := range skor {
		if s.Nilai < 0 || s.Nilai > 100 || seen[s.KriteriaID] {
			return ErrSkorTidakValid
		}
		seen[s.KriteriaID] = true
	}
	return nil
}

func mapRepoErr(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, repository.ErrTidakDitemukan):
		return ErrPenugasanTidakAda
	case errors.Is(err, repository.ErrBukanMilik):
		return ErrBukanMilikPenilai
	case errors.Is(err, repository.ErrNilaiTerkunci):
		return ErrNilaiTerkunci
	case errors.Is(err, repository.ErrSedangDiproses):
		return ErrSedangDiproses
	case errors.Is(err, repository.ErrKriteriaTidakCocok),
		errors.Is(err, repository.ErrSkorBelumLengkap),
		errors.Is(err, domain.ErrTidakAdaPenilaian),
		errors.Is(err, domain.ErrSkorKriteriaKosong),
		errors.Is(err, domain.ErrSkorDiLuarRentang):
		return ErrSkorTidakValid
	default:
		return err
	}
}
