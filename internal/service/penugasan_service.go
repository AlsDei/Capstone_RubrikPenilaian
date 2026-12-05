package service

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/repository"
)

// Galat penugasan. ErrPenugasanTidakAda, ErrNilaiTerkunci, dan ErrSedangDiproses
// sudah didefinisikan di penilaian_service.go dan dipakai ulang.
var (
	ErrDataPenugasanTidakAda = errors.New("penilai, kelompok, atau komponen tidak ditemukan")
	ErrPenilaiMaksimal       = errors.New("kelompok x komponen ini sudah memiliki 4 penilai")
	ErrPenugasanDuplikat     = errors.New("penilai sudah ditugaskan pada kelompok x komponen ini")
	ErrPenugasanSudahDinilai = errors.New("penilai sudah mengirim penilaian, penugasan tidak dapat dicabut")
)

// ValidasiPenugasanError membawa pesan per field untuk respons 422 (field detail).
type ValidasiPenugasanError struct {
	Detail map[string]string
}

func (e *ValidasiPenugasanError) Error() string { return "input penugasan tidak valid" }

const maksPanjangKode = 64

type PenugasanService struct {
	repo repository.PenugasanRepo
}

func NewPenugasanService(repo repository.PenugasanRepo) *PenugasanService {
	return &PenugasanService{repo: repo}
}

// Tambah menugaskan penilai (POST /api/v1/penugasan).
func (s *PenugasanService) Tambah(ctx context.Context, aktor string, in repository.PenugasanBaru) (*repository.Penugasan, error) {
	in.Penilai = strings.TrimSpace(in.Penilai)
	in.KodeKelompok = strings.TrimSpace(in.KodeKelompok)
	in.Komponen = strings.TrimSpace(in.Komponen)
	if err := validasiPenugasan(in); err != nil {
		return nil, err
	}
	p, err := s.repo.Tambah(ctx, aktor, in)
	if err != nil {
		return nil, petaGalatPenugasan(err, ErrDataPenugasanTidakAda)
	}
	return p, nil
}

// Hapus mencabut penugasan (DELETE /api/v1/penugasan/{id}).
func (s *PenugasanService) Hapus(ctx context.Context, aktor string, id int64) error {
	if err := s.repo.Hapus(ctx, aktor, id); err != nil {
		return petaGalatPenugasan(err, ErrPenugasanTidakAda)
	}
	return nil
}

// Daftar mengambil satu halaman penugasan (GET /api/v1/penugasan). Halaman mulai 1.
func (s *PenugasanService) Daftar(ctx context.Context, kodeKelompok, komponen string, halaman, perHalaman int) ([]repository.Penugasan, int, error) {
	return s.repo.Daftar(ctx, repository.FilterPenugasan{
		KodeKelompok: kodeKelompok,
		Komponen:     komponen,
		Limit:        perHalaman,
		Offset:       (halaman - 1) * perHalaman,
	})
}

func validasiPenugasan(in repository.PenugasanBaru) error {
	detail := map[string]string{}
	cek := func(field, nilai string) {
		switch {
		case nilai == "":
			detail[field] = "wajib diisi"
		case utf8.RuneCountInString(nilai) > maksPanjangKode:
			detail[field] = "maksimal 64 karakter"
		}
	}
	cek("penilai", in.Penilai)
	cek("kode_kelompok", in.KodeKelompok)
	cek("komponen", in.Komponen)
	if len(detail) > 0 {
		return &ValidasiPenugasanError{Detail: detail}
	}
	return nil
}

// petaGalatPenugasan menerjemahkan galat repo. tidakAda dibedakan antara Tambah
// (referensi tidak ada) dan Hapus (penugasan tidak ada).
func petaGalatPenugasan(err error, tidakAda error) error {
	switch {
	case errors.Is(err, repository.ErrTidakDitemukan):
		return tidakAda
	case errors.Is(err, repository.ErrPenilaiBukanPenilai):
		return &ValidasiPenugasanError{Detail: map[string]string{"penilai": "harus berperan dosen atau mitra"}}
	case errors.Is(err, repository.ErrPenilaiMaksimal):
		return ErrPenilaiMaksimal
	case errors.Is(err, repository.ErrPenugasanDuplikat):
		return ErrPenugasanDuplikat
	case errors.Is(err, repository.ErrPenugasanSudahDinilai):
		return ErrPenugasanSudahDinilai
	case errors.Is(err, repository.ErrNilaiTerkunci):
		return ErrNilaiTerkunci
	case errors.Is(err, repository.ErrSedangDiproses):
		return ErrSedangDiproses
	default:
		return err
	}
}
