package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

// siapRilis membuat kelompok dengan dua penilai yang sudah mengirim (skor 80/70/90 dan 90/75/80),
// lalu memfinalisasi dan merilisnya. Catatan penilai 0 "Bagus sekali", penilai 1 "Akurat".
func siapRilis(t *testing.T, db *sql.DB) *dataUji {
	t.Helper()
	d := siapkanData(t, db, 2)
	kirim := func(idx int, catatan string, nilai ...int) {
		skor := make([]SkorItem, len(nilai))
		for i, n := range nilai {
			skor[i] = SkorItem{KriteriaID: d.kriteria[i], Nilai: n}
		}
		if _, err := NewPenilaianRepo(db).KirimPenilaianTx(context.Background(), d.penugasan[idx], d.penilai[idx], &catatan, skor); err != nil {
			t.Fatal(err)
		}
	}
	kirim(0, "Bagus sekali", 80, 70, 90)
	kirim(1, "Akurat", 90, 75, 80)
	d.harapan = d.nilaiHarapan([]int{80, 70, 90}, []int{90, 75, 80})

	fin := NewFinalisasiRepo(db)
	if _, err := fin.Finalisasi(context.Background(), d.koordinator, d.kode, komponenUji); err != nil {
		t.Fatal(err)
	}
	if _, err := fin.Rilis(context.Background(), d.koordinator, d.kode, komponenUji); err != nil {
		t.Fatal(err)
	}
	return d
}

func TestNilaiKelompokKomponenDirilis(t *testing.T) {
	db := bukaDBTes(t)
	ctx := context.Background()
	repo := NewNilaiKelompokRepo(db)
	d := siapRilis(t, db)

	n, err := repo.Ambil(ctx, d.kode)
	if err != nil {
		t.Fatal(err)
	}
	if n.KodeKelompok != d.kode || n.NamaKelompok == "" || len(n.Komponen) != 1 {
		t.Fatalf("nilai kelompok salah: %+v", n)
	}
	k := n.Komponen[0]
	if k.Kode != komponenUji || k.Nama == "" || k.BobotKomponen != 25 || k.NilaiGabungan != d.harapan {
		t.Fatalf("komponen salah: %+v, want nilai %s", k, d.harapan)
	}

	// Rata-rata per kriteria: (80+90)/2, (70+75)/2, (90+80)/2.
	want := []string{"85.00", "72.50", "85.00"}
	if len(k.Kriteria) != 3 {
		t.Fatalf("kriteria = %+v", k.Kriteria)
	}
	for i, kr := range k.Kriteria {
		if kr.NilaiGabungan != want[i] || kr.Nama == "" || kr.CPMK < 1 || kr.Bobot != d.bobot[i] {
			t.Fatalf("kriteria[%d] = %+v, want nilai %s bobot %d", i, kr, want[i], d.bobot[i])
		}
	}

	// Catatan diurutkan menurut isi, bukan menurut penilai: "Akurat" (penilai 1) lebih dulu.
	if len(k.Catatan) != 2 || k.Catatan[0] != "Akurat" || k.Catatan[1] != "Bagus sekali" {
		t.Fatalf("catatan = %v", k.Catatan)
	}
}

// AC-6: tidak ada identitas atau nama penilai di mana pun pada keluaran.
func TestNilaiKelompokTidakMembocorkanPenilai(t *testing.T) {
	db := bukaDBTes(t)
	d := siapRilis(t, db)

	n, err := NewNilaiKelompokRepo(db).Ambil(context.Background(), d.kode)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(n)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range d.penilai {
		if strings.Contains(string(raw), p) {
			t.Fatalf("keluaran memuat identitas penilai %q: %s", p, raw)
		}
	}
	for _, kunci := range []string{`"penilai`, `"skor"`, `"nilai_total"`, `"peran"`, `"penugasan`, `"kriteria_id"`} {
		if strings.Contains(string(raw), kunci) {
			t.Fatalf("keluaran memuat kunci %s: %s", kunci, raw)
		}
	}
}

// AC-7: komponen berjalan atau final (belum dirilis) tidak muncul sama sekali.
func TestNilaiKelompokHanyaYangDirilis(t *testing.T) {
	db := bukaDBTes(t)
	ctx := context.Background()
	repo := NewNilaiKelompokRepo(db)

	t.Run("berjalan", func(t *testing.T) {
		d := siapkanData(t, db, 2)
		if err := d.kirim(db, 0, 80, 70, 90); err != nil {
			t.Fatal(err)
		}
		n, err := repo.Ambil(ctx, d.kode)
		if err != nil || n.Komponen == nil || len(n.Komponen) != 0 {
			t.Fatalf("n=%+v err=%v, want komponen [] (bukan nil)", n, err)
		}
	})

	t.Run("final belum dirilis", func(t *testing.T) {
		d := siapFinal(t, db)
		if _, err := NewFinalisasiRepo(db).Finalisasi(ctx, d.koordinator, d.kode, komponenUji); err != nil {
			t.Fatal(err)
		}
		n, err := repo.Ambil(ctx, d.kode)
		if err != nil || len(n.Komponen) != 0 {
			t.Fatalf("n=%+v err=%v, want komponen kosong", n, err)
		}
	})

}

func TestNilaiKelompokTidakAda(t *testing.T) {
	db := bukaDBTes(t)
	if _, err := NewNilaiKelompokRepo(db).Ambil(context.Background(), "tidak-ada-"+kodeUnik(t)); !errors.Is(err, ErrTidakDitemukan) {
		t.Fatalf("err = %v, want ErrTidakDitemukan", err)
	}
}

func TestKelompokMahasiswa(t *testing.T) {
	db := bukaDBTes(t)
	ctx := context.Background()
	repo := NewNilaiKelompokRepo(db)
	d := siapkanData(t, db, 1)

	nrp := "MHS-" + d.kode
	if _, err := db.Exec(`INSERT INTO pengguna (identitas, nama, peran, password_hash) VALUES ($1, 'Mahasiswa Uji', 'mahasiswa', 'x')`, nrp); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO anggota_kelompok (nrp, kode_kelompok) VALUES ($1, $2)`, nrp, d.kode); err != nil {
		t.Fatal(err)
	}

	if kode, err := repo.KelompokMahasiswa(ctx, nrp); err != nil || kode != d.kode {
		t.Fatalf("kode=%q err=%v, want %q", kode, err, d.kode)
	}
	if _, err := repo.KelompokMahasiswa(ctx, "tidak-punya-kelompok-"+d.kode); !errors.Is(err, ErrTidakDitemukan) {
		t.Fatalf("err = %v, want ErrTidakDitemukan", err)
	}
}
