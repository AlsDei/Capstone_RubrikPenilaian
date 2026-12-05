package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/repository"
)

type fakePenugasanRepo struct {
	dipanggil bool
	masukan   repository.PenugasanBaru
	filter    repository.FilterPenugasan
	err       error
}

func (f *fakePenugasanRepo) Tambah(_ context.Context, _ string, in repository.PenugasanBaru) (*repository.Penugasan, error) {
	f.dipanggil = true
	f.masukan = in
	if f.err != nil {
		return nil, f.err
	}
	return &repository.Penugasan{ID: 1, Penilai: in.Penilai}, nil
}

func (f *fakePenugasanRepo) Hapus(_ context.Context, _ string, _ int64) error {
	f.dipanggil = true
	return f.err
}

func (f *fakePenugasanRepo) Daftar(_ context.Context, fl repository.FilterPenugasan) ([]repository.Penugasan, int, error) {
	f.dipanggil = true
	f.filter = fl
	return nil, 0, f.err
}

func TestPenugasanTambahValidasi(t *testing.T) {
	tests := []struct {
		nama  string
		in    repository.PenugasanBaru
		field string
	}{
		{"penilai kosong", repository.PenugasanBaru{KodeKelompok: "K", Komponen: "c"}, "penilai"},
		{"penilai spasi saja", repository.PenugasanBaru{Penilai: "   ", KodeKelompok: "K", Komponen: "c"}, "penilai"},
		{"kelompok kosong", repository.PenugasanBaru{Penilai: "D", Komponen: "c"}, "kode_kelompok"},
		{"komponen kosong", repository.PenugasanBaru{Penilai: "D", KodeKelompok: "K"}, "komponen"},
		{"penilai 65 karakter", repository.PenugasanBaru{Penilai: strings.Repeat("a", 65), KodeKelompok: "K", Komponen: "c"}, "penilai"},
	}
	for _, tc := range tests {
		t.Run(tc.nama, func(t *testing.T) {
			repo := &fakePenugasanRepo{}
			_, err := NewPenugasanService(repo).Tambah(context.Background(), "KOOR01", tc.in)
			var ve *ValidasiPenugasanError
			if !errors.As(err, &ve) {
				t.Fatalf("err = %v, want ValidasiPenugasanError", err)
			}
			if _, ada := ve.Detail[tc.field]; !ada {
				t.Fatalf("detail = %v, want ada field %q", ve.Detail, tc.field)
			}
			if repo.dipanggil {
				t.Fatal("repo tidak boleh dipanggil bila validasi gagal")
			}
		})
	}
}

func TestPenugasanTambahDipangkas(t *testing.T) {
	repo := &fakePenugasanRepo{}
	in := repository.PenugasanBaru{Penilai: " DSN01 ", KodeKelompok: " CP-2026-1-01 ", Komponen: " user-requirement "}
	if _, err := NewPenugasanService(repo).Tambah(context.Background(), "KOOR01", in); err != nil {
		t.Fatal(err)
	}
	want := repository.PenugasanBaru{Penilai: "DSN01", KodeKelompok: "CP-2026-1-01", Komponen: "user-requirement"}
	if repo.masukan != want {
		t.Fatalf("masukan ke repo = %+v, want %+v", repo.masukan, want)
	}
}

func TestPenugasanPemetaanGalat(t *testing.T) {
	valid := repository.PenugasanBaru{Penilai: "D", KodeKelompok: "K", Komponen: "c"}
	tests := []struct {
		nama    string
		repoErr error
		hapus   bool
		want    error
	}{
		{"tambah: referensi tidak ada", repository.ErrTidakDitemukan, false, ErrDataPenugasanTidakAda},
		{"hapus: penugasan tidak ada", repository.ErrTidakDitemukan, true, ErrPenugasanTidakAda},
		{"maksimal", repository.ErrPenilaiMaksimal, false, ErrPenilaiMaksimal},
		{"duplikat", repository.ErrPenugasanDuplikat, false, ErrPenugasanDuplikat},
		{"sudah dinilai", repository.ErrPenugasanSudahDinilai, true, ErrPenugasanSudahDinilai},
		{"terkunci tambah", repository.ErrNilaiTerkunci, false, ErrNilaiTerkunci},
		{"terkunci hapus", repository.ErrNilaiTerkunci, true, ErrNilaiTerkunci},
		{"sedang diproses", repository.ErrSedangDiproses, false, ErrSedangDiproses},
	}
	for _, tc := range tests {
		t.Run(tc.nama, func(t *testing.T) {
			svc := NewPenugasanService(&fakePenugasanRepo{err: tc.repoErr})
			var err error
			if tc.hapus {
				err = svc.Hapus(context.Background(), "KOOR01", 1)
			} else {
				_, err = svc.Tambah(context.Background(), "KOOR01", valid)
			}
			if !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestPenugasanPenilaiBukanPenilaiMenjadiValidasi(t *testing.T) {
	svc := NewPenugasanService(&fakePenugasanRepo{err: repository.ErrPenilaiBukanPenilai})
	_, err := svc.Tambah(context.Background(), "KOOR01", repository.PenugasanBaru{Penilai: "D", KodeKelompok: "K", Komponen: "c"})
	var ve *ValidasiPenugasanError
	if !errors.As(err, &ve) || ve.Detail["penilai"] == "" {
		t.Fatalf("err = %v, want ValidasiPenugasanError dengan detail penilai", err)
	}
}

func TestPenugasanGalatLainDiteruskan(t *testing.T) {
	boom := errors.New("db mati")
	svc := NewPenugasanService(&fakePenugasanRepo{err: boom})
	if err := svc.Hapus(context.Background(), "KOOR01", 1); !errors.Is(err, boom) {
		t.Fatalf("err = %v, want %v", err, boom)
	}
}

func TestPenugasanDaftarOffset(t *testing.T) {
	repo := &fakePenugasanRepo{}
	if _, _, err := NewPenugasanService(repo).Daftar(context.Background(), "CP-2026-1-01", "laporan-akhir", 3, 10); err != nil {
		t.Fatal(err)
	}
	want := repository.FilterPenugasan{KodeKelompok: "CP-2026-1-01", Komponen: "laporan-akhir", Limit: 10, Offset: 20}
	if repo.filter != want {
		t.Fatalf("filter = %+v, want %+v", repo.filter, want)
	}
}
