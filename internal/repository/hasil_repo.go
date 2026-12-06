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

// FilterHasil: string kosong berarti tidak disaring.
type FilterHasil struct {
	KodeKelompok string
	Komponen     string
	Limit        int
	Offset       int
}

type HasilRepo interface {
	// Daftar mengembalikan satu halaman hasil (urut kode_kelompok, komponen) dan jumlah total yang cocok.
	Daftar(ctx context.Context, f FilterHasil) ([]HasilItem, int, error)
}

type hasilRepo struct {
	db *sql.DB
}

func NewHasilRepo(db *sql.DB) HasilRepo {
	return &hasilRepo{db: db}
}

// sqlHasilItem adalah SELECT bersama untuk satu atau banyak baris hasil; pemanggil menambahkan WHERE.
const sqlHasilItem = `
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
	JOIN komponen km ON km.kode = hk.komponen`

// pemindaiBaris dipenuhi oleh *sql.Row dan *sql.Rows.
type pemindaiBaris interface {
	Scan(dest ...any) error
}

func pindaiHasilItem(s pemindaiBaris) (*HasilItem, error) {
	var h HasilItem
	var nilai sql.NullString
	if err := s.Scan(
		&h.KodeKelompok, &h.NamaKelompok, &h.Komponen, &h.NamaKomponen, &h.Status,
		&nilai, &h.PerluKalibrasi, &h.JumlahPenugasan, &h.JumlahDikirim, &h.DiubahPada); err != nil {
		return nil, err
	}
	if nilai.Valid {
		v := nilai.String
		h.NilaiGabungan = &v
	}
	return &h, nil
}

// ambilHasilItem membaca satu baris hasil. ErrTidakDitemukan bila barisnya tidak ada.
func ambilHasilItem(ctx context.Context, q Querier, kodeKelompok, komponen string) (*HasilItem, error) {
	h, err := pindaiHasilItem(q.QueryRowContext(ctx,
		sqlHasilItem+` WHERE hk.kode_kelompok = $1 AND hk.komponen = $2`, kodeKelompok, komponen))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrTidakDitemukan
	}
	return h, err
}

const saringHasil = `($1::text = '' OR hk.kode_kelompok = $1) AND ($2::text = '' OR hk.komponen = $2)`

func (r *hasilRepo) Daftar(ctx context.Context, f FilterHasil) ([]HasilItem, int, error) {
	var total int
	if err := r.db.QueryRowContext(ctx,
		`SELECT count(*) FROM hasil_komponen hk WHERE `+saringHasil,
		f.KodeKelompok, f.Komponen).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := r.db.QueryContext(ctx,
		sqlHasilItem+` WHERE `+saringHasil+`
		ORDER BY hk.kode_kelompok ASC, hk.komponen ASC
		LIMIT $3 OFFSET $4`,
		f.KodeKelompok, f.Komponen, f.Limit, f.Offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	daftar := make([]HasilItem, 0)
	for rows.Next() {
		h, err := pindaiHasilItem(rows)
		if err != nil {
			return nil, 0, err
		}
		daftar = append(daftar, *h)
	}
	return daftar, total, rows.Err()
}
