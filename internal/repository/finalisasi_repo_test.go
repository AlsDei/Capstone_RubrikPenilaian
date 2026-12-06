package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"testing"

	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/domain"
)

const komponenUji = "user-requirement" // dari 900_seed.sql: tiga kriteria, bobot berjumlah 100

// dataUji adalah satu kelompok uji lengkap dengan penilai dan penugasannya.
type dataUji struct {
	kode        string
	koordinator string
	penilai     []string
	penugasan   []int64
	kriteria    []int64 // id kriteria, urut id
	bobot       []int   // bobot kriteria, sejajar dengan kriteria
	harapan     string  // nilai gabungan yang benar untuk skor siapFinal
}

// nilaiHarapan adalah pembanding independen: sum(bobot x rata-rata) / 100 dengan big.Rat,
// dibulatkan sekali di akhir. skor[p][i] = skor penilai ke-p pada kriteria ke-i.
// Bobot dibaca dari database, sehingga tes tidak bergantung pada urutan id seed.
func (d *dataUji) nilaiHarapan(skor ...[]int) string {
	total := new(big.Rat)
	for i, b := range d.bobot {
		jumlah := 0
		for _, s := range skor {
			jumlah += s[i]
		}
		rata := big.NewRat(int64(jumlah), int64(len(skor)))
		total.Add(total, new(big.Rat).Mul(rata, big.NewRat(int64(b), 100)))
	}
	return total.FloatString(2)
}

// siapkanData membuat kelompok, koordinator, nPenilai penilai beserta penugasannya,
// dan baris hasil_komponen berstatus berjalan. Semua nama unik per tes.
func siapkanData(t *testing.T, db *sql.DB, nPenilai int) *dataUji {
	t.Helper()
	ctx := context.Background()
	kode := kodeUnik(t)
	d := &dataUji{kode: kode, koordinator: "KO-" + kode}

	mustExec := func(q string, args ...any) {
		t.Helper()
		if _, err := db.ExecContext(ctx, q, args...); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	mustExec(`INSERT INTO kelompok (kode_kelompok, nama) VALUES ($1, $2)`, kode, "Kelompok "+kode)
	mustExec(`INSERT INTO pengguna (identitas, nama, peran, password_hash) VALUES ($1, 'Koordinator Uji', 'koordinator', 'x')`, d.koordinator)
	mustExec(`INSERT INTO hasil_komponen (kode_kelompok, komponen) VALUES ($1, $2)`, kode, komponenUji)

	for i := 1; i <= nPenilai; i++ {
		p := fmt.Sprintf("P%d-%s", i, kode)
		mustExec(`INSERT INTO pengguna (identitas, nama, peran, password_hash) VALUES ($1, $1, 'dosen', 'x')`, p)
		var id int64
		if err := db.QueryRowContext(ctx,
			`INSERT INTO penugasan (penilai, kode_kelompok, komponen) VALUES ($1, $2, $3) RETURNING id`,
			p, kode, komponenUji).Scan(&id); err != nil {
			t.Fatal(err)
		}
		d.penilai = append(d.penilai, p)
		d.penugasan = append(d.penugasan, id)
	}

	rows, err := db.QueryContext(ctx, `
		SELECT k.id, k.bobot FROM kriteria k JOIN komponen km ON km.rubrik_id = k.rubrik_id
		WHERE km.kode = $1 ORDER BY k.id`, komponenUji)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var bobot int
		if err := rows.Scan(&id, &bobot); err != nil {
			t.Fatal(err)
		}
		d.kriteria = append(d.kriteria, id)
		d.bobot = append(d.bobot, bobot)
	}
	if len(d.kriteria) != 3 {
		t.Fatalf("seed 900 harus memberi 3 kriteria untuk %s, ditemukan %d", komponenUji, len(d.kriteria))
	}
	return d
}

// kirim mengirim penilaian penilai ke-idx (mulai 0) lewat KirimPenilaianTx milik Habibie.
func (d *dataUji) kirim(db *sql.DB, idx int, nilai ...int) error {
	skor := make([]SkorItem, len(nilai))
	for i, n := range nilai {
		skor[i] = SkorItem{KriteriaID: d.kriteria[i], Nilai: n}
	}
	_, err := NewPenilaianRepo(db).KirimPenilaianTx(context.Background(), d.penugasan[idx], d.penilai[idx], nil, skor)
	return err
}

