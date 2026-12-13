package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"sync"
	"testing"
)

// kodeRubrikUji membuat kode rubrik yang lolos pola [a-z0-9-]{3,32} dan unik per pemanggilan.
func kodeRubrikUji(t *testing.T) string {
	t.Helper()
	k := strings.ToLower(strings.NewReplacer("_", "-", "/", "-").Replace(kodeUnik(t)))
	k = strings.TrimPrefix(k, "t-")
	if len(k) > 32 {
		k = k[len(k)-32:]
	}
	return strings.Trim(k, "-")
}

func rubrikUji(kode string) RubrikMasuk {
	return RubrikMasuk{
		Kode: kode, Nama: "Rubrik " + kode,
		Kriteria: []KriteriaMasuk{
			{Nama: "Kriteria A", Bobot: 60, CPMK: 1, Deskripsi: "uraian A"},
			{Nama: "Kriteria B", Bobot: 40, CPMK: 2},
		},
	}
}

func hapusRubrikUji(t *testing.T, db *sql.DB, kode string) {
	t.Helper()
	t.Cleanup(func() {
		_, _ = db.Exec(`DELETE FROM rubrik WHERE kode = $1`, kode) // kriteria ikut terhapus (ON DELETE CASCADE)
	})
}

func TestRubrikBuatDanDetail(t *testing.T) {
	db := bukaDBTes(t)
	ctx := context.Background()
	repo := NewRubrikRepo(db)
	kode := kodeRubrikUji(t)
	hapusRubrikUji(t, db, kode)

	d, err := repo.Buat(ctx, rubrikUji(kode))
	if err != nil {
		t.Fatal(err)
	}
	if d.ID == 0 || d.Kode != kode || d.Versi != 1 || d.Terkunci || d.DibuatPada.IsZero() || len(d.Kriteria) != 2 {
		t.Fatalf("rubrik salah: %+v", d)
	}
	if k := d.Kriteria[0]; k.ID == 0 || k.Nama != "Kriteria A" || k.Bobot != 60 || k.CPMK != 1 || k.Deskripsi != "uraian A" {
		t.Fatalf("kriteria[0] salah: %+v", k)
	}
	if d.Kriteria[1].Deskripsi != "" {
		t.Fatalf("deskripsi bawaan harus string kosong: %+v", d.Kriteria[1])
	}

	got, err := repo.Detail(ctx, d.ID)
	if err != nil || got.Kode != kode || len(got.Kriteria) != 2 {
		t.Fatalf("detail: %+v err=%v", got, err)
	}
	if _, err := repo.Detail(ctx, -1); !errors.Is(err, ErrTidakDitemukan) {
		t.Fatalf("err = %v, want ErrTidakDitemukan", err)
	}
}

func TestRubrikBuatKodeKembar(t *testing.T) {
	db := bukaDBTes(t)
	ctx := context.Background()
	repo := NewRubrikRepo(db)
	kode := kodeRubrikUji(t)
	hapusRubrikUji(t, db, kode)

	if _, err := repo.Buat(ctx, rubrikUji(kode)); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Buat(ctx, rubrikUji(kode)); !errors.Is(err, ErrKodeRubrikAda) {
		t.Fatalf("err = %v, want ErrKodeRubrikAda", err)
	}

	t.Run("versi lain dari kode yang sama juga menghitung", func(t *testing.T) {
		d, _ := repo.Buat(ctx, RubrikMasuk{Kode: kode, Nama: "x", Kriteria: []KriteriaMasuk{{Nama: "k", Bobot: 100, CPMK: 1}}})
		if d != nil {
			t.Fatal("kode kembar tidak boleh dibuat")
		}
	})
	if n := hitungBaris(t, db, `SELECT count(*) FROM rubrik WHERE kode = $1`, kode); n != 1 {
		t.Fatalf("jumlah rubrik = %d, want 1", n)
	}
}

