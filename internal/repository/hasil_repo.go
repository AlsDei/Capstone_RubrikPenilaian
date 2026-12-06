package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/domain"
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

// SkorPenilai adalah skor satu penilai pada satu kriteria (hanya penilaian berstatus dikirim).
type SkorPenilai struct {
	Penilai     string `json:"penilai"`
	NamaPenilai string `json:"nama_penilai"`
	Peran       string `json:"peran"`
	Nilai       int    `json:"nilai"`
}

// KriteriaHasil adalah satu kriteria beserta skor tiap penilai yang sudah mengirim.
type KriteriaHasil struct {
	KriteriaID     int64         `json:"kriteria_id"`
	Nama           string        `json:"nama"`
	CPMK           int           `json:"cpmk"`
	Bobot          int           `json:"bobot"`
	NilaiGabungan  *string       `json:"nilai_gabungan"`
	Selisih        int           `json:"selisih"`
	PerluKalibrasi bool          `json:"perlu_kalibrasi"`
	Skor           []SkorPenilai `json:"skor"`
}

// PenilaiHasil adalah satu penugasan beserta status penilaiannya. NilaiTotal null bila belum dikirim.
type PenilaiHasil struct {
	PenugasanID     int64      `json:"penugasan_id"`
	Penilai         string     `json:"penilai"`
	NamaPenilai     string     `json:"nama_penilai"`
	Peran           string     `json:"peran"`
	StatusPenilaian string     `json:"status_penilaian"`
	NilaiTotal      *string    `json:"nilai_total"`
	DikirimPada     *time.Time `json:"dikirim_pada"`
}

// HasilDetail adalah HasilItem ditambah rincian per kriteria dan per penilai (skema HasilDetail).
type HasilDetail struct {
	HasilItem
	Kriteria []KriteriaHasil `json:"kriteria"`
	Penilai  []PenilaiHasil  `json:"penilai"`
}

type HasilRepo interface {
	// Daftar mengembalikan satu halaman hasil (urut kode_kelompok, komponen) dan jumlah total yang cocok.
	Daftar(ctx context.Context, f FilterHasil) ([]HasilItem, int, error)

	// Detail mengembalikan rincian satu kelompok x komponen. ErrTidakDitemukan bila tidak ada.
	Detail(ctx context.Context, kodeKelompok, komponen string) (*HasilDetail, error)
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

// Detail membaca semua bagian dalam satu transaksi read-only REPEATABLE READ,
// sehingga skor, status, dan nilai total berasal dari satu snapshot yang konsisten.
func (r *hasilRepo) Detail(ctx context.Context, kodeKelompok, komponen string) (*HasilDetail, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	item, err := ambilHasilItem(ctx, tx, kodeKelompok, komponen)
	if err != nil {
		return nil, err
	}
	kriteria, err := ambilKriteriaHasil(ctx, tx, komponen)
	if err != nil {
		return nil, err
	}
	penilai, err := ambilPenilaiHasil(ctx, tx, kodeKelompok, komponen)
	if err != nil {
		return nil, err
	}
	skorPerKriteria, err := ambilSkorTerkirim(ctx, tx, kodeKelompok, komponen)
	if err != nil {
		return nil, err
	}

	for i := range kriteria {
		k := &kriteria[i]
		k.Skor = skorPerKriteria[k.KriteriaID]
		if k.Skor == nil {
			k.Skor = []SkorPenilai{} // JSON harus [] bukan null
		}
		nilai := make([]int, len(k.Skor))
		for j, s := range k.Skor {
			nilai[j] = s.Nilai
		}
		if rata, ok := domain.RataRataKriteria(nilai); ok {
			v := domain.BulatDuaDesimal(rata)
			k.NilaiGabungan = &v
			k.Selisih, k.PerluKalibrasi = domain.SelisihKalibrasi(nilai)
		}
	}
	return &HasilDetail{HasilItem: *item, Kriteria: kriteria, Penilai: penilai}, nil
}

func ambilKriteriaHasil(ctx context.Context, tx *sql.Tx, komponen string) ([]KriteriaHasil, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT k.id, k.nama, k.cpmk, k.bobot
		FROM kriteria k
		JOIN komponen km ON km.rubrik_id = k.rubrik_id
		WHERE km.kode = $1
		ORDER BY k.id ASC`, komponen)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	daftar := make([]KriteriaHasil, 0)
	for rows.Next() {
		var k KriteriaHasil
		if err := rows.Scan(&k.KriteriaID, &k.Nama, &k.CPMK, &k.Bobot); err != nil {
			return nil, err
		}
		daftar = append(daftar, k)
	}
	return daftar, rows.Err()
}

func ambilPenilaiHasil(ctx context.Context, tx *sql.Tx, kodeKelompok, komponen string) ([]PenilaiHasil, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT p.id, p.penilai, u.nama, u.peran,
		       COALESCE(pn.status, 'belum_dinilai'), p.nilai_total::text, pn.dikirim_pada
		FROM penugasan p
		JOIN pengguna u ON u.identitas = p.penilai
		LEFT JOIN penilaian pn ON pn.penugasan_id = p.id
		WHERE p.kode_kelompok = $1 AND p.komponen = $2
		ORDER BY p.id ASC`, kodeKelompok, komponen)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	daftar := make([]PenilaiHasil, 0)
	for rows.Next() {
		var p PenilaiHasil
		var total sql.NullString
		var dikirim sql.NullTime
		if err := rows.Scan(&p.PenugasanID, &p.Penilai, &p.NamaPenilai, &p.Peran,
			&p.StatusPenilaian, &total, &dikirim); err != nil {
			return nil, err
		}
		if total.Valid {
			v := total.String
			p.NilaiTotal = &v
		}
		if dikirim.Valid {
			v := dikirim.Time
			p.DikirimPada = &v
		}
		daftar = append(daftar, p)
	}
	return daftar, rows.Err()
}

// ambilSkorTerkirim mengelompokkan skor penilaian berstatus dikirim per kriteria (draf tidak ikut).
func ambilSkorTerkirim(ctx context.Context, tx *sql.Tx, kodeKelompok, komponen string) (map[int64][]SkorPenilai, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT s.kriteria_id, p.penilai, u.nama, u.peran, s.nilai
		FROM skor s
		JOIN penilaian pn ON pn.id = s.penilaian_id AND pn.status = 'dikirim'
		JOIN penugasan p ON p.id = pn.penugasan_id
		JOIN pengguna u ON u.identitas = p.penilai
		WHERE p.kode_kelompok = $1 AND p.komponen = $2
		ORDER BY s.kriteria_id ASC, p.id ASC`, kodeKelompok, komponen)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	hasil := make(map[int64][]SkorPenilai)
	for rows.Next() {
		var kriteriaID int64
		var s SkorPenilai
		if err := rows.Scan(&kriteriaID, &s.Penilai, &s.NamaPenilai, &s.Peran, &s.Nilai); err != nil {
			return nil, err
		}
		hasil[kriteriaID] = append(hasil[kriteriaID], s)
	}
	return hasil, rows.Err()
}
