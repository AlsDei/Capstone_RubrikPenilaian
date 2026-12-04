package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// Daftar error
var (
	ErrTidakDitemukan     = errors.New("data tidak ditemukan")
	ErrBukanMilik         = errors.New("penugasan bukan milik penilai ini")
	ErrNilaiTerkunci      = errors.New("nilai komponen sudah final atau dirilis")
	ErrSedangDiproses     = errors.New("komponen sedang diproses transaksi lain")
	ErrKriteriaTidakCocok = errors.New("kriteria bukan milik rubrik komponen ini")
	ErrSkorBelumLengkap   = errors.New("semua kriteria wajib diisi sebelum mengirim")
)

type TugasItem struct {
	PenugasanID     int64   `json:"penugasan_id"`
	KodeKelompok    string  `json:"kode_kelompok"`
	NamaKelompok    string  `json:"nama_kelompok"`
	Komponen        string  `json:"komponen"`
	NamaKomponen    string  `json:"nama_komponen"`
	StatusPenilaian string  `json:"status_penilaian"`
	StatusKomponen  string  `json:"status_komponen"`
	NilaiTotal      *string `json:"nilai_total"`
}

type SkorItem struct {
	KriteriaID int64 `json:"kriteria_id"`
	Nilai      int   `json:"nilai"`
}

type KriteriaDetail struct {
	ID        int64  `json:"id"`
	Nama      string `json:"nama"`
	Bobot     int    `json:"bobot"`
	CPMK      int    `json:"cpmk"`
	Deskripsi string `json:"deskripsi"`
}

type RubrikDetail struct {
	ID         int64            `json:"id"`
	Kode       string           `json:"kode"`
	Versi      int              `json:"versi"`
	Nama       string           `json:"nama"`
	Terkunci   bool             `json:"terkunci"`
	DibuatPada time.Time        `json:"dibuat_pada"`
	Kriteria   []KriteriaDetail `json:"kriteria"`
}

type PenilaianDetail struct {
	PenugasanID    int64        `json:"penugasan_id"`
	Penilai        string       `json:"-"`
	KodeKelompok   string       `json:"kode_kelompok"`
	Komponen       string       `json:"komponen"`
	Status         string       `json:"status"`
	StatusKomponen string       `json:"status_komponen"`
	NilaiTotal     *string      `json:"nilai_total"`
	Rubrik         RubrikDetail `json:"rubrik"`
	Skor           []SkorItem   `json:"skor"`
	Catatan        string       `json:"catatan"`
	DikirimPada    *time.Time   `json:"dikirim_pada"`
	DiubahPada     *time.Time   `json:"diubah_pada"`
}

type PenilaianRepo interface {
	ListTugasByPenilai(ctx context.Context, penilai string, limit, offset int) ([]TugasItem, int, error)
	GetPenilaianDetail(ctx context.Context, penugasanID int64) (*PenilaianDetail, error)
	SimpanDrafTx(ctx context.Context, penugasanID int64, aktor, catatan string, skor []SkorItem) (*PenilaianDetail, error)
	KirimPenilaianTx(ctx context.Context, penugasanID int64, aktor string, catatan *string, skor []SkorItem) (*PenilaianDetail, error)
}

type penilaianRepo struct {
	db *sql.DB
}

func NewPenilaianRepo(db *sql.DB) PenilaianRepo {
	return &penilaianRepo{db: db}
}

func (r *penilaianRepo) ListTugasByPenilai(ctx context.Context, penilai string, limit, offset int) ([]TugasItem, int, error) {
	var total int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM penugasan WHERE penilai = $1`, penilai).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT p.id, p.kode_kelompok, k.nama, p.komponen, km.nama,
		       COALESCE(pn.status, 'belum_dinilai'),
		       COALESCE(hk.status, 'berjalan'),
		       p.nilai_total::text
		FROM penugasan p
		JOIN kelompok k ON k.kode_kelompok = p.kode_kelompok
		JOIN komponen km ON km.kode = p.komponen
		LEFT JOIN hasil_komponen hk ON hk.kode_kelompok = p.kode_kelompok AND hk.komponen = p.komponen
		LEFT JOIN penilaian pn ON pn.penugasan_id = p.id
		WHERE p.penilai = $1
		ORDER BY p.id ASC
		LIMIT $2 OFFSET $3`, penilai, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	daftar := make([]TugasItem, 0)
	for rows.Next() {
		var t TugasItem
		var nilaiTotal sql.NullString
		if err := rows.Scan(
			&t.PenugasanID, &t.KodeKelompok, &t.NamaKelompok,
			&t.Komponen, &t.NamaKomponen, &t.StatusPenilaian, &t.StatusKomponen,
			&nilaiTotal,
		); err != nil {
			return nil, 0, err
		}
		t.NilaiTotal = ptrString(nilaiTotal)
		daftar = append(daftar, t)
	}
	return daftar, total, rows.Err()
}

