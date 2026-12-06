package repository

import (
	"context"
	"errors"
	"testing"
)

func TestDaftarHasil(t *testing.T) {
	db := bukaDBTes(t)
	ctx := context.Background()
	repo := NewHasilRepo(db)

	t.Run("filter kelompok dan komponen", func(t *testing.T) {
		d := siapFinal(t, db)
		items, total, err := repo.Daftar(ctx, FilterHasil{KodeKelompok: d.kode, Komponen: komponenUji, Limit: 20})
		if err != nil {
			t.Fatal(err)
		}
		if total != 1 || len(items) != 1 {
			t.Fatalf("total=%d len=%d, want 1/1", total, len(items))
		}
		it := items[0]
		if it.KodeKelompok != d.kode || it.Komponen != komponenUji || it.Status != "berjalan" ||
			it.NamaKelompok == "" || it.NamaKomponen == "" {
			t.Fatalf("item salah: %+v", it)
		}
		if it.JumlahPenugasan != 2 || it.JumlahDikirim != 2 {
			t.Fatalf("jumlah penugasan/dikirim = %d/%d, want 2/2", it.JumlahPenugasan, it.JumlahDikirim)
		}
		if it.NilaiGabungan == nil || *it.NilaiGabungan != d.harapan {
			t.Fatalf("nilai_gabungan = %v, want %s", it.NilaiGabungan, d.harapan)
		}
	})

	t.Run("belum ada penilaian", func(t *testing.T) {
		d := siapkanData(t, db, 2)
		items, _, err := repo.Daftar(ctx, FilterHasil{KodeKelompok: d.kode, Limit: 20})
		if err != nil || len(items) != 1 {
			t.Fatalf("err=%v len=%d", err, len(items))
		}
		if it := items[0]; it.NilaiGabungan != nil || it.JumlahPenugasan != 2 || it.JumlahDikirim != 0 {
			t.Fatalf("item = %+v, want nilai nil, penugasan 2, dikirim 0", it)
		}
	})

	t.Run("filter tidak cocok mengembalikan daftar kosong bukan nil", func(t *testing.T) {
		items, total, err := repo.Daftar(ctx, FilterHasil{KodeKelompok: "tidak-ada", Limit: 20})
		if err != nil || total != 0 || items == nil || len(items) != 0 {
			t.Fatalf("items=%v total=%d err=%v", items, total, err)
		}
	})

	t.Run("injeksi SQL pada filter tidak berefek", func(t *testing.T) {
		siapkanData(t, db, 1) // pastikan ada data lain di tabel
		for _, nilai := range []string{"' OR 1=1 --", "x'; DROP TABLE hasil_komponen; --"} {
			items, total, err := repo.Daftar(ctx, FilterHasil{KodeKelompok: nilai, Limit: 20})
			if err != nil || total != 0 || len(items) != 0 {
				t.Fatalf("filter %q: items=%d total=%d err=%v", nilai, len(items), total, err)
			}
		}
	})

	t.Run("paginasi dan urutan tetap", func(t *testing.T) {
		siapkanData(t, db, 1)
		siapkanData(t, db, 1)
		f := FilterHasil{Komponen: komponenUji, Limit: 1, Offset: 0}
		pertama, total, err := repo.Daftar(ctx, f)
		if err != nil || total < 2 || len(pertama) != 1 {
			t.Fatalf("err=%v total=%d len=%d", err, total, len(pertama))
		}
		f.Offset = 1
		kedua, _, err := repo.Daftar(ctx, f)
		if err != nil || len(kedua) != 1 {
			t.Fatalf("err=%v len=%d", err, len(kedua))
		}
		if pertama[0].KodeKelompok >= kedua[0].KodeKelompok {
			t.Fatalf("urutan tidak naik: %s lalu %s", pertama[0].KodeKelompok, kedua[0].KodeKelompok)
		}
	})
}

