package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/repository"
)

// Galat rubrik (M5-01).
var (
	ErrRubrikTidakAda     = errors.New("rubrik tidak ditemukan")
	ErrKodeRubrikSudahAda = errors.New("kode rubrik sudah ada")
	ErrRubrikTerkunci     = errors.New("rubrik sudah dipakai menilai dan tidak dapat diubah")
	ErrRubrikDipakai      = errors.New("rubrik masih dipakai komponen")
)

// ValidasiError membawa pesan per field untuk respons 422 (field detail).
type ValidasiError struct {
	Detail map[string]string
}

func (e *ValidasiError) Error() string { return "input tidak valid" }

const (
	bobotTotalRubrik  = 100
	maksKriteria      = 20
	maksCPMK          = 1000 // batas pengaman agar tidak melewati kolom INT (tidak boleh ada 500 untuk masukan)
	maksNama          = 200
	maksDeskripsi     = 10000
	pesanKodeRubrikOK = "huruf kecil, angka, dan tanda hubung, 3 sampai 32 karakter"
)

var polaKodeRubrik = regexp.MustCompile(`^[a-z0-9-]{3,32}$`)

type RubrikService struct {
	repo repository.RubrikRepo
}

func NewRubrikService(repo repository.RubrikRepo) *RubrikService {
	return &RubrikService{repo: repo}
}

// Buat membuat rubrik versi 1 (POST /api/v1/rubrik).
func (s *RubrikService) Buat(ctx context.Context, in repository.RubrikMasuk) (*repository.RubrikDetail, error) {
	in, err := validasiRubrik(in)
	if err != nil {
		return nil, err
	}
	d, err := s.repo.Buat(ctx, in)
	if err != nil {
		return nil, petaGalatRubrik(err)
	}
	return d, nil
}

// Daftar mengambil satu halaman rubrik (GET /api/v1/rubrik). Halaman mulai 1.
func (s *RubrikService) Daftar(ctx context.Context, halaman, perHalaman int) ([]repository.RubrikRingkas, int, error) {
	return s.repo.Daftar(ctx, perHalaman, (halaman-1)*perHalaman)
}

// Detail mengambil satu rubrik beserta kriterianya (GET /api/v1/rubrik/{id}).
func (s *RubrikService) Detail(ctx context.Context, id int64) (*repository.RubrikDetail, error) {
	d, err := s.repo.Detail(ctx, id)
	if err != nil {
		return nil, petaGalatRubrik(err)
	}
	return d, nil
}

// Ubah mengganti nama dan kriteria rubrik yang belum terkunci (PUT /api/v1/rubrik/{id}).
func (s *RubrikService) Ubah(ctx context.Context, id int64, in repository.RubrikMasuk) (*repository.RubrikDetail, error) {
	in, err := validasiRubrik(in)
	if err != nil {
		return nil, err
	}
	d, err := s.repo.Ubah(ctx, id, in)
	if err != nil {
		return nil, petaGalatRubrik(err)
	}
	return d, nil
}

// BuatVersi menyalin rubrik menjadi versi baru (POST /api/v1/rubrik/{id}/versi).
func (s *RubrikService) BuatVersi(ctx context.Context, id int64) (*repository.RubrikDetail, error) {
	d, err := s.repo.BuatVersi(ctx, id)
	if err != nil {
		return nil, petaGalatRubrik(err)
	}
	return d, nil
}

// Hapus menghapus rubrik yang belum dipakai (DELETE /api/v1/rubrik/{id}).
func (s *RubrikService) Hapus(ctx context.Context, id int64) error {
	return petaGalatRubrik(s.repo.Hapus(ctx, id))
}

func petaGalatRubrik(err error) error {
	switch {
	case errors.Is(err, repository.ErrTidakDitemukan):
		return ErrRubrikTidakAda
	case errors.Is(err, repository.ErrKodeRubrikAda):
		return ErrKodeRubrikSudahAda
	case errors.Is(err, repository.ErrRubrikTerkunci):
		return ErrRubrikTerkunci
	case errors.Is(err, repository.ErrRubrikDipakai):
		return ErrRubrikDipakai
	case errors.Is(err, repository.ErrKodeRubrikBerubah):
		return &ValidasiError{Detail: map[string]string{"kode": "tidak dapat diubah; buat rubrik baru atau versi baru"}}
	default:
		return err
	}
}

// validasiRubrik memeriksa aturan E6: kode 3-32 karakter [a-z0-9-], nama wajib,
// 1-20 kriteria dengan nama unik, bobot 1-100, cpmk >= 1, dan jumlah bobot tepat 100 (AC-1).
// Mengembalikan salinan masukan dengan nama yang sudah di-trim.
func validasiRubrik(in repository.RubrikMasuk) (repository.RubrikMasuk, error) {
	detail := map[string]string{}

	if !polaKodeRubrik.MatchString(in.Kode) {
		detail["kode"] = pesanKodeRubrikOK
	}
	in.Nama = strings.TrimSpace(in.Nama)
	cekTeks(detail, "nama", in.Nama, maksNama)

	switch n := len(in.Kriteria); {
	case n < 1:
		detail["kriteria"] = "minimal 1 kriteria"
	case n > maksKriteria:
		detail["kriteria"] = fmt.Sprintf("maksimal %d kriteria", maksKriteria)
	}

	kriteria := make([]repository.KriteriaMasuk, len(in.Kriteria))
	copy(kriteria, in.Kriteria)
	sudahAda := make(map[string]bool, len(kriteria))
	total := 0
	for i := range kriteria {
		k := &kriteria[i]
		k.Nama = strings.TrimSpace(k.Nama)
		awalan := fmt.Sprintf("kriteria[%d].", i)
		cekTeks(detail, awalan+"nama", k.Nama, maksNama)
		if k.Nama != "" {
			if sudahAda[k.Nama] {
				detail[awalan+"nama"] = "nama kriteria harus unik"
			}
			sudahAda[k.Nama] = true
		}
		if k.Bobot < 1 || k.Bobot > 100 {
			detail[awalan+"bobot"] = "harus bilangan bulat 1 sampai 100"
		}
		if k.CPMK < 1 || k.CPMK > maksCPMK {
			detail[awalan+"cpmk"] = fmt.Sprintf("wajib diisi, bilangan bulat 1 sampai %d", maksCPMK)
		}
		if utf8.RuneCountInString(k.Deskripsi) > maksDeskripsi {
			detail[awalan+"deskripsi"] = fmt.Sprintf("maksimal %d karakter", maksDeskripsi)
		}
		total += k.Bobot
	}
	if _, adaMasalahJumlah := detail["kriteria"]; !adaMasalahJumlah && total != bobotTotalRubrik {
		detail["kriteria"] = fmt.Sprintf("jumlah bobot harus tepat %d, saat ini %d", bobotTotalRubrik, total)
	}

	if len(detail) > 0 {
		return in, &ValidasiError{Detail: detail}
	}
	in.Kriteria = kriteria
	return in, nil
}

func cekTeks(detail map[string]string, field, nilai string, maks int) {
	switch {
	case nilai == "":
		detail[field] = "wajib diisi"
	case utf8.RuneCountInString(nilai) > maks:
		detail[field] = fmt.Sprintf("maksimal %d karakter", maks)
	}
}
