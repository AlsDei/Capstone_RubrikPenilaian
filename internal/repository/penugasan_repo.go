package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/domain"
)

// Galat khusus penugasan. ErrTidakDitemukan dan ErrNilaiTerkunci dipakai ulang dari penilaian_repo.go.
var (
	ErrPenilaiMaksimal       = errors.New("kelompok x komponen ini sudah memiliki 4 penilai")
	ErrPenugasanDuplikat     = errors.New("penilai sudah ditugaskan pada kelompok x komponen ini")
	ErrPenugasanSudahDinilai = errors.New("penilai sudah mengirim penilaian, penugasan tidak dapat dicabut")
	ErrPenilaiBukanPenilai   = errors.New("penilai harus berperan dosen atau mitra")
)

// Penugasan adalah satu baris penugasan (skema Penugasan di openapi.yaml).
type Penugasan struct {
	ID              int64     `json:"id"`
	Penilai         string    `json:"penilai"`
	NamaPenilai     string    `json:"nama_penilai"`
	PeranPenilai    string    `json:"peran_penilai"`
	KodeKelompok    string    `json:"kode_kelompok"`
	Komponen        string    `json:"komponen"`
	StatusPenilaian string    `json:"status_penilaian"`
	DibuatPada      time.Time `json:"dibuat_pada"`
}

// PenugasanBaru adalah masukan POST /penugasan yang sudah divalidasi bentuknya oleh service.
type PenugasanBaru struct {
	Penilai      string
	KodeKelompok string
	Komponen     string
}

// FilterPenugasan: string kosong berarti tidak disaring.
type FilterPenugasan struct {
	KodeKelompok string
	Komponen     string
	Limit        int
	Offset       int
}

type PenugasanRepo interface {
	// Tambah menugaskan penilai (M5-03). Membuat baris hasil_komponen bila belum ada.
	Tambah(ctx context.Context, aktor string, in PenugasanBaru) (*Penugasan, error)
	// Hapus mencabut penugasan yang belum dikirim penilaiannya.
	Hapus(ctx context.Context, aktor string, id int64) error
	// Daftar mengembalikan satu halaman penugasan (id naik) dan jumlah total yang cocok.
	Daftar(ctx context.Context, f FilterPenugasan) ([]Penugasan, int, error)
}

type penugasanRepo struct {
	db *sql.DB
}

func NewPenugasanRepo(db *sql.DB) PenugasanRepo {
	return &penugasanRepo{db: db}
}