func TestDetailHasil(t *testing.T) {
	db := bukaDBTes(t)
	ctx := context.Background()
	repo := NewHasilRepo(db)

	t.Run("dua penilai sudah mengirim", func(t *testing.T) {
		d := siapFinal(t, db) // penilai 1: 80,70,90; penilai 2: 90,75,80
		det, err := repo.Detail(ctx, d.kode, komponenUji)
		if err != nil {
			t.Fatal(err)
		}
		if det.KodeKelompok != d.kode || det.Status != "berjalan" || det.JumlahDikirim != 2 ||
			det.NilaiGabungan == nil || *det.NilaiGabungan != d.harapan {
			t.Fatalf("bagian HasilItem salah: %+v", det.HasilItem)
		}
		if len(det.Kriteria) != 3 || len(det.Penilai) != 2 {
			t.Fatalf("kriteria=%d penilai=%d, want 3/2", len(det.Kriteria), len(det.Penilai))
		}

		skor := [][]int{{80, 70, 90}, {90, 75, 80}}
		wantSelisih := []int{10, 5, 10}
		wantRata := []string{"85.00", "72.50", "85.00"}
		for i, k := range det.Kriteria {
			if k.KriteriaID != d.kriteria[i] || k.Bobot != d.bobot[i] || k.Nama == "" || k.CPMK < 1 {
				t.Fatalf("kriteria %d salah: %+v", i, k)
			}
			if len(k.Skor) != 2 || k.Skor[0].Penilai != d.penilai[0] || k.Skor[1].Penilai != d.penilai[1] ||
				k.Skor[0].Nilai != skor[0][i] || k.Skor[1].Nilai != skor[1][i] || k.Skor[0].Peran != "dosen" {
				t.Fatalf("skor kriteria %d salah: %+v", i, k.Skor)
			}
			if k.Selisih != wantSelisih[i] || k.PerluKalibrasi || k.NilaiGabungan == nil || *k.NilaiGabungan != wantRata[i] {
				t.Fatalf("kriteria %d: selisih=%d kalibrasi=%v gabungan=%v", i, k.Selisih, k.PerluKalibrasi, k.NilaiGabungan)
			}
		}
		for j, p := range det.Penilai {
			if p.PenugasanID != d.penugasan[j] || p.Penilai != d.penilai[j] || p.StatusPenilaian != "dikirim" ||
				p.DikirimPada == nil || p.NilaiTotal == nil || *p.NilaiTotal != d.nilaiHarapan(skor[j]) {
				t.Fatalf("penilai %d salah: %+v nilai_total=%v", j, p, p.NilaiTotal)
			}
		}
	})

	t.Run("selisih 20 tidak perlu kalibrasi, 21 perlu", func(t *testing.T) {
		d := siapkanData(t, db, 2)
		if err := d.kirim(db, 0, 70, 70, 70); err != nil {
			t.Fatal(err)
		}
		if err := d.kirim(db, 1, 90, 91, 70); err != nil { // selisih 20, 21, 0
			t.Fatal(err)
		}
		det, err := repo.Detail(ctx, d.kode, komponenUji)
		if err != nil {
			t.Fatal(err)
		}
		want := []struct {
			selisih int
			perlu   bool
		}{{20, false}, {21, true}, {0, false}}
		for i, k := range det.Kriteria {
			if k.Selisih != want[i].selisih || k.PerluKalibrasi != want[i].perlu {
				t.Fatalf("kriteria %d: selisih=%d perlu=%v, want %d/%v", i, k.Selisih, k.PerluKalibrasi, want[i].selisih, want[i].perlu)
			}
		}
		if !det.PerluKalibrasi {
			t.Fatal("HasilItem.PerluKalibrasi harus true bila ada kriteria selisih > 20")
		}
	})

	t.Run("draf tidak dihitung", func(t *testing.T) {
		d := siapkanData(t, db, 2)
		if err := d.kirim(db, 0, 80, 70, 90); err != nil {
			t.Fatal(err)
		}
		draf := []SkorItem{
			{KriteriaID: d.kriteria[0], Nilai: 10},
			{KriteriaID: d.kriteria[1], Nilai: 10},
			{KriteriaID: d.kriteria[2], Nilai: 10},
		}
		if _, err := NewPenilaianRepo(db).SimpanDrafTx(ctx, d.penugasan[1], d.penilai[1], "", draf); err != nil {
			t.Fatal(err)
		}
		det, err := repo.Detail(ctx, d.kode, komponenUji)
		if err != nil {
			t.Fatal(err)
		}
		if det.JumlahDikirim != 1 {
			t.Fatalf("jumlah_dikirim = %d, want 1", det.JumlahDikirim)
		}
		wantRata := []string{"80.00", "70.00", "90.00"}
		for i, k := range det.Kriteria {
			if len(k.Skor) != 1 || k.Skor[0].Penilai != d.penilai[0] || k.Selisih != 0 || k.PerluKalibrasi ||
				k.NilaiGabungan == nil || *k.NilaiGabungan != wantRata[i] {
				t.Fatalf("kriteria %d: %+v (skor draf tidak boleh ikut)", i, k)
			}
		}
		if p := det.Penilai[1]; p.StatusPenilaian != "draf" || p.NilaiTotal != nil || p.DikirimPada != nil {
			t.Fatalf("penilai berdraf salah: %+v", p)
		}
		if p := det.Penilai[0]; p.StatusPenilaian != "dikirim" || p.NilaiTotal == nil {
			t.Fatalf("penilai terkirim salah: %+v", p)
		}
	})

	t.Run("belum ada yang menilai", func(t *testing.T) {
		d := siapkanData(t, db, 2)
		det, err := repo.Detail(ctx, d.kode, komponenUji)
		if err != nil {
			t.Fatal(err)
		}
		for i, k := range det.Kriteria {
			if k.Skor == nil || len(k.Skor) != 0 || k.NilaiGabungan != nil || k.Selisih != 0 || k.PerluKalibrasi {
				t.Fatalf("kriteria %d seharusnya kosong: %+v", i, k)
			}
		}
		for j, p := range det.Penilai {
			if p.StatusPenilaian != "belum_dinilai" || p.NilaiTotal != nil || p.DikirimPada != nil {
				t.Fatalf("penilai %d salah: %+v", j, p)
			}
		}
	})

	t.Run("tidak ditemukan", func(t *testing.T) {
		d := siapkanData(t, db, 1)
		if _, err := repo.Detail(ctx, "tidak-ada", komponenUji); !errors.Is(err, ErrTidakDitemukan) {
			t.Fatalf("kelompok tak ada: err = %v", err)
		}
		if _, err := repo.Detail(ctx, d.kode, "komponen-tidak-ada"); !errors.Is(err, ErrTidakDitemukan) {
			t.Fatalf("komponen tak ada: err = %v", err)
		}
	})
}
