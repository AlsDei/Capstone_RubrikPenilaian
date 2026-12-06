package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/domain"
)

// NilaiKriteria adalah rata-rata skor satu kriteria dari semua penilai yang sudah mengirim.
// Sengaja tanpa id kriteria, penilai, maupun skor per penilai (AC-6).
type NilaiKriteria struct {
	Nama          string `json:"nama"`
	CPMK          int    `json:"cpmk"`
	Bobot         int    `json:"bobot"`
	NilaiGabungan string `json:"nilai_gabungan"`
}

// NilaiKomponen adalah satu komponen berstatus dirilis (skema NilaiKelompok.komponen di openapi.yaml).
// Catatan dikumpulkan tanpa keterangan penilai dan diurutkan menurut isinya.
type NilaiKomponen struct {
	Kode          string          `json:"kode"`
	Nama          string          `json:"nama"`
	BobotKomponen int             `json:"bobot_komponen"`
	NilaiGabungan string          `json:"nilai_gabungan"`
	Kriteria      []NilaiKriteria `json:"kriteria"`
	Catatan       []string        `json:"catatan"`
}

// NilaiKelompok adalah nilai agregat satu kelompok yang boleh dilihat mahasiswa (AC-6, AC-7).
type NilaiKelompok struct {
	KodeKelompok string          `json:"kode_kelompok"`
	NamaKelompok string          `json:"nama_kelompok"`
	Komponen     []NilaiKomponen `json:"komponen"`
}

type NilaiKelompokRepo interface {
	// KelompokMahasiswa mengembalikan kode kelompok milik mahasiswa. ErrTidakDitemukan bila belum punya kelompok.
	KelompokMahasiswa(ctx context.Context, nrp string) (string, error)

	// Ambil mengembalikan nilai kelompok, hanya komponen berstatus dirilis.
	// ErrTidakDitemukan bila kelompoknya tidak ada.
	Ambil(ctx context.Context, kodeKelompok string) (*NilaiKelompok, error)
}

type nilaiKelompokRepo struct {
	db *sql.DB
}

func NewNilaiKelompokRepo(db *sql.DB) NilaiKelompokRepo {
	return &nilaiKelompokRepo{db: db}
}

func (r *nilaiKelompokRepo) KelompokMahasiswa(ctx context.Context, nrp string) (string, error) {
	var kode string
	err := r.db.QueryRowContext(ctx,
		`SELECT kode_kelompok FROM anggota_kelompok WHERE nrp = $1`, nrp).Scan(&kode)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrTidakDitemukan
	}
	return kode, err
}

// Ambil membaca semua bagian dalam satu transaksi read-only REPEATABLE READ
// agar status, nilai, skor, dan catatan berasal dari satu snapshot (dirilis tidak setengah berubah).
func (r *nilaiKelompokRepo) Ambil(ctx context.Context, kodeKelompok string) (*NilaiKelompok, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	n := &NilaiKelompok{KodeKelompok: kodeKelompok, Komponen: []NilaiKomponen{}}
	err = tx.QueryRowContext(ctx,
		`SELECT nama FROM kelompok WHERE kode_kelompok = $1`, kodeKelompok).Scan(&n.NamaKelompok)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrTidakDitemukan
	}
	if err != nil {
		return nil, err
	}

	rows, err := tx.QueryContext(ctx, `
		SELECT km.kode, km.nama, km.bobot_komponen, hk.nilai_gabungan::text
		FROM hasil_komponen hk
		JOIN komponen km ON km.kode = hk.komponen
		WHERE hk.kode_kelompok = $1 AND hk.status = 'dirilis'
		ORDER BY km.kode ASC`, kodeKelompok)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		k := NilaiKomponen{Kriteria: []NilaiKriteria{}, Catatan: []string{}}
		if err := rows.Scan(&k.Kode, &k.Nama, &k.BobotKomponen, &k.NilaiGabungan); err != nil {
			rows.Close()
			return nil, err
		}
		n.Komponen = append(n.Komponen, k)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for i := range n.Komponen {
		k := &n.Komponen[i]
		if k.Kriteria, err = nilaiKriteriaDirilis(ctx, tx, kodeKelompok, k.Kode); err != nil {
			return nil, err
		}
		if k.Catatan, err = catatanTerkirim(ctx, tx, kodeKelompok, k.Kode); err != nil {
			return nil, err
		}
	}
	return n, nil
}

// nilaiKriteriaDirilis menghitung rata-rata per kriteria dari penilaian berstatus dikirim.
// Kueri skor tidak mengambil identitas penilai sama sekali.
func nilaiKriteriaDirilis(ctx context.Context, tx *sql.Tx, kodeKelompok, komponen string) ([]NilaiKriteria, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT k.id, k.nama, k.cpmk, k.bobot
		FROM kriteria k
		JOIN komponen km ON km.rubrik_id = k.rubrik_id
		WHERE km.kode = $1
		ORDER BY k.id ASC`, komponen)
	if err != nil {
		return nil, err
	}
	type baris struct {
		id int64
		NilaiKriteria
	}
	var daftar []baris
	for rows.Next() {
		var b baris
		if err := rows.Scan(&b.id, &b.Nama, &b.CPMK, &b.Bobot); err != nil {
			rows.Close()
			return nil, err
		}
		daftar = append(daftar, b)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	skorRows, err := tx.QueryContext(ctx, `
		SELECT s.kriteria_id, s.nilai
		FROM skor s
		JOIN penilaian pn ON pn.id = s.penilaian_id AND pn.status = 'dikirim'
		JOIN penugasan p ON p.id = pn.penugasan_id
		WHERE p.kode_kelompok = $1 AND p.komponen = $2`, kodeKelompok, komponen)
	if err != nil {
		return nil, err
	}
	defer skorRows.Close()
	skor := map[int64][]int{}
	for skorRows.Next() {
		var id int64
		var nilai int
		if err := skorRows.Scan(&id, &nilai); err != nil {
			return nil, err
		}
		skor[id] = append(skor[id], nilai)
	}
	if err := skorRows.Err(); err != nil {
		return nil, err
	}

	hasil := make([]NilaiKriteria, 0, len(daftar))
	for _, b := range daftar {
		rata, ok := domain.RataRataKriteria(skor[b.id])
		if !ok {
			continue // tidak ada skor terkirim; tidak ada nilai yang bisa ditampilkan
		}
		b.NilaiGabungan = domain.BulatDuaDesimal(rata)
		hasil = append(hasil, b.NilaiKriteria)
	}
	return hasil, nil
}

// catatanTerkirim mengumpulkan catatan tak kosong dari penilaian yang sudah dikirim.
// Urutan menurut isi catatan (bukan penilai) supaya urutan tidak membocorkan siapa penulisnya.
func catatanTerkirim(ctx context.Context, tx *sql.Tx, kodeKelompok, komponen string) ([]string, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT btrim(pn.catatan)
		FROM penilaian pn
		JOIN penugasan p ON p.id = pn.penugasan_id
		WHERE p.kode_kelompok = $1 AND p.komponen = $2
		  AND pn.status = 'dikirim' AND btrim(pn.catatan) <> ''
		ORDER BY btrim(pn.catatan) ASC`, kodeKelompok, komponen)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	catatan := []string{}
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			return nil, err
		}
		catatan = append(catatan, c)
	}
	return catatan, rows.Err()
}
