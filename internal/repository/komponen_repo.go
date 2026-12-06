package repository

import (
	"context"
	"database/sql"
)

// KomponenItem adalah satu komponen penilaian (skema KomponenItem di openapi.yaml).
// RubrikNama diisi dari join dengan tabel rubrik (readOnly di kontrak).
type KomponenItem struct {
	Kode          string `json:"kode"`
	Nama          string `json:"nama"`
	RubrikID      int64  `json:"rubrik_id"`
	BobotKomponen int    `json:"bobot_komponen"`
	RubrikNama    string `json:"rubrik_nama"`
}

type KomponenRepo interface {
	// Daftar mengembalikan satu halaman komponen (urut kode naik) dan jumlah totalnya.
	Daftar(ctx context.Context, limit, offset int) ([]KomponenItem, int, error)
}

type komponenRepo struct {
	db *sql.DB
}

func NewKomponenRepo(db *sql.DB) KomponenRepo {
	return &komponenRepo{db: db}
}

func (r *komponenRepo) Daftar(ctx context.Context, limit, offset int) ([]KomponenItem, int, error) {
	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT count(*) FROM komponen`).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT k.kode, k.nama, k.rubrik_id, k.bobot_komponen, r.nama
		FROM komponen k
		JOIN rubrik r ON r.id = k.rubrik_id
		ORDER BY k.kode ASC
		LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	daftar := make([]KomponenItem, 0)
	for rows.Next() {
		var k KomponenItem
		if err := rows.Scan(&k.Kode, &k.Nama, &k.RubrikID, &k.BobotKomponen, &k.RubrikNama); err != nil {
			return nil, 0, err
		}
		daftar = append(daftar, k)
	}
	return daftar, total, rows.Err()
}
