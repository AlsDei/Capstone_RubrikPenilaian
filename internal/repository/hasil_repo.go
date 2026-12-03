package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// HasilItem adalah satu baris hasil kelompok x komponen (skema HasilItem di openapi.yaml).
// NilaiGabungan berupa string dua desimal persis dari NUMERIC(5,2), nil bila belum ada.
type HasilItem struct {
	KodeKelompok    string    `json:"kode_kelompok"`
	NamaKelompok    string    `json:"nama_kelompok"`
	Komponen        string    `json:"komponen"`
	NamaKomponen    string    `json:"nama_komponen"`
	Status          string    `json:"status"`
	NilaiGabungan   *string   `json:"nilai_gabungan"`
	PerluKalibrasi  bool      `json:"perlu_kalibrasi"`
	JumlahPenugasan int       `json:"jumlah_penugasan"`
	JumlahDikirim   int       `json:"jumlah_dikirim"`
	DiubahPada      time.Time `json:"diubah_pada"`
}

// ambilHasilItem membaca satu baris hasil. ErrTidakDitemukan bila barisnya tidak ada.
func ambilHasilItem(ctx context.Context, q Querier, kodeKelompok, komponen string) (*HasilItem, error) {
	var h HasilItem
	var nilai sql.NullString
	err := q.QueryRowContext(ctx, `
		SELECT hk.kode_kelompok, k.nama, hk.komponen, km.nama, hk.status,
		       hk.nilai_gabungan::text, hk.perlu_kalibrasi,
		       (SELECT count(*) FROM penugasan p
		         WHERE p.kode_kelompok = hk.kode_kelompok AND p.komponen = hk.komponen),
		       (SELECT count(*) FROM penugasan p
		         JOIN penilaian pn ON pn.penugasan_id = p.id AND pn.status = 'dikirim'
		         WHERE p.kode_kelompok = hk.kode_kelompok AND p.komponen = hk.komponen),
		       hk.diubah_pada
		FROM hasil_komponen hk
		JOIN kelompok k ON k.kode_kelompok = hk.kode_kelompok
		JOIN komponen km ON km.kode = hk.komponen
		WHERE hk.kode_kelompok = $1 AND hk.komponen = $2`,
		kodeKelompok, komponen).Scan(
		&h.KodeKelompok, &h.NamaKelompok, &h.Komponen, &h.NamaKomponen, &h.Status,
		&nilai, &h.PerluKalibrasi, &h.JumlahPenugasan, &h.JumlahDikirim, &h.DiubahPada)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrTidakDitemukan
	}
	if err != nil {
		return nil, err
	}
	if nilai.Valid {
		s := nilai.String
		h.NilaiGabungan = &s
	}
	return &h, nil
}