func TestRubrikBuatGagalSetengahJalanDibatalkan(t *testing.T) {
	db := bukaDBTes(t)
	repo := NewRubrikRepo(db)
	kode := kodeRubrikUji(t)
	hapusRubrikUji(t, db, kode)

	in := rubrikUji(kode)
	in.Kriteria[1].Nama = in.Kriteria[0].Nama // melanggar UNIQUE (rubrik_id, nama) pada kriteria kedua
	if _, err := repo.Buat(context.Background(), in); err == nil {
		t.Fatal("err = nil, want galat unik")
	}
	if n := hitungBaris(t, db, `SELECT count(*) FROM rubrik WHERE kode = $1`, kode); n != 0 {
		t.Fatalf("rubrik tersisa = %d, want 0 (transaksi harus dibatalkan)", n)
	}
}

func TestRubrikBuatBersamaan(t *testing.T) {
	db := bukaDBTes(t)
	repo := NewRubrikRepo(db)
	kode := kodeRubrikUji(t)
	hapusRubrikUji(t, db, kode)

	const n = 6
	var wg sync.WaitGroup
	hasil := make([]error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, hasil[i] = repo.Buat(context.Background(), rubrikUji(kode))
		}(i)
	}
	wg.Wait()

	berhasil := 0
	for _, err := range hasil {
		switch {
		case err == nil:
			berhasil++
		case !errors.Is(err, ErrKodeRubrikAda):
			t.Fatalf("galat tak terduga: %v", err)
		}
	}
	if berhasil != 1 {
		t.Fatalf("berhasil = %d, want tepat 1", berhasil)
	}
}

