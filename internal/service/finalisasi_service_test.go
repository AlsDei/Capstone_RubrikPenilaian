package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/domain"
	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/repository"
)

type fakeFinalisasiRepo struct {
	alasanDiterima string
	dipanggil      bool
	err            error
}

func (f *fakeFinalisasiRepo) Finalisasi(context.Context, string, string, string) (*repository.HasilItem, error) {
	return nil, f.err
}

func (f *fakeFinalisasiRepo) BukaKembali(_ context.Context, _, _, _, alasan string) (*repository.HasilItem, error) {
	f.dipanggil, f.alasanDiterima = true, alasan
	return &repository.HasilItem{}, f.err
}

func (f *fakeFinalisasiRepo) Rilis(context.Context, string, string, string) (*repository.HasilItem, error) {
	return nil, f.err
}

func TestBukaKembaliValidasiAlasan(t *testing.T) {
	ctx := context.Background()

	for _, alasan := range []string{"", "         ", "pendek", strings.Repeat("a", 501)} {
		f := &fakeFinalisasiRepo{}
		_, err := NewFinalisasiService(f).BukaKembali(ctx, "KOOR01", "K1", "user-requirement", alasan)
		if !errors.Is(err, domain.ErrAlasanTidakValid) || f.dipanggil {
			t.Fatalf("alasan %q: err=%v dipanggil=%v, repository tidak boleh dipanggil", alasan, err, f.dipanggil)
		}
	}

	f := &fakeFinalisasiRepo{}
	if _, err := NewFinalisasiService(f).BukaKembali(ctx, "KOOR01", "K1", "user-requirement", "   koreksi skor penilai   "); err != nil {
		t.Fatal(err)
	}
	if f.alasanDiterima != "koreksi skor penilai" {
		t.Fatalf("alasan ke repository = %q, want yang sudah dipangkas", f.alasanDiterima)
	}
}

func TestPetakanGalatHasil(t *testing.T) {
	tests := []struct {
		in   error
		want error
	}{
		{repository.ErrTidakDitemukan, ErrHasilTidakAda},
		{repository.ErrSedangDiproses, ErrSedangDiproses},
		{domain.ErrSkorKriteriaKosong, domain.ErrBelumLengkap},
		{domain.ErrPerluKalibrasi, domain.ErrPerluKalibrasi},
		{domain.ErrStatusTidakValid, domain.ErrStatusTidakValid},
	}
	for _, tc := range tests {
		if got := petakanGalatHasil(tc.in); !errors.Is(got, tc.want) {
			t.Errorf("petakan(%v) = %v, want %v", tc.in, got, tc.want)
		}
	}
	if petakanGalatHasil(nil) != nil {
		t.Error("nil harus tetap nil")
	}
}
