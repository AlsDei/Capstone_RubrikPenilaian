package service

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/repository"
)

type fakeRekapRepo struct {
	komponen []repository.KomponenMaster
	kelompok []repository.KelompokMaster
	mhs      []repository.MahasiswaKelompok
	hasil    []repository.HasilKomponenRow
}

func (f *fakeRekapRepo) AmbilSemuaKomponen(context.Context) ([]repository.KomponenMaster, error) {
	return f.komponen, nil
}
func (f *fakeRekapRepo) AmbilSemuaKelompok(context.Context) ([]repository.KelompokMaster, error) {
	return f.kelompok, nil
}
func (f *fakeRekapRepo) AmbilSemuaMahasiswa(context.Context) ([]repository.MahasiswaKelompok, error) {
	return f.mhs, nil
}
func (f *fakeRekapRepo) AmbilSemuaHasilKomponen(context.Context) ([]repository.HasilKomponenRow, error) {
	return f.hasil, nil
}

func hk(kel, komp, status, nilai string) repository.HasilKomponenRow {
	return repository.HasilKomponenRow{KodeKelompok: kel, Komponen: komp, Status: status,
		NilaiGabungan: sql.NullString{String: nilai, Valid: nilai != ""}}
}

func repoRekap() *fakeRekapRepo {
	return &fakeRekapRepo{
		komponen: []repository.KomponenMaster{{Kode: "a", BobotKomponen: 60}, {Kode: "b", BobotKomponen: 40}},
		kelompok: []repository.KelompokMaster{{KodeKelompok: "K1", NamaKelompok: "Satu"}, {KodeKelompok: "K2", NamaKelompok: "Dua"}},
		mhs: []repository.MahasiswaKelompok{
			{KodeKelompok: "K1", NRP: "1", NamaMahasiswa: "M1"},
			{KodeKelompok: "K1", NRP: "2", NamaMahasiswa: "M2"},
			{KodeKelompok: "K2", NRP: "3", NamaMahasiswa: "M3"},
		},
		hasil: []repository.HasilKomponenRow{
			hk("K1", "a", "final", "80.00"), hk("K1", "b", "dirilis", "90.00"),
			hk("K2", "a", "final", "70.00"), hk("K2", "b", "final", "50.00"),
		},
	}
}

func TestRekapBelumLengkap(t *testing.T) {
	tests := []struct {
		nama  string
		ubah  func(*fakeRekapRepo)
		belum bool
	}{
		{"lengkap", func(*fakeRekapRepo) {}, false},
		{"tanpa komponen", func(r *fakeRekapRepo) { r.komponen = nil }, true},
		{"hasil komponen belum ada", func(r *fakeRekapRepo) { r.hasil = r.hasil[:3] }, true},
		{"status masih berjalan", func(r *fakeRekapRepo) { r.hasil[0].Status = "berjalan" }, true},
		{"nilai gabungan null", func(r *fakeRekapRepo) { r.hasil[1] = hk("K1", "b", "dirilis", "") }, true},
	}
	for _, tc := range tests {
		t.Run(tc.nama, func(t *testing.T) {
			r := repoRekap()
			tc.ubah(r)
			_, err := NewRekapService(r).Rekap(context.Background(), "kelompok", false, 1, 20)
			if tc.belum != errors.Is(err, ErrRekapBelumLengkap) {
				t.Fatalf("err = %v, belum lengkap diharapkan %v", err, tc.belum)
			}
			if !tc.belum && err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestRekapNilaiAkhirTingkatDanPaginasi(t *testing.T) {
	svc := NewRekapService(repoRekap())
	ctx := context.Background()

	kel, err := svc.Rekap(ctx, "kelompok", false, 1, 20)
	if err != nil {
		t.Fatal(err)
	}
	// K1: 80*0.6 + 90*0.4 = 84.00 ; K2: 70*0.6 + 50*0.4 = 62.00
	if kel.Total != 2 || kel.Data[0].NilaiAkhir != "84.00" || kel.Data[1].NilaiAkhir != "62.00" {
		t.Fatalf("rekap kelompok = %+v", kel.Data)
	}
	if len(kel.DaftarKodeKomponen) != 2 {
		t.Fatalf("daftar komponen = %v", kel.DaftarKodeKomponen)
	}

	mhs, err := svc.Rekap(ctx, "mahasiswa", false, 1, 20)
	if err != nil {
		t.Fatal(err)
	}
	if mhs.Total != 3 || *mhs.Data[1].NRP != "2" || mhs.Data[1].NilaiAkhir != "84.00" || mhs.Data[2].NilaiAkhir != "62.00" {
		t.Fatalf("rekap mahasiswa = %+v", mhs.Data)
	}

	hal2, _ := svc.Rekap(ctx, "mahasiswa", true, 2, 2)
	if hal2.Total != 3 || len(hal2.Data) != 1 || *hal2.Data[0].NRP != "3" {
		t.Fatalf("halaman 2 = %+v", hal2.Data)
	}
	luar, _ := svc.Rekap(ctx, "mahasiswa", true, 5, 2)
	if len(luar.Data) != 0 || luar.Total != 3 {
		t.Fatalf("halaman di luar rentang = %+v", luar.Data)
	}
}
