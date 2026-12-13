package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

// Galat rubrik. ErrTidakDitemukan dipakai ulang dari penilaian_repo.go.
var (
	ErrKodeRubrikAda     = errors.New("kode rubrik sudah ada")
	ErrRubrikTerkunci    = errors.New("rubrik sudah dipakai menilai")
	ErrKodeRubrikBerubah = errors.New("kode rubrik tidak dapat diubah")
	ErrRubrikDipakai     = errors.New("rubrik dipakai komponen")
)

// RubrikRingkas adalah satu baris daftar rubrik (skema RubrikRingkas di openapi.yaml).
type RubrikRingkas struct {
	ID         int64     `json:"id"`
	Kode       string    `json:"kode"`
	Versi      int       `json:"versi"`
	Nama       string    `json:"nama"`
	Terkunci   bool      `json:"terkunci"`
	DibuatPada time.Time `json:"dibuat_pada"`
}

// KriteriaMasuk adalah satu kriteria pada body POST/PUT rubrik (skema KriteriaInput).
type KriteriaMasuk struct {
	Nama      string
	Bobot     int
	CPMK      int
	Deskripsi string
}

// RubrikMasuk adalah body POST/PUT rubrik yang bentuknya sudah divalidasi service.
type RubrikMasuk struct {
	Kode     string
	Nama     string
	Kriteria []KriteriaMasuk
}

type RubrikRepo interface {
	// Buat membuat rubrik versi 1. ErrKodeRubrikAda bila kode sudah dipakai versi mana pun.
	Buat(ctx context.Context, in RubrikMasuk) (*RubrikDetail, error)
	// Daftar mengembalikan satu halaman rubrik (kode naik, versi turun) dan jumlah totalnya.
	Daftar(ctx context.Context, limit, offset int) ([]RubrikRingkas, int, error)
	// Detail mengembalikan satu rubrik beserta kriterianya. ErrTidakDitemukan bila tidak ada.
	Detail(ctx context.Context, id int64) (*RubrikDetail, error)
	// Ubah mengganti nama dan seluruh kriteria rubrik yang belum terkunci.
	// ErrRubrikTerkunci bila terkunci atau sudah ada skor yang memakai kriterianya.
	Ubah(ctx context.Context, id int64, in RubrikMasuk) (*RubrikDetail, error)
	// BuatVersi menyalin rubrik menjadi versi berikutnya dari kode yang sama (belum terkunci).
	BuatVersi(ctx context.Context, id int64) (*RubrikDetail, error)
	// Hapus menghapus rubrik beserta kriterianya. ErrTidakDitemukan bila tidak ada;
	// ErrRubrikTerkunci bila terkunci atau sudah ada skor; ErrRubrikDipakai bila masih dipakai komponen.
	Hapus(ctx context.Context, id int64) error
}

type rubrikRepo struct {
	db *sql.DB
}

func NewRubrikRepo(db *sql.DB) RubrikRepo {
	return &rubrikRepo{db: db}
}

// kodePg mengembalikan SQLSTATE bila err berasal dari PostgreSQL, selain itu string kosong.
func kodePg(err error) string {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code
	}
	return ""
}

const (
	pgPelanggaranUnik = "23505"
	pgPelanggaranFK   = "23503"
)