func (d *dataUji) jumlahAudit(t *testing.T, db *sql.DB, aksi string) int {
	t.Helper()
	var n int
	if err := db.QueryRow(`SELECT count(*) FROM audit_log WHERE kode_kelompok = $1 AND aksi = $2`, d.kode, aksi).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func (d *dataUji) statusDB(t *testing.T, db *sql.DB) (status string, nilai sql.NullString) {
	t.Helper()
	err := db.QueryRow(`SELECT status, nilai_gabungan::text FROM hasil_komponen WHERE kode_kelompok = $1 AND komponen = $2`,
		d.kode, komponenUji).Scan(&status, &nilai)
	if err != nil {
		t.Fatal(err)
	}
	return
}

// siapFinal membuat dua penilai yang sudah mengirim; nilai yang benar ada di d.harapan.
func siapFinal(t *testing.T, db *sql.DB) *dataUji {
	t.Helper()
	d := siapkanData(t, db, 2)
	if err := d.kirim(db, 0, 80, 70, 90); err != nil {
		t.Fatal(err)
	}
	if err := d.kirim(db, 1, 90, 75, 80); err != nil {
		t.Fatal(err)
	}
	d.harapan = d.nilaiHarapan([]int{80, 70, 90}, []int{90, 75, 80})
	return d
}

func TestFinalisasiBerhasil(t *testing.T) {
	db := bukaDBTes(t)
	d := siapFinal(t, db)
	repo := NewFinalisasiRepo(db)

	h, err := repo.Finalisasi(context.Background(), d.koordinator, d.kode, komponenUji)
	if err != nil {
		t.Fatal(err)
	}
	if h.Status != "final" || h.NilaiGabungan == nil || *h.NilaiGabungan != d.harapan || h.PerluKalibrasi {
		t.Fatalf("hasil = %+v nilai=%v, want %s", h, h.NilaiGabungan, d.harapan)
	}
	if h.JumlahPenugasan != 2 || h.JumlahDikirim != 2 || h.NamaKomponen == "" || h.NamaKelompok == "" {
		t.Fatalf("hasil tidak lengkap: %+v", h)
	}

	status, nilai := d.statusDB(t, db)
	if status != "final" || nilai.String != d.harapan {
		t.Fatalf("db: status=%s nilai=%v, want %s", status, nilai, d.harapan)
	}
	if n := d.jumlahAudit(t, db, "FINALISASI"); n != 1 {
		t.Fatalf("baris audit FINALISASI = %d, want 1", n)
	}

	var aktor string
	var lama, baru []byte
	if err := db.QueryRow(`SELECT aktor, nilai_lama, nilai_baru FROM audit_log WHERE kode_kelompok = $1 AND aksi = 'FINALISASI'`,
		d.kode).Scan(&aktor, &lama, &baru); err != nil {
		t.Fatal(err)
	}
	var l, b map[string]any
	_ = json.Unmarshal(lama, &l)
	_ = json.Unmarshal(baru, &b)
	if aktor != d.koordinator || l["status"] != "berjalan" || b["status"] != "final" || b["nilai_gabungan"] != d.harapan {
		t.Fatalf("audit salah: aktor=%s lama=%v baru=%v", aktor, l, b)
	}

	// AC-5: setelah final, penilai tidak bisa mengubah skor
	if err := d.kirim(db, 0, 100, 100, 100); !errors.Is(err, ErrNilaiTerkunci) {
		t.Fatalf("kirim setelah final: err = %v, want ErrNilaiTerkunci", err)
	}
	if _, nilai := d.statusDB(t, db); nilai.String != d.harapan {
		t.Fatalf("nilai berubah setelah final: %v", nilai)
	}
}

func TestFinalisasiDitolak(t *testing.T) {
	db := bukaDBTes(t)
	ctx := context.Background()
	repo := NewFinalisasiRepo(db)

	t.Run("hanya satu penilai mengirim", func(t *testing.T) {
		d := siapkanData(t, db, 1)
		if err := d.kirim(db, 0, 80, 70, 90); err != nil {
			t.Fatal(err)
		}
		_, err := repo.Finalisasi(ctx, d.koordinator, d.kode, komponenUji)
		if !errors.Is(err, domain.ErrBelumLengkap) {
			t.Fatalf("err = %v, want ErrBelumLengkap", err)
		}
	})

	t.Run("ada penugasan belum dikirim", func(t *testing.T) {
		d := siapkanData(t, db, 3)
		_ = d.kirim(db, 0, 80, 70, 90)
		_ = d.kirim(db, 1, 90, 75, 80)
		_, err := repo.Finalisasi(ctx, d.koordinator, d.kode, komponenUji)
		if !errors.Is(err, domain.ErrBelumLengkap) {
			t.Fatalf("err = %v, want ErrBelumLengkap", err)
		}
	})

	t.Run("selisih lebih dari 20 poin", func(t *testing.T) {
		d := siapkanData(t, db, 2)
		_ = d.kirim(db, 0, 70, 70, 70)
		_ = d.kirim(db, 1, 91, 70, 70) // selisih 21 pada kriteria pertama
		_, err := repo.Finalisasi(ctx, d.koordinator, d.kode, komponenUji)
		if !errors.Is(err, domain.ErrPerluKalibrasi) {
			t.Fatalf("err = %v, want ErrPerluKalibrasi", err)
		}
		if status, _ := d.statusDB(t, db); status != "berjalan" {
			t.Fatalf("status = %s, want berjalan", status)
		}
		if n := d.jumlahAudit(t, db, "FINALISASI"); n != 0 {
			t.Fatalf("audit FINALISASI = %d, want 0", n)
		}
	})

	t.Run("selisih tepat 20 poin lolos", func(t *testing.T) {
		d := siapkanData(t, db, 2)
		_ = d.kirim(db, 0, 70, 70, 70)
		_ = d.kirim(db, 1, 90, 70, 70)
		h, err := repo.Finalisasi(ctx, d.koordinator, d.kode, komponenUji)
		if err != nil {
			t.Fatal(err)
		}
		if want := d.nilaiHarapan([]int{70, 70, 70}, []int{90, 70, 70}); *h.NilaiGabungan != want {
			t.Fatalf("nilai = %s, want %s", *h.NilaiGabungan, want)
		}
	})

	t.Run("sudah final", func(t *testing.T) {
		d := siapFinal(t, db)
		if _, err := repo.Finalisasi(ctx, d.koordinator, d.kode, komponenUji); err != nil {
			t.Fatal(err)
		}
		_, err := repo.Finalisasi(ctx, d.koordinator, d.kode, komponenUji)
		if !errors.Is(err, domain.ErrStatusTidakValid) {
			t.Fatalf("err = %v, want ErrStatusTidakValid", err)
		}
		if n := d.jumlahAudit(t, db, "FINALISASI"); n != 1 {
			t.Fatalf("audit FINALISASI = %d, want 1", n)
		}
	})

	t.Run("kelompok atau komponen tidak ada", func(t *testing.T) {
		d := siapFinal(t, db)
		if _, err := repo.Finalisasi(ctx, d.koordinator, "tidak-ada", komponenUji); !errors.Is(err, ErrTidakDitemukan) {
			t.Fatalf("err = %v, want ErrTidakDitemukan", err)
		}
		if _, err := repo.Finalisasi(ctx, d.koordinator, d.kode, "komponen-tidak-ada"); !errors.Is(err, ErrTidakDitemukan) {
			t.Fatalf("err = %v, want ErrTidakDitemukan", err)
		}
	})
}

func TestBukaKembaliDanRilis(t *testing.T) {
	db := bukaDBTes(t)
	ctx := context.Background()
	repo := NewFinalisasiRepo(db)

	t.Run("buka kembali dari final", func(t *testing.T) {
		d := siapFinal(t, db)
		if _, err := repo.Finalisasi(ctx, d.koordinator, d.kode, komponenUji); err != nil {
			t.Fatal(err)
		}
		h, err := repo.BukaKembali(ctx, d.koordinator, d.kode, komponenUji, "koreksi skor kriteria pertama")
		if err != nil || h.Status != "berjalan" {
			t.Fatalf("h=%+v err=%v", h, err)
		}
		var alasan string
		if err := db.QueryRow(`SELECT alasan FROM audit_log WHERE kode_kelompok = $1 AND aksi = 'BUKA_KEMBALI'`, d.kode).Scan(&alasan); err != nil {
			t.Fatal(err)
		}
		if alasan != "koreksi skor kriteria pertama" {
			t.Fatalf("alasan = %q", alasan)
		}
		// penilai boleh mengirim ulang, lalu finalisasi memakai skor yang baru
		if err := d.kirim(db, 0, 90, 75, 80); err != nil {
			t.Fatalf("kirim setelah dibuka kembali: %v", err)
		}
		h, err = repo.Finalisasi(ctx, d.koordinator, d.kode, komponenUji)
		if err != nil {
			t.Fatal(err)
		}
		if want := d.nilaiHarapan([]int{90, 75, 80}, []int{90, 75, 80}); *h.NilaiGabungan != want {
			t.Fatalf("nilai setelah revisi = %s, want %s", *h.NilaiGabungan, want)
		}
		if n := d.jumlahAudit(t, db, "FINALISASI"); n != 2 {
			t.Fatalf("audit FINALISASI = %d, want 2", n)
		}
	})

	t.Run("buka kembali dari berjalan ditolak", func(t *testing.T) {
		d := siapFinal(t, db)
		_, err := repo.BukaKembali(ctx, d.koordinator, d.kode, komponenUji, "alasan yang cukup panjang")
		if !errors.Is(err, domain.ErrStatusTidakValid) {
			t.Fatalf("err = %v, want ErrStatusTidakValid", err)
		}
	})

	t.Run("rilis dari final", func(t *testing.T) {
		d := siapFinal(t, db)
		_, _ = repo.Finalisasi(ctx, d.koordinator, d.kode, komponenUji)
		h, err := repo.Rilis(ctx, d.koordinator, d.kode, komponenUji)
		if err != nil || h.Status != "dirilis" || *h.NilaiGabungan != d.harapan {
			t.Fatalf("h=%+v err=%v", h, err)
		}
		if n := d.jumlahAudit(t, db, "RILIS"); n != 1 {
			t.Fatalf("audit RILIS = %d, want 1", n)
		}
		// sudah dirilis: tidak bisa dirilis lagi dan tidak bisa dibuka kembali
		if _, err := repo.Rilis(ctx, d.koordinator, d.kode, komponenUji); !errors.Is(err, domain.ErrStatusTidakValid) {
			t.Fatalf("rilis ulang: err = %v", err)
		}
		if _, err := repo.BukaKembali(ctx, d.koordinator, d.kode, komponenUji, "alasan yang cukup panjang"); !errors.Is(err, domain.ErrStatusTidakValid) {
			t.Fatalf("buka kembali setelah rilis: err = %v", err)
		}
		if status, _ := d.statusDB(t, db); status != "dirilis" {
			t.Fatalf("status = %s, want dirilis", status)
		}
	})

	t.Run("rilis sebelum final ditolak", func(t *testing.T) {
		d := siapFinal(t, db)
		if _, err := repo.Rilis(ctx, d.koordinator, d.kode, komponenUji); !errors.Is(err, domain.ErrBelumFinal) {
			t.Fatalf("err = %v, want ErrBelumFinal", err)
		}
		if n := d.jumlahAudit(t, db, "RILIS"); n != 0 {
			t.Fatalf("audit RILIS = %d, want 0", n)
		}
	})
}

func TestFinalisasiMenghitungUlangNilaiTotal(t *testing.T) {
	db := bukaDBTes(t)
	d := siapFinal(t, db)

	// Simulasikan nilai_total basi; finalisasi harus menghitung ulang (E4 langkah 5-6, AC-10).
	if _, err := db.Exec(`UPDATE penugasan SET nilai_total = 0 WHERE kode_kelompok = $1`, d.kode); err != nil {
		t.Fatal(err)
	}
	if _, err := NewFinalisasiRepo(db).Finalisasi(context.Background(), d.koordinator, d.kode, komponenUji); err != nil {
		t.Fatal(err)
	}
	for i, skor := range [][]int{{80, 70, 90}, {90, 75, 80}} {
		var total sql.NullString
		if err := db.QueryRow(`SELECT nilai_total::text FROM penugasan WHERE id = $1`, d.penugasan[i]).Scan(&total); err != nil {
			t.Fatal(err)
		}
		if want := d.nilaiHarapan(skor); total.String != want {
			t.Fatalf("nilai_total penilai %d = %v, want %s", i+1, total, want)
		}
	}
}
