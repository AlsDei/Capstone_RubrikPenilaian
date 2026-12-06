package service

import (
	"context"
	"errors"
	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/domain"
	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/repository"
)

var ErrRekapBelumLengkap = errors.New("belum semua komponen berstatus final")

type RekapKomponenItem struct {
	Kode          string `json:"kode"`
	NilaiGabungan string `json:"nilai_gabungan"`
}

type RekapItem struct {
	KodeKelompok  string              `json:"kode_kelompok"`
	NamaKelompok  string              `json:"nama_kelompok"`
	NRP           *string             `json:"nrp,omitempty"`
	NamaMahasiswa *string             `json:"nama_mahasiswa,omitempty"`
	Komponen      []RekapKomponenItem `json:"komponen"`
	NilaiAkhir    string              `json:"nilai_akhir"`
}

type RekapHasil struct {
	DaftarKodeKomponen []string 
	Data               []RekapItem
	Halaman            int
	PerHalaman         int
	Total              int
}

type RekapService struct {
	repo repository.RekapRepo
}

func NewRekapService(repo repository.RekapRepo) *RekapService {
	return &RekapService{repo: repo}
}

// Rekap nilai akhir per kelompok atau per mahasiswa.
// ErrRekapBelumLengkap bila ada komponen kelompok yang belum final/dirilis.
func (s *RekapService) Rekap(ctx context.Context, tingkat string, paginate bool, halaman, perHalaman int) (*RekapHasil, error) {
	komponenList, err := s.repo.AmbilSemuaKomponen(ctx)
	if err != nil {
		return nil, err
	}
	if len(komponenList) == 0 {
		return nil, ErrRekapBelumLengkap
	}

	kelompokList, err := s.repo.AmbilSemuaKelompok(ctx)
	if err != nil {
		return nil, err
	}
	hasilList, err := s.repo.AmbilSemuaHasilKomponen(ctx)
	if err != nil {
		return nil, err
	}

	// Indeks hasil_komponen berdasarkan (kode_kelompok, komponen)
	type kunci struct{ kel, komp string }
	petaHasil := make(map[kunci]repository.HasilKomponenRow, len(hasilList))
	for _, h := range hasilList {
		petaHasil[kunci{h.KodeKelompok, h.Komponen}] = h
	}

	// Hitung rekap per kelompok & memastikan seluruh komponen kelompok sudah final/dirilis
	rekapPerKelompok := make(map[string]RekapItem, len(kelompokList))
	kodeKomp := make([]string, 0, len(komponenList))
	for _, km := range komponenList {
		kodeKomp = append(kodeKomp, km.Kode)
	}

	for _, kel := range kelompokList {
		kompItems := make([]RekapKomponenItem, 0, len(komponenList))
		domainInput := make([]domain.KomponenNilai, 0, len(komponenList))

		for _, km := range komponenList {
			h, ada := petaHasil[kunci{kel.KodeKelompok, km.Kode}]
			if !ada || (h.Status != "final" && h.Status != "dirilis") || !h.NilaiGabungan.Valid {
				return nil, ErrRekapBelumLengkap
			}
			kompItems = append(kompItems, RekapKomponenItem{
				Kode:          km.Kode,
				NilaiGabungan: h.NilaiGabungan.String,
			})
			domainInput = append(domainInput, domain.KomponenNilai{
				Kode:          km.Kode,
				BobotKomponen: km.BobotKomponen,
				NilaiGabungan: h.NilaiGabungan.String,
			})
		}

		nilaiAkhir, err := domain.HitungNilaiAkhir(domainInput)
		if err != nil {
			return nil, err
		}

		rekapPerKelompok[kel.KodeKelompok] = RekapItem{
			KodeKelompok: kel.KodeKelompok,
			NamaKelompok: kel.NamaKelompok,
			Komponen:     kompItems,
			NilaiAkhir:   nilaiAkhir,
		}
	}

	var semua []RekapItem
	if tingkat == "mahasiswa" {
		mhsList, err := s.repo.AmbilSemuaMahasiswa(ctx)
		if err != nil {
			return nil, err
		}
		semua = make([]RekapItem, 0, len(mhsList))
		for _, m := range mhsList {
			rk := rekapPerKelompok[m.KodeKelompok]
			nrp := m.NRP
			nama := m.NamaMahasiswa
			semua = append(semua, RekapItem{
				KodeKelompok:  rk.KodeKelompok,
				NamaKelompok:  rk.NamaKelompok,
				NRP:           &nrp,
				NamaMahasiswa: &nama,
				Komponen:      rk.Komponen,
				NilaiAkhir:    rk.NilaiAkhir,
			})
		}
	} else {
		semua = make([]RekapItem, 0, len(kelompokList))
		for _, kel := range kelompokList {
			semua = append(semua, rekapPerKelompok[kel.KodeKelompok])
		}
	}

	total := len(semua)
	data := semua
	if paginate {
		start := (halaman - 1) * perHalaman
		if start >= total {
			data = []RekapItem{}
		} else {
			end := start + perHalaman
			if end > total {
				end = total
			}
			data = semua[start:end]
		}
	}

	return &RekapHasil{
		DaftarKodeKomponen: kodeKomp,
		Data:               data,
		Halaman:            halaman,
		PerHalaman:         perHalaman,
		Total:              total,
	}, nil
}
