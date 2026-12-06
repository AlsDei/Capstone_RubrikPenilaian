package repository

import (
	"context"
	"errors"
	"testing"
)

func TestKomponenDaftar(t *testing.T) {
	db := bukaDBTes(t)
	ctx := context.Background()
	repo := NewKomponenRepo(db)

	semua, total, err := repo.Daftar(ctx, 100, 0)
	if err != nil {
		t.Fatal(err)
	}
	if total < 4 || len(semua) != total {
		t.Fatalf("total=%d len=%d, seed 900 memberi minimal 4 komponen", total, len(semua))
	}
	ditemukan := false
	for i, k := range semua {
		if i > 0 && semua[i-1].Kode >= k.Kode {
			t.Fatalf("urutan tidak naik: %s lalu %s", semua[i-1].Kode, k.Kode)
		}
		if k.Kode == komponenUji {
			ditemukan = true
			if k.Nama == "" || k.RubrikNama == "" || k.RubrikID == 0 || k.BobotKomponen != 25 {
				t.Fatalf("komponen %s tidak lengkap: %+v", k.Kode, k)
			}
		}
	}
	if !ditemukan {
		t.Fatalf("komponen %s tidak ada di hasil", komponenUji)
	}

	t.Run("paginasi", func(t *testing.T) {
		hal2, total2, err := repo.Daftar(ctx, 1, 1)
		if err != nil || total2 != total || len(hal2) != 1 || hal2[0].Kode != semua[1].Kode {
			t.Fatalf("hal2=%v total=%d err=%v", hal2, total2, err)
		}
	})

	t.Run("melewati akhir data mengembalikan array kosong bukan nil", func(t *testing.T) {
		kosong, _, err := repo.Daftar(ctx, 10, total+100)
		if err != nil || kosong == nil || len(kosong) != 0 {
			t.Fatalf("kosong=%v err=%v", kosong, err)
		}
	})
}

func daftarMasuk(t *testing.T, repo KomponenRepo) []KomponenMasuk {
	t.Helper()
	semua, _, err := repo.Daftar(context.Background(), 100, 0)
	if err != nil {
		t.Fatal(err)
	}
	m := make([]KomponenMasuk, len(semua))
	for i, k := range semua {
		m[i] = KomponenMasuk{Kode: k.Kode, Nama: k.Nama, RubrikID: k.RubrikID, BobotKomponen: k.BobotKomponen}
	}
	return m
}

// pulihkanKomponen mengembalikan daftar komponen seperti semula setelah tes yang mengubahnya.
func pulihkanKomponen(t *testing.T, repo KomponenRepo, asli []KomponenMasuk) {
	t.Helper()
	t.Cleanup(func() {
		if _, err := repo.Ganti(context.Background(), asli); err != nil {
			t.Errorf("gagal memulihkan daftar komponen: %v", err)
		}
	})
}

