package service

import (
	"context"
	"errors"
	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/auth"
	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/repository"
	"time"
	"unicode/utf8"
)

var (
	ErrKredensialSalah  = errors.New("kredensial salah")
	ErrTidakPerluGanti  = errors.New("tidak perlu ganti password")
	ErrValidasiPassword = errors.New("password tidak memenuhi syarat")
)

type LoginHasil struct {
	Token              string
	Identitas          string
	Nama               string
	Peran              string
	HarusGantiPassword bool
	KodeKelompok       *string
}

type AuthService struct {
	repo      repository.PenggunaRepo
	jwtSecret []byte
}

func NewAuthService(repo repository.PenggunaRepo, jwtSecret string) *AuthService {
	return &AuthService{repo: repo, jwtSecret: []byte(jwtSecret)}
}

// Login
func (s *AuthService) Login(ctx context.Context, identitas, password string, now time.Time) (*LoginHasil, error) {
	p, err := s.repo.GetByIdentitas(ctx, identitas)
	if err != nil {
		return nil, err
	}

	if p == nil {
		return nil, ErrKredensialSalah
	}
	if err := auth.CheckPassword(p.PasswordHash, password); err != nil {
		return nil, ErrKredensialSalah
	}

	token, err := auth.CreateTokenGanti(p.Identitas, p.Peran, p.HarusGantiPassword, s.jwtSecret, now)
	if err != nil {
		return nil, err
	}
	return &LoginHasil{
		Token:              token,
		Identitas:          p.Identitas,
		Nama:               p.Nama,
		Peran:              p.Peran,
		HarusGantiPassword: p.HarusGantiPassword,
		KodeKelompok:       p.KodeKelompok,
	}, nil
}

// Ganti password dan generate token baru
func (s *AuthService) GantiPassword(ctx context.Context, identitas, passwordBaru string, now time.Time) (*LoginHasil, error) {
	p, err := s.repo.GetByIdentitas(ctx, identitas)
	if err != nil {
		return nil, err
	}
	if p == nil || !p.HarusGantiPassword {
		return nil, ErrTidakPerluGanti
	}

	// Validasi panjang minimal 8 karakter dan maksimal 72 byte (batas bcrypt).
	if utf8.RuneCountInString(passwordBaru) < 8 || len(passwordBaru) > 72 {
		return nil, ErrValidasiPassword
	}

	hash, err := auth.HashPassword(passwordBaru)
	if err != nil {
		return nil, err
	}
	if err := s.repo.UpdatePassword(ctx, identitas, hash); err != nil {
		return nil, err
	}

	token, err := auth.CreateToken(p.Identitas, p.Peran, s.jwtSecret, now)
	if err != nil {
		return nil, err
	}
	return &LoginHasil{
		Token:              token,
		Identitas:          p.Identitas,
		Nama:               p.Nama,
		Peran:              p.Peran,
		HarusGantiPassword: false,
		KodeKelompok:       p.KodeKelompok,
	}, nil
}
