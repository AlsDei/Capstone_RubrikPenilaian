package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/repository"
)

// ErrKomponenTerpakai: komponen yang dihapus atau dipindah rubrik sudah punya penugasan atau hasil.
var ErrKomponenTerpakai = errors.New("komponen sudah memiliki data penilaian")

const (
	bobotTotalKomponen = 100
	maksKomponen       = 100 // sama dengan batas per_halaman agar respons PUT muat satu halaman
)

// KomponenService melayani pembacaan dan penggantian daftar komponen (M5-02).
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

// Ganti mengganti seluruh daftar komponen dan bobotnya secara atomik (PUT /api/v1/komponen).
func (s *KomponenService) Ganti(ctx context.Context, in []repository.KomponenMasuk) ([]repository.KomponenItem, error) {
	in, err := validasiKomponen(in)
	if err != nil {
		return nil, err
	}
	hasil, err := s.repo.Ganti(ctx, in)
	switch {
	case errors.Is(err, repository.ErrTidakDitemukan):
		return nil, ErrRubrikTidakAda
	case errors.Is(err, repository.ErrKomponenTerpakai):
		return nil, ErrKomponenTerpakai
	case err != nil:
		return nil, err
	}
	return hasil, nil
}

// validasiKomponen memeriksa aturan E6: daftar tidak kosong, kode unik, nama wajib,
// bobot_komponen 1-100, rubrik_id wajib, dan jumlah bobot tepat 100.
// Mengembalikan salinan masukan dengan teks yang sudah di-trim.
func validasiKomponen(in []repository.KomponenMasuk) ([]repository.KomponenMasuk, error) {
	detail := map[string]string{}
	if len(in) == 0 {
		detail["komponen"] = "minimal 1 komponen"
	} else if len(in) > maksKomponen {
		detail["komponen"] = fmt.Sprintf("maksimal %d komponen", maksKomponen)
	}

	daftar := make([]repository.KomponenMasuk, len(in))
	copy(daftar, in)
	sudahAda := make(map[string]bool, len(daftar))
	total := 0
	for i := range daftar {
		k := &daftar[i]
		k.Kode = strings.TrimSpace(k.Kode)
		k.Nama = strings.TrimSpace(k.Nama)
		awalan := fmt.Sprintf("komponen[%d].", i)
		switch {
		case k.Kode == "":
			detail[awalan+"kode"] = "wajib diisi"
		case utf8.RuneCountInString(k.Kode) > maksPanjangKode:
			detail[awalan+"kode"] = fmt.Sprintf("maksimal %d karakter", maksPanjangKode)
		case sudahAda[k.Kode]:
			detail[awalan+"kode"] = "kode komponen harus unik"
		}
		sudahAda[k.Kode] = true
		cekTeks(detail, awalan+"nama", k.Nama, maksNama)
		if k.RubrikID < 1 {
			detail[awalan+"rubrik_id"] = "wajib diisi"
		}
		if k.BobotKomponen < 1 || k.BobotKomponen > 100 {
			detail[awalan+"bobot_komponen"] = "harus bilangan bulat 1 sampai 100"
		}
		total += k.BobotKomponen
	}
	if _, ada := detail["komponen"]; !ada && total != bobotTotalKomponen {
		detail["komponen"] = fmt.Sprintf("jumlah bobot_komponen harus tepat %d, saat ini %d", bobotTotalKomponen, total)
	}

	if len(detail) > 0 {
		return nil, &ValidasiError{Detail: detail}
	}
	return daftar, nil
}
