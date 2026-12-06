package service

import (
	"context"
	"errors"
	"testing"

	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/repository"
)

type fakeNilaiKelompokRepo struct {
	milik        string
	milikErr     error
	ambilKode    string
	ambilPanggil int
	ambilErr     error
}

func (f *fakeNilaiKelompokRepo) KelompokMahasiswa(_ context.Context, _ string) (string, error) {
	return f.milik, f.milikErr
}
func (f *fakeNilaiKelompokRepo) Ambil(_ context.Context, kode string) (*repository.NilaiKelompok, error) {
	f.ambilPanggil++
	f.ambilKode = kode
	if f.ambilErr != nil {
		return nil, f.ambilErr
	}
	return &repository.NilaiKelompok{KodeKelompok: kode, Komponen: []repository.NilaiKomponen{}}, nil
}

func TestNilaiKelompokAksesMahasiswa(t *testing.T) {
	ctx := context.Background()

	t.Run("kelompok sendiri diizinkan", func(t *testing.T) {
		f := &fakeNilaiKelompokRepo{milik: "CP-1"}
		n, err := NewNilaiKelompokService(f).Ambil(ctx, "5025000001", "mahasiswa", "CP-1")
		if err != nil || n.KodeKelompok != "CP-1" {
			t.Fatalf("n=%v err=%v", n, err)
		}
	})
	t.Run("kelompok lain ditolak dan data tidak dibaca (AC-6)", func(t *testing.T) {
		f := &fakeNilaiKelompokRepo{milik: "CP-1"}
		_, err := NewNilaiKelompokService(f).Ambil(ctx, "5025000001", "mahasiswa", "CP-2")
		if !errors.Is(err, ErrDilarangLihatKelompok) || f.ambilPanggil != 0 {
			t.Fatalf("err=%v ambil=%d, want 403 tanpa membaca nilai", err, f.ambilPanggil)
		}
	})
	t.Run("kelompok tak ada tetap 403 agar keberadaan tidak bocor", func(t *testing.T) {
		f := &fakeNilaiKelompokRepo{milik: "CP-1", ambilErr: repository.ErrTidakDitemukan}
		_, err := NewNilaiKelompokService(f).Ambil(ctx, "5025000001", "mahasiswa", "CP-XX")
		if !errors.Is(err, ErrDilarangLihatKelompok) {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("mahasiswa tanpa kelompok ditolak", func(t *testing.T) {
		f := &fakeNilaiKelompokRepo{milikErr: repository.ErrTidakDitemukan}
		_, err := NewNilaiKelompokService(f).Ambil(ctx, "5025000001", "mahasiswa", "CP-1")
		if !errors.Is(err, ErrDilarangLihatKelompok) || f.ambilPanggil != 0 {
			t.Fatalf("err=%v", err)
		}
	})
	t.Run("galat basis data diteruskan", func(t *testing.T) {
		boom := errors.New("db mati")
		f := &fakeNilaiKelompokRepo{milikErr: boom}
		if _, err := NewNilaiKelompokService(f).Ambil(ctx, "x", "mahasiswa", "CP-1"); !errors.Is(err, boom) {
			t.Fatalf("err = %v", err)
		}
	})
}

func TestNilaiKelompokAksesKoordinatorDanPeranLain(t *testing.T) {
	ctx := context.Background()

	f := &fakeNilaiKelompokRepo{}
	if _, err := NewNilaiKelompokService(f).Ambil(ctx, "KOOR01", "koordinator", "CP-9"); err != nil || f.ambilKode != "CP-9" {
		t.Fatalf("err=%v kode=%q", err, f.ambilKode)
	}

	f = &fakeNilaiKelompokRepo{ambilErr: repository.ErrTidakDitemukan}
	if _, err := NewNilaiKelompokService(f).Ambil(ctx, "KOOR01", "koordinator", "CP-XX"); !errors.Is(err, ErrKelompokTidakAda) {
		t.Fatalf("err = %v, want ErrKelompokTidakAda", err)
	}

	for _, peran := range []string{"dosen", "mitra", ""} {
		f = &fakeNilaiKelompokRepo{}
		if _, err := NewNilaiKelompokService(f).Ambil(ctx, "D1", peran, "CP-1"); !errors.Is(err, ErrDilarangLihatKelompok) || f.ambilPanggil != 0 {
			t.Fatalf("peran %q: err=%v", peran, err)
		}
	}
}
