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
	KodeKelompok       *string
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
	var kodeKelompok sql.NullString
	err := r.db.QueryRowContext(ctx,
		`SELECT p.identitas, p.nama, p.peran, p.password_hash, p.harus_ganti_password,
		        CASE WHEN p.peran = 'mahasiswa' THEN ak.kode_kelompok END
		 FROM pengguna p
		 LEFT JOIN anggota_kelompok ak ON ak.nrp = p.identitas
		 WHERE p.identitas = $1`, identitas).
		Scan(&p.Identitas, &p.Nama, &p.Peran, &p.PasswordHash, &p.HarusGantiPassword, &kodeKelompok)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if kodeKelompok.Valid {
		p.KodeKelompok = &kodeKelompok.String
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
