package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"
)

// Querier dipenuhi oleh *sql.DB maupun *sql.Tx. CatatAudit menerimanya agar
// baris audit bisa ditulis di dalam transaksi yang sama dengan perubahannya.
type Querier interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// EntriAudit adalah satu baris audit yang akan ditulis.
// String kosong disimpan sebagai NULL; NilaiLama dan NilaiBaru (nil = NULL)
// diubah ke JSON dengan json.Marshal.
type EntriAudit struct {
	Aktor        string
	Aksi         string
	KodeKelompok string
	Komponen     string
	NilaiLama    any
	NilaiBaru    any
	Alasan       string
}

// CatatAudit menambahkan satu baris ke audit_log memakai q. Panggil dengan *sql.Tx
// supaya audit dan perubahan data di-COMMIT atau di-ROLLBACK bersama (AC-9).
func CatatAudit(ctx context.Context, q Querier, e EntriAudit) error {
	lama, err := keJSON(e.NilaiLama)
	if err != nil {
		return err
	}
	baru, err := keJSON(e.NilaiBaru)
	if err != nil {
		return err
	}
	_, err = q.ExecContext(ctx,
		`INSERT INTO audit_log (aktor, aksi, kode_kelompok, komponen, nilai_lama, nilai_baru, alasan)
		 VALUES ($1, $2, $3, $4, $5::jsonb, $6::jsonb, $7)`,
		e.Aktor, e.Aksi, kosongJadiNull(e.KodeKelompok), kosongJadiNull(e.Komponen), lama, baru, kosongJadiNull(e.Alasan))
	return err
}

func kosongJadiNull(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func keJSON(v any) (any, error) {
	if v == nil {
		return nil, nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return string(b), nil
}

// FilterAudit: string kosong berarti tidak disaring.
type FilterAudit struct {
	KodeKelompok string
	Komponen     string
	Limit        int
	Offset       int
}

// BarisAudit adalah satu baris audit yang dibaca. Kolom NULL menjadi nil.
type BarisAudit struct {
	ID           int64
	Waktu        time.Time
	Aktor        string
	Aksi         string
	KodeKelompok *string
	Komponen     *string
	NilaiLama    json.RawMessage
	NilaiBaru    json.RawMessage
	Alasan       *string
}

type AuditRepo interface {
	// Daftar mengembalikan satu halaman audit (terbaru lebih dulu) dan jumlah total yang cocok.
	Daftar(ctx context.Context, f FilterAudit) ([]BarisAudit, int, error)
}

type auditRepo struct {
	db *sql.DB
}

func NewAuditRepo(db *sql.DB) AuditRepo {
	return &auditRepo{db: db}
}

const saringAudit = `($1::text = '' OR kode_kelompok = $1) AND ($2::text = '' OR komponen = $2)`

func (r *auditRepo) Daftar(ctx context.Context, f FilterAudit) ([]BarisAudit, int, error) {
	var total int
	if err := r.db.QueryRowContext(ctx,
		`SELECT count(*) FROM audit_log WHERE `+saringAudit,
		f.KodeKelompok, f.Komponen).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := r.db.QueryContext(ctx,
		`SELECT id, waktu, aktor, aksi, kode_kelompok, komponen, nilai_lama, nilai_baru, alasan
		 FROM audit_log WHERE `+saringAudit+`
		 ORDER BY waktu DESC, id DESC
		 LIMIT $3 OFFSET $4`,
		f.KodeKelompok, f.Komponen, f.Limit, f.Offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	hasil := []BarisAudit{}
	for rows.Next() {
		var b BarisAudit
		var kelompok, komponen, alasan sql.NullString
		var lama, baru []byte
		if err := rows.Scan(&b.ID, &b.Waktu, &b.Aktor, &b.Aksi,
			&kelompok, &komponen, &lama, &baru, &alasan); err != nil {
			return nil, 0, err
		}
		b.KodeKelompok = ptrString(kelompok)
		b.Komponen = ptrString(komponen)
		b.Alasan = ptrString(alasan)
		b.NilaiLama = json.RawMessage(lama)
		b.NilaiBaru = json.RawMessage(baru)
		hasil = append(hasil, b)
	}
	return hasil, total, rows.Err()
}

func ptrString(s sql.NullString) *string {
	if !s.Valid {
		return nil
	}
	return &s.String
}
