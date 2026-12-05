package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/domain"
)

// Memakai bukaDBTes, kodeUnik, komponenUji, siapkanData, siapFinal dari tes lain di paket ini.

type dataTambah struct {
	kode        string
	koordinator string
	penilai     []string
}

// siapkanTanpaPenugasan membuat kelompok, koordinator, dan nPenilai dosen,
// tanpa penugasan dan tanpa baris hasil_komponen.
func siapkanTanpaPenugasan(t *testing.T, db *sql.DB, nPenilai int) *dataTambah {
	t.Helper()
	ctx := context.Background()
	kode := kodeUnik(t)
	d := &dataTambah{kode: kode, koordinator: "KO-" + kode}

	mustExec := func(q string, args ...any) {
		t.Helper()
		if _, err := db.ExecContext(ctx, q, args...); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	mustExec(`INSERT INTO kelompok (kode_kelompok, nama) VALUES ($1, $2)`, kode, "Kelompok "+kode)
	mustExec(`INSERT INTO pengguna (identitas, nama, peran, password_hash) VALUES ($1, 'Koordinator Uji', 'koordinator', 'x')`, d.koordinator)
	for i := 1; i <= nPenilai; i++ {
		p := fmt.Sprintf("P%d-%s", i, kode)
		mustExec(`INSERT INTO pengguna (identitas, nama, peran, password_hash) VALUES ($1, $1, 'dosen', 'x')`, p)
		d.penilai = append(d.penilai, p)
	}
	return d
}

func (d *dataTambah) baru(i int) PenugasanBaru {
	return PenugasanBaru{Penilai: d.penilai[i], KodeKelompok: d.kode, Komponen: komponenUji}
}

func hitungBaris(t *testing.T, db *sql.DB, query string, args ...any) int {
	t.Helper()
	var n int
	if err := db.QueryRow(query, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func jumlahPenugasan(t *testing.T, db *sql.DB, kode string) int {
	return hitungBaris(t, db, `SELECT count(*) FROM penugasan WHERE kode_kelompok = $1 AND komponen = $2`, kode, komponenUji)
}

func jumlahAuditAksi(t *testing.T, db *sql.DB, kode, aksi string) int {
	return hitungBaris(t, db, `SELECT count(*) FROM audit_log WHERE kode_kelompok = $1 AND aksi = $2`, kode, aksi)
}

func jumlahHasil(t *testing.T, db *sql.DB, kode string) int {
	return hitungBaris(t, db, `SELECT count(*) FROM hasil_komponen WHERE kode_kelompok = $1 AND komponen = $2`, kode, komponenUji)
}

func TestPenugasanTambahBerhasil(t *testing.T) {
	db := bukaDBTes(t)
	ctx := context.Background()
	d := siapkanTanpaPenugasan(t, db, 1)
	repo := NewPenugasanRepo(db)

	if n := jumlahHasil(t, db, d.kode); n != 0 {
		t.Fatalf("sebelum penugasan, baris hasil_komponen = %d, want 0", n)
	}

	p, err := repo.Tambah(ctx, d.koordinator, d.baru(0))
	if err != nil {
		t.Fatal(err)
	}
	if p.ID == 0 || p.Penilai != d.penilai[0] || p.PeranPenilai != "dosen" ||
		p.StatusPenilaian != "belum_dinilai" || p.NamaPenilai == "" || p.DibuatPada.IsZero() {
		t.Fatalf("hasil tidak lengkap: %+v", p)
	}

	var status string
	if err := db.QueryRow(`SELECT status FROM hasil_komponen WHERE kode_kelompok = $1 AND komponen = $2`,
		d.kode, komponenUji).Scan(&status); err != nil || status != "berjalan" {
		t.Fatalf("hasil_komponen: status=%q err=%v, want berjalan", status, err)
	}
	if n := jumlahAuditAksi(t, db, d.kode, "PENUGASAN_DITAMBAH"); n != 1 {
		t.Fatalf("audit PENUGASAN_DITAMBAH = %d, want 1", n)
	}

	// mitra juga boleh dijadikan penilai
	mitra := "MTR-" + d.kode
	if _, err := db.Exec(`INSERT INTO pengguna (identitas, nama, peran, password_hash) VALUES ($1, 'Mitra Uji', 'mitra', 'x')`, mitra); err != nil {
		t.Fatal(err)
	}
	pm, err := repo.Tambah(ctx, d.koordinator, PenugasanBaru{Penilai: mitra, KodeKelompok: d.kode, Komponen: komponenUji})
	if err != nil || pm.PeranPenilai != "mitra" {
		t.Fatalf("mitra: %+v err=%v", pm, err)
	}
	if n := jumlahHasil(t, db, d.kode); n != 1 {
		t.Fatalf("baris hasil_komponen = %d, want tetap 1", n)
	}
}

func TestPenugasanTambahDitolak(t *testing.T) {
	db := bukaDBTes(t)
	ctx := context.Background()
	repo := NewPenugasanRepo(db)

	t.Run("duplikat", func(t *testing.T) {
		d := siapkanTanpaPenugasan(t, db, 1)
		if _, err := repo.Tambah(ctx, d.koordinator, d.baru(0)); err != nil {
			t.Fatal(err)
		}
		if _, err := repo.Tambah(ctx, d.koordinator, d.baru(0)); !errors.Is(err, ErrPenugasanDuplikat) {
			t.Fatalf("err = %v, want ErrPenugasanDuplikat", err)
		}
		if n := jumlahPenugasan(t, db, d.kode); n != 1 {
			t.Fatalf("penugasan = %d, want 1", n)
		}
		if n := jumlahAuditAksi(t, db, d.kode, "PENUGASAN_DITAMBAH"); n != 1 {
			t.Fatalf("audit = %d, want 1 (penolakan tidak boleh tercatat)", n)
		}
	})

	t.Run("penilai kelima ditolak", func(t *testing.T) {
		d := siapkanTanpaPenugasan(t, db, 5)
		for i := 0; i < domain.MaksPenilaiPerKomponen; i++ {
			if _, err := repo.Tambah(ctx, d.koordinator, d.baru(i)); err != nil {
				t.Fatalf("penilai ke-%d: %v", i+1, err)
			}
		}
		if _, err := repo.Tambah(ctx, d.koordinator, d.baru(4)); !errors.Is(err, ErrPenilaiMaksimal) {
			t.Fatalf("err = %v, want ErrPenilaiMaksimal", err)
		}
		// penilai yang sudah ada dan penuh: pesan duplikat lebih informatif daripada maksimal
		if _, err := repo.Tambah(ctx, d.koordinator, d.baru(0)); !errors.Is(err, ErrPenugasanDuplikat) {
			t.Fatalf("err = %v, want ErrPenugasanDuplikat", err)
		}
		if n := jumlahPenugasan(t, db, d.kode); n != 4 {
			t.Fatalf("penugasan = %d, want 4", n)
		}
		if n := jumlahAuditAksi(t, db, d.kode, "PENUGASAN_DITAMBAH"); n != 4 {
			t.Fatalf("audit = %d, want 4", n)
		}
	})

	t.Run("penilai bukan dosen atau mitra", func(t *testing.T) {
		d := siapkanTanpaPenugasan(t, db, 0)
		_, err := repo.Tambah(ctx, d.koordinator, PenugasanBaru{Penilai: d.koordinator, KodeKelompok: d.kode, Komponen: komponenUji})
		if !errors.Is(err, ErrPenilaiBukanPenilai) {
			t.Fatalf("err = %v, want ErrPenilaiBukanPenilai", err)
		}
		if n := jumlahHasil(t, db, d.kode); n != 0 {
			t.Fatalf("hasil_komponen = %d, want 0 (transaksi harus batal utuh)", n)
		}
	})

	t.Run("penilai kelompok atau komponen tidak ada", func(t *testing.T) {
		d := siapkanTanpaPenugasan(t, db, 1)
		kasus := map[string]PenugasanBaru{
			"penilai":  {Penilai: "tidak-ada", KodeKelompok: d.kode, Komponen: komponenUji},
			"kelompok": {Penilai: d.penilai[0], KodeKelompok: "tidak-ada", Komponen: komponenUji},
			"komponen": {Penilai: d.penilai[0], KodeKelompok: d.kode, Komponen: "tidak-ada"},
		}
		for nama, in := range kasus {
			if _, err := repo.Tambah(ctx, d.koordinator, in); !errors.Is(err, ErrTidakDitemukan) {
				t.Fatalf("%s: err = %v, want ErrTidakDitemukan", nama, err)
			}
		}
		if n := jumlahHasil(t, db, d.kode); n != 0 {
			t.Fatalf("hasil_komponen = %d, want 0", n)
		}
	})

	t.Run("komponen sudah final", func(t *testing.T) {
		d := siapFinal(t, db)
		if _, err := NewFinalisasiRepo(db).Finalisasi(ctx, d.koordinator, d.kode, komponenUji); err != nil {
			t.Fatal(err)
		}
		baru := "X-" + d.kode
		if _, err := db.Exec(`INSERT INTO pengguna (identitas, nama, peran, password_hash) VALUES ($1, $1, 'dosen', 'x')`, baru); err != nil {
			t.Fatal(err)
		}
		_, err := repo.Tambah(ctx, d.koordinator, PenugasanBaru{Penilai: baru, KodeKelompok: d.kode, Komponen: komponenUji})
		if !errors.Is(err, ErrNilaiTerkunci) {
			t.Fatalf("err = %v, want ErrNilaiTerkunci", err)
		}
		if n := jumlahPenugasan(t, db, d.kode); n != 2 {
			t.Fatalf("penugasan = %d, want 2", n)
		}
	})
}

// T3: delapan koordinator menugaskan penilai berbeda ke kelompok x komponen yang sama
// pada saat yang sama. Tepat 4 yang berhasil, sisanya ErrPenilaiMaksimal.
func TestPenugasanTambahBersamaan(t *testing.T) {
	db := bukaDBTes(t)
	ctx := context.Background()
	const jumlah = 8
	d := siapkanTanpaPenugasan(t, db, jumlah)
	repo := NewPenugasanRepo(db)

	hasil := make([]error, jumlah)
	var wg sync.WaitGroup
	for i := 0; i < jumlah; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, hasil[i] = repo.Tambah(ctx, d.koordinator, d.baru(i))
		}()
	}
	wg.Wait()

	berhasil, penuh := 0, 0
	for i, err := range hasil {
		switch {
		case err == nil:
			berhasil++
		case errors.Is(err, ErrPenilaiMaksimal):
			penuh++
		default:
			t.Fatalf("penilai %d: galat tak terduga %v", i, err)
		}
	}
	if berhasil != domain.MaksPenilaiPerKomponen || penuh != jumlah-domain.MaksPenilaiPerKomponen {
		t.Fatalf("berhasil=%d penuh=%d, want %d dan %d", berhasil, penuh,
			domain.MaksPenilaiPerKomponen, jumlah-domain.MaksPenilaiPerKomponen)
	}
	if n := jumlahPenugasan(t, db, d.kode); n != domain.MaksPenilaiPerKomponen {
		t.Fatalf("penugasan di database = %d, want %d", n, domain.MaksPenilaiPerKomponen)
	}
	if n := jumlahAuditAksi(t, db, d.kode, "PENUGASAN_DITAMBAH"); n != domain.MaksPenilaiPerKomponen {
		t.Fatalf("audit = %d, want %d", n, domain.MaksPenilaiPerKomponen)
	}
	if n := jumlahHasil(t, db, d.kode); n != 1 {
		t.Fatalf("hasil_komponen = %d, want 1", n)
	}
}

func TestPenugasanHapus(t *testing.T) {
	db := bukaDBTes(t)
	ctx := context.Background()
	repo := NewPenugasanRepo(db)

	t.Run("draf boleh dicabut", func(t *testing.T) {
		d := siapkanData(t, db, 2)
		draf := []SkorItem{{KriteriaID: d.kriteria[0], Nilai: 70}, {KriteriaID: d.kriteria[1], Nilai: 80}}
		if _, err := NewPenilaianRepo(db).SimpanDrafTx(ctx, d.penugasan[0], d.penilai[0], "draf", draf); err != nil {
			t.Fatal(err)
		}
		if err := repo.Hapus(ctx, d.koordinator, d.penugasan[0]); err != nil {
			t.Fatal(err)
		}
		if n := jumlahPenugasan(t, db, d.kode); n != 1 {
			t.Fatalf("penugasan = %d, want 1", n)
		}
		if n := hitungBaris(t, db, `SELECT count(*) FROM penilaian WHERE penugasan_id = $1`, d.penugasan[0]); n != 0 {
			t.Fatalf("penilaian draf tersisa = %d, want 0", n)
		}
		if n := jumlahAuditAksi(t, db, d.kode, "PENUGASAN_DIHAPUS"); n != 1 {
			t.Fatalf("audit PENUGASAN_DIHAPUS = %d, want 1", n)
		}
	})

	t.Run("belum dinilai boleh dicabut", func(t *testing.T) {
		d := siapkanData(t, db, 2)
		if err := repo.Hapus(ctx, d.koordinator, d.penugasan[1]); err != nil {
			t.Fatal(err)
		}
		if n := jumlahPenugasan(t, db, d.kode); n != 1 {
			t.Fatalf("penugasan = %d, want 1", n)
		}
	})

	t.Run("sudah dikirim ditolak", func(t *testing.T) {
		d := siapkanData(t, db, 2)
		if err := d.kirim(db, 0, 80, 70, 90); err != nil {
			t.Fatal(err)
		}
		if err := repo.Hapus(ctx, d.koordinator, d.penugasan[0]); !errors.Is(err, ErrPenugasanSudahDinilai) {
			t.Fatalf("err = %v, want ErrPenugasanSudahDinilai", err)
		}
		if n := jumlahPenugasan(t, db, d.kode); n != 2 {
			t.Fatalf("penugasan = %d, want 2", n)
		}
		if n := jumlahAuditAksi(t, db, d.kode, "PENUGASAN_DIHAPUS"); n != 0 {
			t.Fatalf("audit PENUGASAN_DIHAPUS = %d, want 0", n)
		}
	})

	t.Run("komponen final ditolak", func(t *testing.T) {
		d := siapFinal(t, db)
		if _, err := NewFinalisasiRepo(db).Finalisasi(ctx, d.koordinator, d.kode, komponenUji); err != nil {
			t.Fatal(err)
		}
		if err := repo.Hapus(ctx, d.koordinator, d.penugasan[0]); !errors.Is(err, ErrNilaiTerkunci) {
			t.Fatalf("err = %v, want ErrNilaiTerkunci", err)
		}
	})

	t.Run("tidak ada", func(t *testing.T) {
		d := siapkanTanpaPenugasan(t, db, 0)
		if err := repo.Hapus(ctx, d.koordinator, 999999999); !errors.Is(err, ErrTidakDitemukan) {
			t.Fatalf("err = %v, want ErrTidakDitemukan", err)
		}
	})
}

func TestPenugasanDaftar(t *testing.T) {
	db := bukaDBTes(t)
	ctx := context.Background()
	d := siapkanData(t, db, 3)
	if err := d.kirim(db, 0, 80, 70, 90); err != nil {
		t.Fatal(err)
	}
	repo := NewPenugasanRepo(db)

	semua, total, err := repo.Daftar(ctx, FilterPenugasan{KodeKelompok: d.kode, Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if total != 3 || len(semua) != 3 {
		t.Fatalf("total=%d len=%d, want 3 dan 3", total, len(semua))
	}
	if semua[0].ID != d.penugasan[0] || semua[0].StatusPenilaian != "dikirim" {
		t.Fatalf("baris pertama = %+v", semua[0])
	}
	if semua[1].StatusPenilaian != "belum_dinilai" || semua[1].PeranPenilai != "dosen" || semua[1].NamaPenilai == "" {
		t.Fatalf("baris kedua = %+v", semua[1])
	}

	// paginasi
	hal2, total, err := repo.Daftar(ctx, FilterPenugasan{KodeKelompok: d.kode, Limit: 2, Offset: 2})
	if err != nil || total != 3 || len(hal2) != 1 || hal2[0].ID != d.penugasan[2] {
		t.Fatalf("halaman 2: %v total=%d err=%v", hal2, total, err)
	}

	// filter komponen yang tidak cocok: kosong tetapi bukan nil
	kosong, total, err := repo.Daftar(ctx, FilterPenugasan{KodeKelompok: d.kode, Komponen: "tidak-ada", Limit: 10})
	if err != nil || total != 0 || kosong == nil || len(kosong) != 0 {
		t.Fatalf("filter kosong: %v total=%d err=%v", kosong, total, err)
	}
}
