package service

import (
	"context"
	"testing"
	"time"

	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/auth"
	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/repository"
)

type fakePenggunaRepo struct {
	pengguna *repository.Pengguna
}

func (r *fakePenggunaRepo) GetByIdentitas(context.Context, string) (*repository.Pengguna, error) {
	return r.pengguna, nil
}

func (r *fakePenggunaRepo) UpdatePassword(_ context.Context, _ string, hash string) error {
	r.pengguna.PasswordHash = hash
	return nil
}

func TestAuthServiceMempertahankanKodeKelompokSaatLoginDanGantiPassword(t *testing.T) {
	ctx := context.Background()
	kodeKelompok := "CP-2026-1-01"
	hash, err := auth.HashPassword("password-lama")
	if err != nil {
		t.Fatal(err)
	}
	repo := &fakePenggunaRepo{pengguna: &repository.Pengguna{
		Identitas:          "1234567890",
		Nama:               "Mahasiswa Uji",
		Peran:              "mahasiswa",
		PasswordHash:       hash,
		HarusGantiPassword: true,
		KodeKelompok:       &kodeKelompok,
	}}
	svc := NewAuthService(repo, "secret-uji")
	now := time.Now()

	login, err := svc.Login(ctx, repo.pengguna.Identitas, "password-lama", now)
	if err != nil {
		t.Fatal(err)
	}
	if login.KodeKelompok == nil || *login.KodeKelompok != kodeKelompok {
		t.Fatalf("kode_kelompok saat login = %v, want %q", login.KodeKelompok, kodeKelompok)
	}

	ganti, err := svc.GantiPassword(ctx, repo.pengguna.Identitas, "password-baru", now)
	if err != nil {
		t.Fatal(err)
	}
	if ganti.KodeKelompok == nil || *ganti.KodeKelompok != kodeKelompok {
		t.Fatalf("kode_kelompok setelah ganti password = %v, want %q", ganti.KodeKelompok, kodeKelompok)
	}
}