func TestRubrikUbah(t *testing.T) {
	db := bukaDBTes(t)
	ctx := context.Background()
	repo := NewRubrikRepo(db)
	kode := kodeRubrikUji(t)
	hapusRubrikUji(t, db, kode)
	d, err := repo.Buat(ctx, rubrikUji(kode))
	if err != nil {
		t.Fatal(err)
	}

	t.Run("mengganti nama dan seluruh kriteria", func(t *testing.T) {
		baru := RubrikMasuk{Kode: kode, Nama: "Nama Baru", Kriteria: []KriteriaMasuk{
			{Nama: "Satu", Bobot: 50, CPMK: 3, Deskripsi: "d"},
			{Nama: "Dua", Bobot: 30, CPMK: 1},
			{Nama: "Tiga", Bobot: 20, CPMK: 2},
		}}
		got, err := repo.Ubah(ctx, d.ID, baru)
		if err != nil {
			t.Fatal(err)
		}
		if got.ID != d.ID || got.Versi != 1 || got.Nama != "Nama Baru" || len(got.Kriteria) != 3 || got.Kriteria[2].Nama != "Tiga" {
			t.Fatalf("hasil ubah salah: %+v", got)
		}
		baca, _ := repo.Detail(ctx, d.ID)
		if len(baca.Kriteria) != 3 || baca.Kriteria[0].Bobot != 50 {
			t.Fatalf("tersimpan salah: %+v", baca)
		}
	})

	t.Run("kode berbeda ditolak dan data tidak berubah", func(t *testing.T) {
		in := rubrikUji(kode + "x")
		if _, err := repo.Ubah(ctx, d.ID, in); !errors.Is(err, ErrKodeRubrikBerubah) {
			t.Fatalf("err = %v, want ErrKodeRubrikBerubah", err)
		}
		if baca, _ := repo.Detail(ctx, d.ID); baca.Nama != "Nama Baru" {
			t.Fatalf("data berubah: %+v", baca)
		}
	})

	t.Run("id tidak ada", func(t *testing.T) {
		if _, err := repo.Ubah(ctx, -5, rubrikUji(kode)); !errors.Is(err, ErrTidakDitemukan) {
			t.Fatalf("err = %v", err)
		}
	})

	t.Run("gagal sisip kriteria membatalkan seluruh perubahan", func(t *testing.T) {
		in := rubrikUji(kode)
		in.Nama = "Tidak Boleh Tersimpan"
		in.Kriteria[1].Nama = in.Kriteria[0].Nama
		if _, err := repo.Ubah(ctx, d.ID, in); err == nil {
			t.Fatal("err = nil, want galat unik")
		}
		baca, _ := repo.Detail(ctx, d.ID)
		if baca.Nama != "Nama Baru" || len(baca.Kriteria) != 3 {
			t.Fatalf("rollback gagal: %+v", baca)
		}
	})

	t.Run("rubrik terkunci ditolak", func(t *testing.T) {
		if _, err := db.Exec(`UPDATE rubrik SET terkunci = TRUE WHERE id = $1`, d.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := repo.Ubah(ctx, d.ID, rubrikUji(kode)); !errors.Is(err, ErrRubrikTerkunci) {
			t.Fatalf("err = %v, want ErrRubrikTerkunci", err)
		}
		if baca, _ := repo.Detail(ctx, d.ID); baca.Nama != "Nama Baru" || len(baca.Kriteria) != 3 {
			t.Fatalf("data berubah walau terkunci: %+v", baca)
		}
	})
}

// Penilai bisa menyimpan draf (skor tertulis) tanpa mengunci rubrik; PUT tetap harus ditolak,
// bukan gagal 500 karena skor.kriteria_id tidak ON DELETE CASCADE.
func TestRubrikUbahDitolakBilaAdaSkorDraf(t *testing.T) {
	db := bukaDBTes(t)
	ctx := context.Background()
	repo := NewRubrikRepo(db)
	kode := kodeRubrikUji(t)
	hapusRubrikUji(t, db, kode)
	d, err := repo.Buat(ctx, rubrikUji(kode))
	if err != nil {
		t.Fatal(err)
	}

	komp := "uji-" + kode
	if len(komp) > 64 {
		komp = komp[:64]
	}
	data := siapkanTanpaPenugasan(t, db, 1)
	mustExec := func(q string, args ...any) {
		t.Helper()
		if _, err := db.ExecContext(ctx, q, args...); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	mustExec(`INSERT INTO komponen (kode, nama, rubrik_id, bobot_komponen) VALUES ($1, 'Uji', $2, 1)`, komp, d.ID)
	t.Cleanup(func() {
		_, _ = db.Exec(`DELETE FROM skor WHERE kriteria_id IN (SELECT id FROM kriteria WHERE rubrik_id = $1)`, d.ID)
		_, _ = db.Exec(`DELETE FROM penilaian WHERE penugasan_id IN (SELECT id FROM penugasan WHERE komponen = $1)`, komp)
		_, _ = db.Exec(`DELETE FROM penugasan WHERE komponen = $1`, komp)
		_, _ = db.Exec(`DELETE FROM hasil_komponen WHERE komponen = $1`, komp)
		_, _ = db.Exec(`DELETE FROM komponen WHERE kode = $1`, komp)
	})
	mustExec(`INSERT INTO hasil_komponen (kode_kelompok, komponen) VALUES ($1, $2)`, data.kode, komp)
	var penugasanID, penilaianID int64
	if err := db.QueryRowContext(ctx,
		`INSERT INTO penugasan (penilai, kode_kelompok, komponen) VALUES ($1, $2, $3) RETURNING id`,
		data.penilai[0], data.kode, komp).Scan(&penugasanID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRowContext(ctx,
		`INSERT INTO penilaian (penugasan_id) VALUES ($1) RETURNING id`, penugasanID).Scan(&penilaianID); err != nil {
		t.Fatal(err)
	}
	mustExec(`INSERT INTO skor (penilaian_id, kriteria_id, nilai) VALUES ($1, $2, 80)`, penilaianID, d.Kriteria[0].ID)

	if _, err := repo.Ubah(ctx, d.ID, rubrikUji(kode)); !errors.Is(err, ErrRubrikTerkunci) {
		t.Fatalf("err = %v, want ErrRubrikTerkunci", err)
	}
	if baca, _ := repo.Detail(ctx, d.ID); len(baca.Kriteria) != 2 || baca.Kriteria[0].ID != d.Kriteria[0].ID {
		t.Fatalf("kriteria berubah walau sudah ada skor: %+v", baca)
	}
}

func TestRubrikBuatVersi(t *testing.T) {
	db := bukaDBTes(t)
	ctx := context.Background()
	repo := NewRubrikRepo(db)
	kode := kodeRubrikUji(t)
	hapusRubrikUji(t, db, kode)
	v1, err := repo.Buat(ctx, rubrikUji(kode))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE rubrik SET terkunci = TRUE WHERE id = $1`, v1.ID); err != nil {
		t.Fatal(err)
	}

	v2, err := repo.BuatVersi(ctx, v1.ID)
	if err != nil {
		t.Fatal(err)
	}
	if v2.ID == v1.ID || v2.Kode != kode || v2.Versi != 2 || v2.Nama != v1.Nama || v2.Terkunci {
		t.Fatalf("versi 2 salah: %+v", v2)
	}
	if len(v2.Kriteria) != 2 || v2.Kriteria[0].ID == v1.Kriteria[0].ID ||
		v2.Kriteria[0].Nama != "Kriteria A" || v2.Kriteria[0].Bobot != 60 || v2.Kriteria[0].CPMK != 1 || v2.Kriteria[0].Deskripsi != "uraian A" {
		t.Fatalf("kriteria salinan salah: %+v", v2.Kriteria)
	}

	t.Run("versi dari versi lama tetap menambah nomor tertinggi", func(t *testing.T) {
		v3, err := repo.BuatVersi(ctx, v1.ID)
		if err != nil || v3.Versi != 3 {
			t.Fatalf("v3 = %+v err=%v", v3, err)
		}
	})
	t.Run("id tidak ada", func(t *testing.T) {
		if _, err := repo.BuatVersi(ctx, -1); !errors.Is(err, ErrTidakDitemukan) {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("versi lama tidak berubah", func(t *testing.T) {
		baca, _ := repo.Detail(ctx, v1.ID)
		if baca.Versi != 1 || !baca.Terkunci || len(baca.Kriteria) != 2 {
			t.Fatalf("v1 berubah: %+v", baca)
		}
	})
}

func TestRubrikBuatVersiBersamaanNomorBerbeda(t *testing.T) {
	db := bukaDBTes(t)
	repo := NewRubrikRepo(db)
	kode := kodeRubrikUji(t)
	hapusRubrikUji(t, db, kode)
	v1, err := repo.Buat(context.Background(), rubrikUji(kode))
	if err != nil {
		t.Fatal(err)
	}

	const n = 6
	var wg sync.WaitGroup
	versi := make([]int, n)
	galat := make([]error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			d, err := repo.BuatVersi(context.Background(), v1.ID)
			galat[i] = err
			if d != nil {
				versi[i] = d.Versi
			}
		}(i)
	}
	wg.Wait()

	dilihat := map[int]bool{}
	for i := 0; i < n; i++ {
		if galat[i] != nil {
			t.Fatalf("goroutine %d: %v", i, galat[i])
		}
		if versi[i] < 2 || versi[i] > n+1 || dilihat[versi[i]] {
			t.Fatalf("nomor versi %v tidak unik atau di luar 2..%d", versi, n+1)
		}
		dilihat[versi[i]] = true
	}
}

func TestRubrikDaftar(t *testing.T) {
	db := bukaDBTes(t)
	ctx := context.Background()
	repo := NewRubrikRepo(db)
	kode := kodeRubrikUji(t)
	hapusRubrikUji(t, db, kode)
	v1, _ := repo.Buat(ctx, rubrikUji(kode))
	if _, err := repo.BuatVersi(ctx, v1.ID); err != nil {
		t.Fatal(err)
	}

	semua, total, err := repo.Daftar(ctx, 1000, 0)
	if err != nil || total < 6 || len(semua) != total { // 4 dari seed 900 + 2 milik tes
		t.Fatalf("total=%d len=%d err=%v", total, len(semua), err)
	}
	var urutan []int
	for i, r := range semua {
		if i > 0 && (semua[i-1].Kode > r.Kode || (semua[i-1].Kode == r.Kode && semua[i-1].Versi < r.Versi)) {
			t.Fatalf("urutan salah: %+v lalu %+v", semua[i-1], r)
		}
		if r.Kode == kode {
			urutan = append(urutan, r.Versi)
		}
	}
	if len(urutan) != 2 || urutan[0] != 2 || urutan[1] != 1 {
		t.Fatalf("versi untuk %s = %v, want [2 1]", kode, urutan)
	}

	hal2, total2, err := repo.Daftar(ctx, 1, 1)
	if err != nil || total2 != total || len(hal2) != 1 || hal2[0].ID != semua[1].ID {
		t.Fatalf("hal2=%v total=%d err=%v", hal2, total2, err)
	}
	kosong, _, err := repo.Daftar(ctx, 10, total+100)
	if err != nil || kosong == nil || len(kosong) != 0 {
		t.Fatalf("kosong=%v err=%v", kosong, err)
	}
}

func TestRubrikHapus(t *testing.T) {
	db := bukaDBTes(t)
	ctx := context.Background()
	repo := NewRubrikRepo(db)

	t.Run("rubrik bebas terhapus beserta kriterianya", func(t *testing.T) {
		kode := kodeRubrikUji(t)
		hapusRubrikUji(t, db, kode)
		d, err := repo.Buat(ctx, rubrikUji(kode))
		if err != nil {
			t.Fatal(err)
		}
		if err := repo.Hapus(ctx, d.ID); err != nil {
			t.Fatalf("Hapus: %v", err)
		}
		if _, err := repo.Detail(ctx, d.ID); !errors.Is(err, ErrTidakDitemukan) {
			t.Fatalf("Detail setelah hapus: err = %v, want ErrTidakDitemukan", err)
		}
		var n int
		if err := db.QueryRow(`SELECT count(*) FROM kriteria WHERE rubrik_id = $1`, d.ID).Scan(&n); err != nil || n != 0 {
			t.Fatalf("kriteria tersisa = %d err=%v", n, err)
		}
	})
	t.Run("tidak ada", func(t *testing.T) {
		if err := repo.Hapus(ctx, -1); !errors.Is(err, ErrTidakDitemukan) {
			t.Fatalf("err = %v, want ErrTidakDitemukan", err)
		}
	})
	t.Run("terkunci", func(t *testing.T) {
		kode := kodeRubrikUji(t) + "k"
		hapusRubrikUji(t, db, kode)
		d, err := repo.Buat(ctx, rubrikUji(kode))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`UPDATE rubrik SET terkunci = TRUE WHERE id = $1`, d.ID); err != nil {
			t.Fatal(err)
		}
		if err := repo.Hapus(ctx, d.ID); !errors.Is(err, ErrRubrikTerkunci) {
			t.Fatalf("err = %v, want ErrRubrikTerkunci", err)
		}
	})
	t.Run("masih dipakai komponen", func(t *testing.T) {
		kode := kodeRubrikUji(t) + "m"
		hapusRubrikUji(t, db, kode)
		d, err := repo.Buat(ctx, rubrikUji(kode))
		if err != nil {
			t.Fatal(err)
		}
		komp := "uji-" + kode
		if _, err := db.Exec(`INSERT INTO komponen (kode, nama, rubrik_id, bobot_komponen) VALUES ($1, 'Uji', $2, 1)`, komp, d.ID); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _, _ = db.Exec(`DELETE FROM komponen WHERE kode = $1`, komp) })
		if err := repo.Hapus(ctx, d.ID); !errors.Is(err, ErrRubrikDipakai) {
			t.Fatalf("err = %v, want ErrRubrikDipakai", err)
		}
	})
}
