package repository

import (
	"context"
	"database/sql"
	"errors"
)

type Pengguna struct {
	Identitas          string
	Nama               string
	Peran              string
	PasswordHash       string
	HarusGantiPassword bool
}

type PenggunaRepo interface {
	GetByIdentitas(ctx context.Context, identitas string) (*Pengguna, error)
	UpdatePassword(ctx context.Context, identitas, passwordHashBaru string) error
}

type penggunaRepo struct {
	db *sql.DB
}

func NewPenggunaRepo(db *sql.DB) PenggunaRepo {
	return &penggunaRepo{db: db}
}

func (r *penggunaRepo) GetByIdentitas(ctx context.Context, identitas string) (*Pengguna, error) {
	var p Pengguna
	err := r.db.QueryRowContext(ctx,
		`SELECT identitas, nama, peran, password_hash, harus_ganti_password
		 FROM pengguna WHERE identitas = $1`, identitas).
		Scan(&p.Identitas, &p.Nama, &p.Peran, &p.PasswordHash, &p.HarusGantiPassword)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *penggunaRepo) UpdatePassword(ctx context.Context, identitas, passwordHashBaru string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE pengguna
		 SET password_hash = $1, harus_ganti_password = FALSE
		 WHERE identitas = $2`,
		passwordHashBaru, identitas)
	return err
}
