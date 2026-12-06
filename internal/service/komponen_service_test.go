package service

import (
	"context"
	"errors"
	"testing"

	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/repository"
)

type fakeKomponenRepo struct {
	limit  int
	offset int
	data   []repository.KomponenItem
	total  int
	err    error

	gantiMasuk   []repository.KomponenMasuk
	gantiPanggil int
	gantiHasil   []repository.KomponenItem
	gantiErr     error
}

func (f *fakeKomponenRepo) Ganti(_ context.Context, daftar []repository.KomponenMasuk) ([]repository.KomponenItem, error) {
	f.gantiPanggil++
	f.gantiMasuk = daftar
	return f.gantiHasil, f.gantiErr
}

func (f *fakeKomponenRepo) Daftar(_ context.Context, limit, offset int) ([]repository.KomponenItem, int, error) {
	f.limit, f.offset = limit, offset
	return f.data, f.total, f.err
}

func TestKomponenDaftarOffset(t *testing.T) {
	tests := []struct {
		halaman, perHalaman int
		limit, offset       int
	}{
		{1, 20, 20, 0},
		{2, 20, 20, 20},
		{3, 5, 5, 10},
		{1, 100, 100, 0},
	}
	for _, tc := range tests {
		f := &fakeKomponenRepo{}
		if _, _, err := NewKomponenService(f).Daftar(context.Background(), tc.halaman, tc.perHalaman); err != nil {
			t.Fatal(err)
		}
		if f.limit != tc.limit || f.offset != tc.offset {
			t.Fatalf("halaman=%d per=%d: limit=%d offset=%d", tc.halaman, tc.perHalaman, f.limit, f.offset)
		}
	}
}

func TestKomponenDaftarMeneruskanHasilDanGalat(t *testing.T) {
	f := &fakeKomponenRepo{data: []repository.KomponenItem{{Kode: "k1"}}, total: 4}
	data, total, err := NewKomponenService(f).Daftar(context.Background(), 1, 20)
	if err != nil || total != 4 || len(data) != 1 {
		t.Fatalf("data=%v total=%d err=%v", data, total, err)
	}

	boom := errors.New("db mati")
	if _, _, err := NewKomponenService(&fakeKomponenRepo{err: boom}).Daftar(context.Background(), 1, 20); !errors.Is(err, boom) {
		t.Fatalf("err = %v, want galat diteruskan", err)
	}
}

func komponenSah() []repository.KomponenMasuk {
	return []repository.KomponenMasuk{
		{Kode: "k1", Nama: "Komponen 1", RubrikID: 1, BobotKomponen: 60},
		{Kode: "k2", Nama: "Komponen 2", RubrikID: 2, BobotKomponen: 40},
	}
}

func TestKomponenGantiJumlahBobotHarus100(t *testing.T) {
	for _, tc := range []struct {
		bobot   []int
		diTolak bool
	}{
		{[]int{60, 39}, true},
		{[]int{60, 40}, false},
		{[]int{60, 41}, true},
		{[]int{100}, false},
		{[]int{25, 25, 25, 25}, false},
	} {
		var in []repository.KomponenMasuk
		for i, b := range tc.bobot {
			in = append(in, repository.KomponenMasuk{Kode: string(rune('a' + i)), Nama: "N", RubrikID: 1, BobotKomponen: b})
		}
		f := &fakeKomponenRepo{}
		_, err := NewKomponenService(f).Ganti(context.Background(), in)
		var ve *ValidasiError
		if tc.diTolak {
			if !errors.As(err, &ve) || ve.Detail["komponen"] == "" || f.gantiPanggil != 0 {
				t.Fatalf("bobot %v: err=%v panggil=%d, want 422 tanpa memanggil repo", tc.bobot, err, f.gantiPanggil)
			}
		} else if err != nil || f.gantiPanggil != 1 {
			t.Fatalf("bobot %v: err=%v panggil=%d, want sukses", tc.bobot, err, f.gantiPanggil)
		}
	}
}

func TestKomponenGantiValidasiField(t *testing.T) {
	ubah := func(f func(k []repository.KomponenMasuk)) []repository.KomponenMasuk {
		k := komponenSah()
		f(k)
		return k
	}
	for _, tc := range []struct {
		nama  string
		in    []repository.KomponenMasuk
		field string
	}{
		{"kosong", nil, "komponen"},
		{"kode kosong", ubah(func(k []repository.KomponenMasuk) { k[0].Kode = " " }), "komponen[0].kode"},
		{"kode kembar", ubah(func(k []repository.KomponenMasuk) { k[1].Kode = "k1" }), "komponen[1].kode"},
		{"nama kosong", ubah(func(k []repository.KomponenMasuk) { k[0].Nama = "" }), "komponen[0].nama"},
		{"rubrik kosong", ubah(func(k []repository.KomponenMasuk) { k[1].RubrikID = 0 }), "komponen[1].rubrik_id"},
		{"bobot nol", ubah(func(k []repository.KomponenMasuk) { k[0].BobotKomponen = 0 }), "komponen[0].bobot_komponen"},
		{"bobot 101", ubah(func(k []repository.KomponenMasuk) { k[0].BobotKomponen = 101 }), "komponen[0].bobot_komponen"},
	} {
		t.Run(tc.nama, func(t *testing.T) {
			f := &fakeKomponenRepo{}
			_, err := NewKomponenService(f).Ganti(context.Background(), tc.in)
			var ve *ValidasiError
			if !errors.As(err, &ve) || ve.Detail[tc.field] == "" || f.gantiPanggil != 0 {
				t.Fatalf("err=%v, want detail untuk %q dan repo tidak dipanggil", err, tc.field)
			}
		})
	}
}

func TestKomponenGantiMeneruskanHasilDanMemetakanGalat(t *testing.T) {
	f := &fakeKomponenRepo{gantiHasil: []repository.KomponenItem{{Kode: "k1"}}}
	hasil, err := NewKomponenService(f).Ganti(context.Background(), komponenSah())
	if err != nil || len(hasil) != 1 || len(f.gantiMasuk) != 2 {
		t.Fatalf("hasil=%v err=%v masuk=%v", hasil, err, f.gantiMasuk)
	}

	for _, tc := range []struct{ repoErr, want error }{
		{repository.ErrTidakDitemukan, ErrRubrikTidakAda},
		{repository.ErrKomponenTerpakai, ErrKomponenTerpakai},
	} {
		_, err := NewKomponenService(&fakeKomponenRepo{gantiErr: tc.repoErr}).Ganti(context.Background(), komponenSah())
		if !errors.Is(err, tc.want) {
			t.Fatalf("err = %v, want %v", err, tc.want)
		}
	}
	boom := errors.New("db mati")
	if _, err := NewKomponenService(&fakeKomponenRepo{gantiErr: boom}).Ganti(context.Background(), komponenSah()); !errors.Is(err, boom) {
		t.Fatalf("err = %v", err)
	}
}