func (r *rubrikRepo) Buat(ctx context.Context, in RubrikMasuk) (*RubrikDetail, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if err := kunciKodeRubrik(ctx, tx, in.Kode); err != nil {
		return nil, err
	}
	ada, err := adaBaris(ctx, tx, `SELECT EXISTS (SELECT 1 FROM rubrik WHERE kode = $1)`, in.Kode)
	if err != nil {
		return nil, err
	}
	if ada {
		return nil, ErrKodeRubrikAda
	}

	var id int64
	err = tx.QueryRowContext(ctx,
		`INSERT INTO rubrik (kode, versi, nama) VALUES ($1, 1, $2) RETURNING id`,
		in.Kode, in.Nama).Scan(&id)
	if kodePg(err) == pgPelanggaranUnik {
		return nil, ErrKodeRubrikAda
	}
	if err != nil {
		return nil, err
	}
	if err := sisipKriteria(ctx, tx, id, in.Kriteria); err != nil {
		return nil, err
	}

	d, err := ambilRubrikDetail(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return d, nil
}

func (r *rubrikRepo) Daftar(ctx context.Context, limit, offset int) ([]RubrikRingkas, int, error) {
	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT count(*) FROM rubrik`).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, kode, versi, nama, terkunci, dibuat_pada
		FROM rubrik
		ORDER BY kode ASC, versi DESC
		LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	daftar := make([]RubrikRingkas, 0)
	for rows.Next() {
		var x RubrikRingkas
		if err := rows.Scan(&x.ID, &x.Kode, &x.Versi, &x.Nama, &x.Terkunci, &x.DibuatPada); err != nil {
			return nil, 0, err
		}
		daftar = append(daftar, x)
	}
	return daftar, total, rows.Err()
}

func (r *rubrikRepo) Detail(ctx context.Context, id int64) (*RubrikDetail, error) {
	return ambilRubrikDetail(ctx, r.db, id)
}

// Ubah, urutan langkah (satu transaksi):
//  1. kunci baris rubrik (FOR UPDATE); tolak bila kode body berbeda
//  2. tolak RUBRIK_TERKUNCI bila terkunci atau sudah ada skor (termasuk draf) pada kriterianya
//  3. ganti nama, hapus kriteria lama, sisipkan kriteria baru
func (r *rubrikRepo) Ubah(ctx context.Context, id int64, in RubrikMasuk) (*RubrikDetail, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var kode string
	var terkunci bool
	err = tx.QueryRowContext(ctx,
		`SELECT kode, terkunci FROM rubrik WHERE id = $1 FOR UPDATE`, id).Scan(&kode, &terkunci)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrTidakDitemukan
	}
	if err != nil {
		return nil, err
	}
	if kode != in.Kode {
		return nil, ErrKodeRubrikBerubah
	}
	if terkunci {
		return nil, ErrRubrikTerkunci
	}
	dipakai, err := adaBaris(ctx, tx, `
		SELECT EXISTS (SELECT 1 FROM skor s JOIN kriteria k ON k.id = s.kriteria_id
		               WHERE k.rubrik_id = $1)`, id)
	if err != nil {
		return nil, err
	}
	if dipakai {
		return nil, ErrRubrikTerkunci
	}

	if _, err := tx.ExecContext(ctx, `UPDATE rubrik SET nama = $2 WHERE id = $1`, id, in.Nama); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM kriteria WHERE rubrik_id = $1`, id); err != nil {
		if kodePg(err) == pgPelanggaranFK { // skor draf masuk bersamaan
			return nil, ErrRubrikTerkunci
		}
		return nil, err
	}
	if err := sisipKriteria(ctx, tx, id, in.Kriteria); err != nil {
		return nil, err
	}

	d, err := ambilRubrikDetail(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return d, nil
}

func (r *rubrikRepo) BuatVersi(ctx context.Context, id int64) (*RubrikDetail, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var kode, nama string
	err = tx.QueryRowContext(ctx, `SELECT kode, nama FROM rubrik WHERE id = $1`, id).Scan(&kode, &nama)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrTidakDitemukan
	}
	if err != nil {
		return nil, err
	}

	// Kunci per kode agar dua permintaan bersamaan tidak memakai nomor versi yang sama.
	if err := kunciKodeRubrik(ctx, tx, kode); err != nil {
		return nil, err
	}
	var versiBaru int
	if err := tx.QueryRowContext(ctx,
		`SELECT COALESCE(max(versi), 0) + 1 FROM rubrik WHERE kode = $1`, kode).Scan(&versiBaru); err != nil {
		return nil, err
	}

	var idBaru int64
	if err := tx.QueryRowContext(ctx,
		`INSERT INTO rubrik (kode, versi, nama) VALUES ($1, $2, $3) RETURNING id`,
		kode, versiBaru, nama).Scan(&idBaru); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO kriteria (rubrik_id, nama, bobot, deskripsi, cpmk)
		SELECT $2, nama, bobot, deskripsi, cpmk FROM kriteria WHERE rubrik_id = $1 ORDER BY id`,
		id, idBaru); err != nil {
		return nil, err
	}

	d, err := ambilRubrikDetail(ctx, tx, idBaru)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return d, nil
}

func (r *rubrikRepo) Hapus(ctx context.Context, id int64) error {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var terkunci bool
	err = tx.QueryRowContext(ctx, `SELECT terkunci FROM rubrik WHERE id = $1 FOR UPDATE`, id).Scan(&terkunci)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrTidakDitemukan
	}
	if err != nil {
		return err
	}
	if terkunci {
		return ErrRubrikTerkunci
	}
	dipakaiKomponen, err := adaBaris(ctx, tx, `SELECT EXISTS (SELECT 1 FROM komponen WHERE rubrik_id = $1)`, id)
	if err != nil {
		return err
	}
	if dipakaiKomponen {
		return ErrRubrikDipakai
	}
	dipakaiSkor, err := adaBaris(ctx, tx, `
		SELECT EXISTS (SELECT 1 FROM skor s JOIN kriteria k ON k.id = s.kriteria_id
		               WHERE k.rubrik_id = $1)`, id)
	if err != nil {
		return err
	}
	if dipakaiSkor {
		return ErrRubrikTerkunci
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM rubrik WHERE id = $1`, id); err != nil {
		if kodePg(err) == pgPelanggaranFK { // komponen atau skor masuk bersamaan
			return ErrRubrikDipakai
		}
		return err
	}
	return tx.Commit()
}

