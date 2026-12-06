package repository

import (
	"context"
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
