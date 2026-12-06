package repository

import (
	"context"
	"database/sql"
)

type KomponenMaster struct {
	Kode          string
	BobotKomponen int
}

type KelompokMaster struct {
	KodeKelompok string
	NamaKelompok string
}

type MahasiswaKelompok struct {
	KodeKelompok  string
	NamaKelompok  string
	NRP           string
	NamaMahasiswa string
}

type HasilKomponenRow struct {
	KodeKelompok  string
	Komponen      string
	Status        string
	NilaiGabungan sql.NullString
}

type RekapRepo interface {
	AmbilSemuaKomponen(ctx context.Context) ([]KomponenMaster, error)
	AmbilSemuaKelompok(ctx context.Context) ([]KelompokMaster, error)
	AmbilSemuaMahasiswa(ctx context.Context) ([]MahasiswaKelompok, error)
	AmbilSemuaHasilKomponen(ctx context.Context) ([]HasilKomponenRow, error)
}

type rekapRepo struct {
	db *sql.DB
}

func NewRekapRepo(db *sql.DB) RekapRepo {
	return &rekapRepo{db: db}
}

func (r *rekapRepo) AmbilSemuaKomponen(ctx context.Context) ([]KomponenMaster, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT kode, bobot_komponen FROM komponen ORDER BY kode ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []KomponenMaster
	for rows.Next() {
		var k KomponenMaster
		if err := rows.Scan(&k.Kode, &k.BobotKomponen); err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, rows.Err()
}

func (r *rekapRepo) AmbilSemuaKelompok(ctx context.Context) ([]KelompokMaster, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT kode_kelompok, nama FROM kelompok ORDER BY kode_kelompok ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []KelompokMaster
	for rows.Next() {
		var k KelompokMaster
		if err := rows.Scan(&k.KodeKelompok, &k.NamaKelompok); err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, rows.Err()
}

func (r *rekapRepo) AmbilSemuaMahasiswa(ctx context.Context) ([]MahasiswaKelompok, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT k.kode_kelompok, k.nama, p.identitas, p.nama
		FROM anggota_kelompok ak
		JOIN kelompok k ON k.kode_kelompok = ak.kode_kelompok
		JOIN pengguna p ON p.identitas = ak.nrp
		ORDER BY k.kode_kelompok ASC, p.identitas ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []MahasiswaKelompok
	for rows.Next() {
		var m MahasiswaKelompok
		if err := rows.Scan(&m.KodeKelompok, &m.NamaKelompok, &m.NRP, &m.NamaMahasiswa); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (r *rekapRepo) AmbilSemuaHasilKomponen(ctx context.Context) ([]HasilKomponenRow, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT kode_kelompok, komponen, status, nilai_gabungan::text
		FROM hasil_komponen`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []HasilKomponenRow
	for rows.Next() {
		var h HasilKomponenRow
		if err := rows.Scan(&h.KodeKelompok, &h.Komponen, &h.Status, &h.NilaiGabungan); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}