func TestKomponenGantiMenambahMengubahDanMenghapusYangBelumTerpakai(t *testing.T) {
	db := bukaDBTes(t)
	ctx := context.Background()
	repo := NewKomponenRepo(db)
	asli := daftarMasuk(t, repo)
	pulihkanKomponen(t, repo, asli)

	kodeBaru := "uji-" + kodeRubrikUji(t)
	if len(kodeBaru) > 60 {
		kodeBaru = kodeBaru[:60]
	}
	siapkanData(t, db, 1) // komponenUji terpakai: hanya namanya yang boleh berubah
	daftar := append([]KomponenMasuk(nil), asli...)
	for i := range daftar {
		if daftar[i].Kode == komponenUji {
			daftar[i].Nama = "Nama diubah"
		}
	}
	daftar = append(daftar, KomponenMasuk{Kode: kodeBaru, Nama: "Komponen Baru", RubrikID: asli[0].RubrikID, BobotKomponen: 10})

	hasil, err := repo.Ganti(ctx, daftar)
	if err != nil {
		t.Fatal(err)
	}
	if len(hasil) != len(daftar) {
		t.Fatalf("len hasil = %d, want %d", len(hasil), len(daftar))
	}
	var ditemukanUji, ditemukanBaru bool
	for i, k := range hasil {
		if i > 0 && hasil[i-1].Kode >= k.Kode {
			t.Fatalf("urutan tidak naik: %s lalu %s", hasil[i-1].Kode, k.Kode)
		}
		if k.RubrikNama == "" {
			t.Fatalf("rubrik_nama kosong: %+v", k)
		}
		switch k.Kode {
		case komponenUji:
			ditemukanUji = k.Nama == "Nama diubah"
		case kodeBaru:
			ditemukanBaru = k.BobotKomponen == 10 && k.Nama == "Komponen Baru"
		}
	}
	if !ditemukanUji || !ditemukanBaru {
		t.Fatalf("perubahan tidak tersimpan: uji=%v baru=%v hasil=%+v", ditemukanUji, ditemukanBaru, hasil)
	}

	t.Run("mengubah bobot komponen yang belum terpakai diperbolehkan", func(t *testing.T) {
		d2 := append([]KomponenMasuk(nil), daftar...)
		d2[len(d2)-1].BobotKomponen = 7
		hasil, err := repo.Ganti(ctx, d2)
		if err != nil {
			t.Fatal(err)
		}
		for _, x := range hasil {
			if x.Kode == kodeBaru && x.BobotKomponen != 7 {
				t.Fatalf("bobot tidak berubah: %+v", x)
			}
		}
	})

	t.Run("memindah rubrik komponen yang belum terpakai diperbolehkan", func(t *testing.T) {
		lain := asli[0].RubrikID
		for _, k := range asli {
			if k.RubrikID != lain {
				lain = k.RubrikID
				break
			}
		}
		d2 := append([]KomponenMasuk(nil), daftar...)
		d2[len(d2)-1].RubrikID = lain
		if _, err := repo.Ganti(ctx, d2); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("menghapus komponen yang belum terpakai diperbolehkan", func(t *testing.T) {
		hasil, err := repo.Ganti(ctx, asli)
		if err != nil {
			t.Fatal(err)
		}
		for _, k := range hasil {
			if k.Kode == kodeBaru {
				t.Fatalf("komponen %s masih ada setelah dihapus", kodeBaru)
			}
		}
	})
}

func TestKomponenGantiMenolakKomponenTerpakai(t *testing.T) {
	db := bukaDBTes(t)
	ctx := context.Background()
	repo := NewKomponenRepo(db)
	asli := daftarMasuk(t, repo)
	pulihkanKomponen(t, repo, asli)
	siapkanData(t, db, 1) // memastikan komponenUji punya penugasan dan hasil_komponen

	kodeBaru := "uji-" + kodeRubrikUji(t)
	if len(kodeBaru) > 60 {
		kodeBaru = kodeBaru[:60]
	}
	tambahan := KomponenMasuk{Kode: kodeBaru, Nama: "Tidak Boleh Tersimpan", RubrikID: asli[0].RubrikID, BobotKomponen: 5}
	tidakBerubah := func(t *testing.T) {
		t.Helper()
		sekarang := daftarMasuk(t, repo)
		if len(sekarang) != len(asli) {
			t.Fatalf("daftar berubah: %d komponen, semula %d", len(sekarang), len(asli))
		}
		for i := range asli {
			if sekarang[i] != asli[i] {
				t.Fatalf("komponen %s berubah: %+v, semula %+v", asli[i].Kode, sekarang[i], asli[i])
			}
		}
	}

	t.Run("menghapus komponen terpakai", func(t *testing.T) {
		var tanpa []KomponenMasuk
		for _, k := range asli {
			if k.Kode != komponenUji {
				tanpa = append(tanpa, k)
			}
		}
		// Perubahan lain di daftar yang sama harus ikut dibatalkan (atomik).
		tanpa = append(tanpa, tambahan)
		tanpa[0].BobotKomponen += 1
		if _, err := repo.Ganti(ctx, tanpa); !errors.Is(err, ErrKomponenTerpakai) {
			t.Fatalf("err = %v, want ErrKomponenTerpakai", err)
		}
		tidakBerubah(t)
	})

	t.Run("memindah rubrik komponen terpakai", func(t *testing.T) {
		d := append([]KomponenMasuk(nil), asli...)
		for i := range d {
			if d[i].Kode == komponenUji {
				for _, k := range asli {
					if k.RubrikID != d[i].RubrikID {
						d[i].RubrikID = k.RubrikID
						break
					}
				}
			}
		}
		d = append(d, tambahan)
		if _, err := repo.Ganti(ctx, d); !errors.Is(err, ErrKomponenTerpakai) {
			t.Fatalf("err = %v, want ErrKomponenTerpakai", err)
		}
		tidakBerubah(t)
	})

	t.Run("mengubah bobot komponen terpakai", func(t *testing.T) {
		d := append([]KomponenMasuk(nil), asli...)
		for i := range d {
			if d[i].Kode == komponenUji {
				d[i].BobotKomponen++
			}
		}
		d = append(d, tambahan)
		if _, err := repo.Ganti(ctx, d); !errors.Is(err, ErrKomponenTerpakai) {
			t.Fatalf("err = %v, want ErrKomponenTerpakai", err)
		}
		tidakBerubah(t)
	})

	t.Run("rubrik tidak ada", func(t *testing.T) {
		d := append(append([]KomponenMasuk(nil), asli...), KomponenMasuk{Kode: kodeBaru, Nama: "x", RubrikID: 999999999, BobotKomponen: 5})
		if _, err := repo.Ganti(ctx, d); !errors.Is(err, ErrTidakDitemukan) {
			t.Fatalf("err = %v, want ErrTidakDitemukan", err)
		}
		tidakBerubah(t)
	})
}
