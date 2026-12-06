// Paket demo mengisi data penilaian contoh untuk demo (subperintah "seed-demo").
//
// Semua langkah memakai repository yang sama dengan API (penugasan, kirim penilaian, finalisasi,
// rilis), jadi nilai_total, nilai_gabungan, dan jejak audit nyata, bukan hasil tulis langsung ke tabel.
// Data ini TIDAK boleh ada di db/migrations karena folder itu juga dipasang ke database tes.
package demo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/repository"
)

// Opsi menentukan siapa yang dinilai dan siapa penilainya.
type Opsi struct {
	Aktor    string   // koordinator pelaku penugasan, finalisasi, dan rilis (harus ada di pengguna)
	Kelompok []string // kode kelompok yang dinilai
	Komponen []string // kode komponen yang diisi; kosong berarti semua komponen yang ada
	Dosen    []string // penilai pertama tiap kelompok (bergilir menurut urutan kelompok)
	Mitra    []string // penilai kedua tiap kelompok (bergilir)
	Rilis    int      // banyak kelompok pertama yang semua komponennya juga dirilis (untuk demo mahasiswa)
}

// Laporan merangkum satu kali jalan.
type Laporan struct {
	Difinalisasi int // pasangan kelompok x komponen yang diisi lalu difinalisasi sekarang
	Dilewati     int // pasangan yang sudah final atau dirilis sebelumnya
	Dirilis      int // pasangan yang dirilis sekarang
}

// IsiDemo menyiapkan, per kelompok x komponen: dua penugasan (satu dosen, satu mitra), dua penilaian
// terkirim, lalu finalisasi. Aman dijalankan ulang: pasangan yang sudah final atau dirilis dilewati.
func IsiDemo(ctx context.Context, db *sql.DB, o Opsi) (Laporan, error) {
	var lap Laporan
	if o.Aktor == "" || len(o.Dosen) == 0 || len(o.Mitra) == 0 {
		return lap, errors.New("aktor, dosen, dan mitra wajib diisi")
	}

	komponen, err := daftarKomponen(ctx, db, o.Komponen)
	if err != nil {
		return lap, err
	}
	if len(komponen) == 0 {
		return lap, errors.New("belum ada komponen; jalankan migrasi lebih dulu")
	}

	pen := repository.NewPenugasanRepo(db)
	nilai := repository.NewPenilaianRepo(db)
	fin := repository.NewFinalisasiRepo(db)

	for g, kel := range o.Kelompok {
		penilai := []string{o.Dosen[g%len(o.Dosen)], o.Mitra[g%len(o.Mitra)]}
		for c, k := range komponen {
			status, err := statusHasil(ctx, db, kel, k.kode)
			if err != nil {
				return lap, err
			}
			switch status {
			case "final", "dirilis":
				lap.Dilewati++
			case "berjalan":
				if err := isiSatu(ctx, db, pen, nilai, fin, o.Aktor, kel, k, penilai, g, c); err != nil {
					return lap, fmt.Errorf("%s x %s: %w", kel, k.kode, err)
				}
				lap.Difinalisasi++
			}
			if g < o.Rilis {
				if st, err := statusHasil(ctx, db, kel, k.kode); err != nil {
					return lap, err
				} else if st == "final" {
					if _, err := fin.Rilis(ctx, o.Aktor, kel, k.kode); err != nil {
						return lap, fmt.Errorf("rilis %s x %s: %w", kel, k.kode, err)
					}
					lap.Dirilis++
				}
			}
		}
	}
	return lap, nil
}

type infoKomponen struct {
	kode     string
	kriteria []int64
}