// kunciKodeRubrik mengambil advisory lock selama transaksi untuk satu kode rubrik.
func kunciKodeRubrik(ctx context.Context, tx *sql.Tx, kode string) error {
	_, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtext('rubrik:' || $1::text))`, kode)
	return err
}

func sisipKriteria(ctx context.Context, tx *sql.Tx, rubrikID int64, kriteria []KriteriaMasuk) error {
	for _, k := range kriteria {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO kriteria (rubrik_id, nama, bobot, deskripsi, cpmk) VALUES ($1, $2, $3, $4, $5)`,
			rubrikID, k.Nama, k.Bobot, k.Deskripsi, k.CPMK); err != nil {
			return err
		}
	}
	return nil
}

// ambilRubrikDetail membaca satu rubrik beserta kriterianya (urut id). ErrTidakDitemukan bila tidak ada.
func ambilRubrikDetail(ctx context.Context, q Querier, id int64) (*RubrikDetail, error) {
	var d RubrikDetail
	err := q.QueryRowContext(ctx, `
		SELECT id, kode, versi, nama, terkunci, dibuat_pada FROM rubrik WHERE id = $1`, id).
		Scan(&d.ID, &d.Kode, &d.Versi, &d.Nama, &d.Terkunci, &d.DibuatPada)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrTidakDitemukan
	}
	if err != nil {
		return nil, err
	}

	rows, err := q.QueryContext(ctx, `
		SELECT id, nama, bobot, cpmk, deskripsi FROM kriteria WHERE rubrik_id = $1 ORDER BY id ASC`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	d.Kriteria = make([]KriteriaDetail, 0)
	for rows.Next() {
		var k KriteriaDetail
		if err := rows.Scan(&k.ID, &k.Nama, &k.Bobot, &k.CPMK, &k.Deskripsi); err != nil {
			return nil, err
		}
		d.Kriteria = append(d.Kriteria, k)
	}
	return &d, rows.Err()
}