func (r *penilaianRepo) GetPenilaianDetail(ctx context.Context, penugasanID int64) (*PenilaianDetail, error) {
	return getPenilaianDetail(ctx, r.db, penugasanID)
}

func getPenilaianDetail(ctx context.Context, q Querier, penugasanID int64) (*PenilaianDetail, error) {
	var d PenilaianDetail
	var pnID sql.NullInt64
	var catatan, statusPN, nilaiTotal sql.NullString
	var dikirimPada, diubahPada sql.NullTime

	err := q.QueryRowContext(ctx, `
		SELECT p.id, p.penilai, p.kode_kelompok, p.komponen,
		       COALESCE(hk.status, 'berjalan'),
		       p.nilai_total::text,
		       r.id, r.kode, r.versi, r.nama, r.terkunci, r.dibuat_pada,
		       pn.id, pn.catatan, pn.status, pn.dikirim_pada, pn.diubah_pada
		FROM penugasan p
		JOIN komponen km ON km.kode = p.komponen
		JOIN rubrik r ON r.id = km.rubrik_id
		LEFT JOIN hasil_komponen hk ON hk.kode_kelompok = p.kode_kelompok AND hk.komponen = p.komponen
		LEFT JOIN penilaian pn ON pn.penugasan_id = p.id
		WHERE p.id = $1`, penugasanID).Scan(
		&d.PenugasanID, &d.Penilai, &d.KodeKelompok, &d.Komponen,
		&d.StatusKomponen,
		&nilaiTotal,
		&d.Rubrik.ID, &d.Rubrik.Kode, &d.Rubrik.Versi, &d.Rubrik.Nama, &d.Rubrik.Terkunci, &d.Rubrik.DibuatPada,
		&pnID, &catatan, &statusPN, &dikirimPada, &diubahPada,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	d.NilaiTotal = ptrString(nilaiTotal)

	if statusPN.Valid {
		d.Status = statusPN.String
	} else {
		d.Status = "belum_dinilai"
	}
	if catatan.Valid {
		d.Catatan = catatan.String
	}
	if dikirimPada.Valid {
		t := dikirimPada.Time
		d.DikirimPada = &t
	}
	if diubahPada.Valid {
		t := diubahPada.Time
		d.DiubahPada = &t
	}

	// Ambil daftar kriteria milik rubrik
	rowsK, err := q.QueryContext(ctx, `
		SELECT id, nama, bobot, cpmk, deskripsi
		FROM kriteria WHERE rubrik_id = $1 ORDER BY id ASC`, d.Rubrik.ID)
	if err != nil {
		return nil, err
	}
	defer rowsK.Close()
	d.Rubrik.Kriteria = make([]KriteriaDetail, 0)
	for rowsK.Next() {
		var k KriteriaDetail
		if err := rowsK.Scan(&k.ID, &k.Nama, &k.Bobot, &k.CPMK, &k.Deskripsi); err != nil {
			return nil, err
		}
		d.Rubrik.Kriteria = append(d.Rubrik.Kriteria, k)
	}
	if err := rowsK.Err(); err != nil {
		return nil, err
	}

	// Ambil daftar skor jika baris penilaian sudah pernah dibuat
	d.Skor = make([]SkorItem, 0)
	if pnID.Valid {
		rowsS, err := q.QueryContext(ctx, `
			SELECT kriteria_id, nilai FROM skor WHERE penilaian_id = $1 ORDER BY kriteria_id ASC`, pnID.Int64)
		if err != nil {
			return nil, err
		}
		defer rowsS.Close()
		for rowsS.Next() {
			var s SkorItem
			if err := rowsS.Scan(&s.KriteriaID, &s.Nilai); err != nil {
				return nil, err
			}
			d.Skor = append(d.Skor, s)
		}
		if err := rowsS.Err(); err != nil {
			return nil, err
		}
	}

	return &d, nil
}