func daftarKomponen(ctx context.Context, db *sql.DB, hanya []string) ([]infoKomponen, error) {
	if hanya == nil {
		hanya = []string{} // nil dikirim sebagai NULL dan membuat filter tidak cocok apa pun
	}
	rows, err := db.QueryContext(ctx, `SELECT kode FROM komponen
		WHERE cardinality($1::text[]) = 0 OR kode = ANY($1::text[]) ORDER BY kode`, hanya)
	if err != nil {
		return nil, err
	}
	var hasil []infoKomponen
	for rows.Next() {
		var k infoKomponen
		if err := rows.Scan(&k.kode); err != nil {
			rows.Close()
			return nil, err
		}
		hasil = append(hasil, k)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range hasil {
		kr, err := db.QueryContext(ctx, `
			SELECT k.id FROM kriteria k JOIN komponen km ON km.rubrik_id = k.rubrik_id
			WHERE km.kode = $1 ORDER BY k.id`, hasil[i].kode)
		if err != nil {
			return nil, err
		}
		for kr.Next() {
			var id int64
			if err := kr.Scan(&id); err != nil {
				kr.Close()
				return nil, err
			}
			hasil[i].kriteria = append(hasil[i].kriteria, id)
		}
		kr.Close()
		if err := kr.Err(); err != nil {
			return nil, err
		}
	}
	return hasil, nil
}

func statusHasil(ctx context.Context, db *sql.DB, kelompok, komponen string) (string, error) {
	var status string
	err := db.QueryRowContext(ctx,
		`SELECT status FROM hasil_komponen WHERE kode_kelompok = $1 AND komponen = $2`, kelompok, komponen).Scan(&status)
	if errors.Is(err, sql.ErrNoRows) {
		return "berjalan", nil
	}
	return status, err
}

func isiSatu(ctx context.Context, db *sql.DB, pen repository.PenugasanRepo, nilai repository.PenilaianRepo, fin repository.FinalisasiRepo,
	aktor, kel string, k infoKomponen, penilai []string, g, c int) error {
	for p, id := range penilai {
		_, err := pen.Tambah(ctx, aktor, repository.PenugasanBaru{Penilai: id, KodeKelompok: kel, Komponen: k.kode})
		if err != nil && !errors.Is(err, repository.ErrPenugasanDuplikat) {
			return fmt.Errorf("penugasan %s: %w", id, err)
		}

		var penugasanID int64
		var terkirim bool
		if err := db.QueryRowContext(ctx, `
			SELECT p.id, EXISTS (SELECT 1 FROM penilaian pn WHERE pn.penugasan_id = p.id AND pn.status = 'dikirim')
			FROM penugasan p WHERE p.penilai = $1 AND p.kode_kelompok = $2 AND p.komponen = $3`,
			id, kel, k.kode).Scan(&penugasanID, &terkirim); err != nil {
			return err
		}
		if terkirim {
			continue
		}
		skor := make([]repository.SkorItem, len(k.kriteria))
		for i, kid := range k.kriteria {
			skor[i] = repository.SkorItem{KriteriaID: kid, Nilai: SkorDemo(g, c, i, p)}
		}
		catatan := fmt.Sprintf("Catatan demo penilai %d untuk %s.", p+1, k.kode)
		if _, err := nilai.KirimPenilaianTx(ctx, penugasanID, id, &catatan, skor); err != nil {
			return fmt.Errorf("kirim penilaian %s: %w", id, err)
		}
	}
	if _, err := fin.Finalisasi(ctx, aktor, kel, k.kode); err != nil {
		return fmt.Errorf("finalisasi: %w", err)
	}
	return nil
}

// SkorDemo menghasilkan skor deterministik 68..91 untuk kelompok ke-g, komponen ke-c, kriteria ke-i,
// penilai ke-p (0 atau 1). Penilai kedua hanya bergeser -2..+2 dari penilai pertama, jadi selisih
// tidak pernah mendekati batas kalibrasi (> 20) dan finalisasi tidak tertahan.
func SkorDemo(g, c, i, p int) int {
	dasar := 70 + (g*7+c*3+i*5)%20 // 70..89
	if p == 0 {
		return dasar
	}
	return dasar + (g+i+c)%5 - 2
}
