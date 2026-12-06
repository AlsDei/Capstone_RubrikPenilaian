package service

import (
	"context"

	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/repository"
)

// KomponenService melayani pembacaan komponen (M5-02). Penggantian daftar
// (PUT /komponen) akan ditambahkan di sini.
type KomponenService struct {
	repo repository.KomponenRepo
}

func NewKomponenService(repo repository.KomponenRepo) *KomponenService {
	return &KomponenService{repo: repo}
}

// Daftar menerjemahkan halaman ke limit dan offset. halaman dan perHalaman sudah divalidasi handler.
func (s *KomponenService) Daftar(ctx context.Context, halaman, perHalaman int) ([]repository.KomponenItem, int, error) {
	return s.repo.Daftar(ctx, perHalaman, (halaman-1)*perHalaman)
}
