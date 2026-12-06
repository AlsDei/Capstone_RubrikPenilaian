package repository

import (
	"context"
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
