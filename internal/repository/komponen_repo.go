package repository

import (
	"context"
	"database/sql"
	"errors"
)

// ErrKomponenTerpakai: komponen sudah punya penugasan atau hasil sehingga tidak boleh
// dihapus, dipindah ke rubrik lain, atau diubah bobotnya (nama boleh). ErrTidakDitemukan dipakai ulang bila rubrik tidak ada.
var ErrKomponenTerpakai = errors.New("komponen sudah memiliki data penilaian")

// KomponenMasuk adalah satu komponen pada body PUT /komponen yang bentuknya sudah divalidasi service.
type KomponenMasuk struct {
	Kode          string
	Nama          string
	RubrikID      int64
	BobotKomponen int
}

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

	// Ganti mengganti seluruh daftar komponen dalam satu transaksi dan mengembalikan daftar barunya
	// (urut kode naik). ErrTidakDitemukan bila ada rubrik yang tidak ada; ErrKomponenTerpakai bila
	// komponen yang sudah punya penugasan atau hasil dihapus, dipindah ke rubrik lain, atau diubah bobotnya
	// (bobot memengaruhi nilai_akhir di rekap dan nilai yang sudah dirilis ke mahasiswa).
	Ganti(ctx context.Context, daftar []KomponenMasuk) ([]KomponenItem, error)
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

// Ganti, urutan langkah (satu transaksi):
//  1. kunci tabel komponen (SHARE ROW EXCLUSIVE: PUT bersamaan bergiliran, pembacaan dan
//     pengecekan FK tetap jalan)
//  2. pastikan semua rubrik_id ada (404)
//  3. hapus komponen yang tidak ada di daftar baru; tolak bila terpakai (409)
//  4. sisipkan komponen baru; ubah yang berbeda; tolak pindah rubrik atau ubah bobot bila terpakai (409).
//     Mengubah nama saja diperbolehkan karena tidak memengaruhi nilai
//  5. baca ulang seluruh daftar untuk respons
//
// Tidak memakai hapus-semua-lalu-sisipkan karena penugasan dan hasil_komponen mereferensi komponen.kode.
func (r *komponenRepo) Ganti(ctx context.Context, daftar []KomponenMasuk) ([]KomponenItem, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	hasil, err := gantiKomponenTx(ctx, tx, daftar)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return hasil, nil
}

type komponenAda struct {
	rubrikID int64
	nama     string
	bobot    int
}

func gantiKomponenTx(ctx context.Context, tx *sql.Tx, daftar []KomponenMasuk) ([]KomponenItem, error) {
	if _, err := tx.ExecContext(ctx, `LOCK TABLE komponen IN SHARE ROW EXCLUSIVE MODE`); err != nil {
		return nil, err
	}

	for _, k := range daftar {
		ada, err := adaBaris(ctx, tx, `SELECT EXISTS (SELECT 1 FROM rubrik WHERE id = $1)`, k.RubrikID)
		if err != nil {
			return nil, err
		}
		if !ada {
			return nil, ErrTidakDitemukan
		}
	}

	rows, err := tx.QueryContext(ctx, `SELECT kode, rubrik_id, nama, bobot_komponen FROM komponen`)
	if err != nil {
		return nil, err
	}
	lama := map[string]komponenAda{}
	for rows.Next() {
		var kode string
		var x komponenAda
		if err := rows.Scan(&kode, &x.rubrikID, &x.nama, &x.bobot); err != nil {
			rows.Close()
			return nil, err
		}
		lama[kode] = x
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	baru := make(map[string]bool, len(daftar))
	for _, k := range daftar {
		baru[k.Kode] = true
	}

	// Urutan iterasi bebas: kunci tabel di atas sudah menserialkan PUT yang bersamaan.
	for kode := range lama {
		if baru[kode] {
			continue
		}
		terpakai, err := komponenTerpakai(ctx, tx, kode)
		if err != nil {
			return nil, err
		}
		if terpakai {
			return nil, ErrKomponenTerpakai
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM komponen WHERE kode = $1`, kode); err != nil {
			if kodePg(err) == pgPelanggaranFK { // penugasan masuk di antara pengecekan dan hapus
				return nil, ErrKomponenTerpakai
			}
			return nil, err
		}
	}

	for _, k := range daftar {
		l, ada := lama[k.Kode]
		if !ada {
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO komponen (kode, nama, rubrik_id, bobot_komponen) VALUES ($1, $2, $3, $4)`,
				k.Kode, k.Nama, k.RubrikID, k.BobotKomponen); err != nil {
				return nil, err
			}
			continue
		}
		if l.rubrikID != k.RubrikID || l.bobot != k.BobotKomponen {
			terpakai, err := komponenTerpakai(ctx, tx, k.Kode)
			if err != nil {
				return nil, err
			}
			if terpakai {
				return nil, ErrKomponenTerpakai
			}
		}
		if l.rubrikID == k.RubrikID && l.nama == k.Nama && l.bobot == k.BobotKomponen {
			continue
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE komponen SET nama = $2, rubrik_id = $3, bobot_komponen = $4 WHERE kode = $1`,
			k.Kode, k.Nama, k.RubrikID, k.BobotKomponen); err != nil {
			return nil, err
		}
	}

	return bacaSemuaKomponen(ctx, tx)
}

// komponenTerpakai: ada penugasan atau baris hasil_komponen untuk komponen ini.
func komponenTerpakai(ctx context.Context, q Querier, kode string) (bool, error) {
	return adaBaris(ctx, q, `
		SELECT EXISTS (SELECT 1 FROM penugasan WHERE komponen = $1)
		    OR EXISTS (SELECT 1 FROM hasil_komponen WHERE komponen = $1)`, kode)
}

func bacaSemuaKomponen(ctx context.Context, q Querier) ([]KomponenItem, error) {
	rows, err := q.QueryContext(ctx, `
		SELECT k.kode, k.nama, k.rubrik_id, k.bobot_komponen, r.nama
		FROM komponen k
		JOIN rubrik r ON r.id = k.rubrik_id
		ORDER BY k.kode ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	daftar := make([]KomponenItem, 0)
	for rows.Next() {
		var k KomponenItem
		if err := rows.Scan(&k.Kode, &k.Nama, &k.RubrikID, &k.BobotKomponen, &k.RubrikNama); err != nil {
			return nil, err
		}
		daftar = append(daftar, k)
	}
	return daftar, rows.Err()
}