// Tambah, urutan langkah (semua dalam satu transaksi):
//  1. validasi penilai, kelompok, komponen (404 / 422)
//  2. buat baris hasil_komponen bila belum ada (ia menjadi kunci konkurensi)
//  3. kunciHasil: FOR UPDATE, status harus berjalan (NILAI_TERKUNCI)
//  4. tolak duplikat, lalu tolak bila sudah 4 penilai (dihitung SETELAH kunci)
//  5. insert penugasan dan catat audit PENUGASAN_DITAMBAH
func (r *penugasanRepo) Tambah(ctx context.Context, aktor string, in PenugasanBaru) (*Penugasan, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	p := &Penugasan{
		Penilai:         in.Penilai,
		KodeKelompok:    in.KodeKelompok,
		Komponen:        in.Komponen,
		StatusPenilaian: "belum_dinilai",
	}

	err = tx.QueryRowContext(ctx,
		`SELECT nama, peran FROM pengguna WHERE identitas = $1`, in.Penilai).
		Scan(&p.NamaPenilai, &p.PeranPenilai)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrTidakDitemukan
	}
	if err != nil {
		return nil, err
	}
	if !domain.PeranBolehMenilai(p.PeranPenilai) {
		return nil, ErrPenilaiBukanPenilai
	}

	for _, q := range []struct{ sql, arg string }{
		{`SELECT EXISTS (SELECT 1 FROM kelompok WHERE kode_kelompok = $1)`, in.KodeKelompok},
		{`SELECT EXISTS (SELECT 1 FROM komponen WHERE kode = $1)`, in.Komponen},
	} {
		ada, err := adaBaris(ctx, tx, q.sql, q.arg)
		if err != nil {
			return nil, err
		}
		if !ada {
			return nil, ErrTidakDitemukan
		}
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO hasil_komponen (kode_kelompok, komponen) VALUES ($1, $2)
		ON CONFLICT (kode_kelompok, komponen) DO NOTHING`,
		in.KodeKelompok, in.Komponen); err != nil {
		return nil, err
	}

	status, err := kunciHasil(ctx, tx, in.KodeKelompok, in.Komponen)
	if err != nil {
		return nil, err
	}
	if status != string(domain.StatusBerjalan) {
		return nil, ErrNilaiTerkunci
	}

	duplikat, err := adaBaris(ctx, tx, `
		SELECT EXISTS (SELECT 1 FROM penugasan
		               WHERE penilai = $1 AND kode_kelompok = $2 AND komponen = $3)`,
		in.Penilai, in.KodeKelompok, in.Komponen)
	if err != nil {
		return nil, err
	}
	if duplikat {
		return nil, ErrPenugasanDuplikat
	}

	var jumlah int
	if err := tx.QueryRowContext(ctx,
		`SELECT count(*) FROM penugasan WHERE kode_kelompok = $1 AND komponen = $2`,
		in.KodeKelompok, in.Komponen).Scan(&jumlah); err != nil {
		return nil, err
	}
	if jumlah >= domain.MaksPenilaiPerKomponen {
		return nil, ErrPenilaiMaksimal
	}

	err = tx.QueryRowContext(ctx, `
		INSERT INTO penugasan (penilai, kode_kelompok, komponen) VALUES ($1, $2, $3)
		RETURNING id, dibuat_pada`,
		in.Penilai, in.KodeKelompok, in.Komponen).Scan(&p.ID, &p.DibuatPada)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" { // pengaman; kunci baris seharusnya sudah mencegahnya
			return nil, ErrPenugasanDuplikat
		}
		return nil, err
	}

	if err := CatatAudit(ctx, tx, EntriAudit{
		Aktor:        aktor,
		Aksi:         "PENUGASAN_DITAMBAH",
		KodeKelompok: in.KodeKelompok,
		Komponen:     in.Komponen,
		NilaiBaru:    map[string]any{"penugasan_id": p.ID, "penilai": in.Penilai},
	}); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return p, nil
}

// Hapus, urutan langkah:
//  1. baca penugasan (404)
//  2. kunciHasil; status harus berjalan (NILAI_TERKUNCI)
//  3. tolak bila penilaiannya sudah dikirim (PENUGASAN_SUDAH_DINILAI); draf boleh dicabut
//  4. DELETE (penilaian dan skor draf ikut terhapus lewat ON DELETE CASCADE), catat audit
//
// Status penilaian dibaca SETELAH kunci, jadi tidak bisa bentrok dengan kirim yang sedang berjalan.
func (r *penugasanRepo) Hapus(ctx context.Context, aktor string, id int64) error {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var penilai, kodeKelompok, komponen string
	err = tx.QueryRowContext(ctx,
		`SELECT penilai, kode_kelompok, komponen FROM penugasan WHERE id = $1`, id).
		Scan(&penilai, &kodeKelompok, &komponen)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrTidakDitemukan
	}
	if err != nil {
		return err
	}

	status, err := kunciHasil(ctx, tx, kodeKelompok, komponen)
	if err != nil {
		return err
	}
	if status != string(domain.StatusBerjalan) {
		return ErrNilaiTerkunci
	}

	var statusPenilaian sql.NullString
	err = tx.QueryRowContext(ctx,
		`SELECT status FROM penilaian WHERE penugasan_id = $1`, id).Scan(&statusPenilaian)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if statusPenilaian.Valid && statusPenilaian.String == "dikirim" {
		return ErrPenugasanSudahDinilai
	}

	res, err := tx.ExecContext(ctx, `DELETE FROM penugasan WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil {
		return err
	} else if n == 0 { // sudah dicabut transaksi lain
		return ErrTidakDitemukan
	}

	if err := CatatAudit(ctx, tx, EntriAudit{
		Aktor:        aktor,
		Aksi:         "PENUGASAN_DIHAPUS",
		KodeKelompok: kodeKelompok,
		Komponen:     komponen,
		NilaiLama:    map[string]any{"penugasan_id": id, "penilai": penilai},
	}); err != nil {
		return err
	}
	return tx.Commit()
}

const saringPenugasan = `($1::text = '' OR p.kode_kelompok = $1) AND ($2::text = '' OR p.komponen = $2)`

func (r *penugasanRepo) Daftar(ctx context.Context, f FilterPenugasan) ([]Penugasan, int, error) {
	var total int
	if err := r.db.QueryRowContext(ctx,
		`SELECT count(*) FROM penugasan p WHERE `+saringPenugasan,
		f.KodeKelompok, f.Komponen).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT p.id, p.penilai, u.nama, u.peran, p.kode_kelompok, p.komponen,
		       COALESCE(pn.status, 'belum_dinilai'), p.dibuat_pada
		FROM penugasan p
		JOIN pengguna u ON u.identitas = p.penilai
		LEFT JOIN penilaian pn ON pn.penugasan_id = p.id
		WHERE `+saringPenugasan+`
		ORDER BY p.id ASC
		LIMIT $3 OFFSET $4`,
		f.KodeKelompok, f.Komponen, f.Limit, f.Offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	daftar := make([]Penugasan, 0)
	for rows.Next() {
		var p Penugasan
		if err := rows.Scan(&p.ID, &p.Penilai, &p.NamaPenilai, &p.PeranPenilai,
			&p.KodeKelompok, &p.Komponen, &p.StatusPenilaian, &p.DibuatPada); err != nil {
			return nil, 0, err
		}
		daftar = append(daftar, p)
	}
	return daftar, total, rows.Err()
}

// adaBaris menjalankan kueri "SELECT EXISTS (...)" dengan satu argumen teks atau lebih.
func adaBaris(ctx context.Context, q Querier, query string, args ...any) (bool, error) {
	var ada bool
	err := q.QueryRowContext(ctx, query, args...).Scan(&ada)
	return ada, err
}
