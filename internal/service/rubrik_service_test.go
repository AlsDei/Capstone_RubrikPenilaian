package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/repository"
)

type fakeRubrikRepo struct {
	masuk     repository.RubrikMasuk
	id        int64
	dipanggil int
	err       error
	hasil     *repository.RubrikDetail
}

func (f *fakeRubrikRepo) Buat(_ context.Context, in repository.RubrikMasuk) (*repository.RubrikDetail, error) {
	f.dipanggil++
	f.masuk = in
	return f.hasil, f.err
}
func (f *fakeRubrikRepo) Daftar(_ context.Context, limit, offset int) ([]repository.RubrikRingkas, int, error) {
	f.dipanggil++
	f.id = int64(limit*1000 + offset)
	return nil, 0, f.err
}
func (f *fakeRubrikRepo) Detail(_ context.Context, id int64) (*repository.RubrikDetail, error) {
	f.dipanggil++
	f.id = id
	return f.hasil, f.err
}
func (f *fakeRubrikRepo) Ubah(_ context.Context, id int64, in repository.RubrikMasuk) (*repository.RubrikDetail, error) {
	f.dipanggil++
	f.id, f.masuk = id, in
	return f.hasil, f.err
}
func (f *fakeRubrikRepo) BuatVersi(_ context.Context, id int64) (*repository.RubrikDetail, error) {
	f.dipanggil++
	f.id = id
	return f.hasil, f.err
}
func (f *fakeRubrikRepo) Hapus(_ context.Context, id int64) error {
	f.dipanggil++
	f.id = id
	return f.err
}

func rubrikSah() repository.RubrikMasuk {
	return repository.RubrikMasuk{
		Kode: "rubrik-baru", Nama: "Rubrik Baru",
		Kriteria: []repository.KriteriaMasuk{
			{Nama: "A", Bobot: 60, CPMK: 1},
			{Nama: "B", Bobot: 40, CPMK: 2, Deskripsi: "uraian"},
		},
	}
}

func detailValidasi(t *testing.T, err error) map[string]string {
	t.Helper()
	var ve *ValidasiError
	if !errors.As(err, &ve) {
		t.Fatalf("err = %v, want *ValidasiError", err)
	}
	return ve.Detail
}

// AC-1: jumlah bobot 99 dan 101 ditolak, 100 diterima.
func TestRubrikJumlahBobotHarus100(t *testing.T) {
	for _, tc := range []struct {
		nama    string
		bobot   []int
		diTolak bool
	}{
		{"99", []int{60, 39}, true},
		{"100", []int{60, 40}, false},
		{"101", []int{60, 41}, true},
		{"satu kriteria 100", []int{100}, false},
		{"tiga kriteria 100", []int{33, 33, 34}, false},
	} {
		t.Run(tc.nama, func(t *testing.T) {
			in := repository.RubrikMasuk{Kode: "rubrik-baru", Nama: "R"}
			for i, b := range tc.bobot {
				in.Kriteria = append(in.Kriteria, repository.KriteriaMasuk{Nama: string(rune('A' + i)), Bobot: b, CPMK: 1})
			}
			f := &fakeRubrikRepo{hasil: &repository.RubrikDetail{}}
			_, err := NewRubrikService(f).Buat(context.Background(), in)
			if tc.diTolak {
				if d := detailValidasi(t, err); d["kriteria"] == "" || f.dipanggil != 0 {
					t.Fatalf("detail=%v repo dipanggil=%d, want pesan kriteria dan repo tidak dipanggil", d, f.dipanggil)
				}
				return
			}
			if err != nil || f.dipanggil != 1 {
				t.Fatalf("err=%v dipanggil=%d, want sukses", err, f.dipanggil)
			}
		})
	}
}

func TestRubrikValidasiField(t *testing.T) {
	ubah := func(f func(r *repository.RubrikMasuk)) repository.RubrikMasuk {
		r := rubrikSah()
		f(&r)
		return r
	}
	banyak := make([]repository.KriteriaMasuk, 21)
	for i := range banyak {
		banyak[i] = repository.KriteriaMasuk{Nama: strings.Repeat("k", i+1), Bobot: 1, CPMK: 1}
	}
	for _, tc := range []struct {
		nama  string
		in    repository.RubrikMasuk
		field string
	}{
		{"kode huruf besar", ubah(func(r *repository.RubrikMasuk) { r.Kode = "Rubrik" }), "kode"},
		{"kode terlalu pendek", ubah(func(r *repository.RubrikMasuk) { r.Kode = "ab" }), "kode"},
		{"kode terlalu panjang", ubah(func(r *repository.RubrikMasuk) { r.Kode = strings.Repeat("a", 33) }), "kode"},
		{"kode spasi", ubah(func(r *repository.RubrikMasuk) { r.Kode = "ru brik" }), "kode"},
		{"nama kosong", ubah(func(r *repository.RubrikMasuk) { r.Nama = "   " }), "nama"},
		{"tanpa kriteria", ubah(func(r *repository.RubrikMasuk) { r.Kriteria = nil }), "kriteria"},
		{"21 kriteria", ubah(func(r *repository.RubrikMasuk) { r.Kriteria = banyak }), "kriteria"},
		{"nama kriteria kosong", ubah(func(r *repository.RubrikMasuk) { r.Kriteria[0].Nama = "" }), "kriteria[0].nama"},
		{"nama kriteria kembar", ubah(func(r *repository.RubrikMasuk) { r.Kriteria[1].Nama = " A " }), "kriteria[1].nama"},
		{"bobot nol", ubah(func(r *repository.RubrikMasuk) { r.Kriteria[0].Bobot = 0 }), "kriteria[0].bobot"},
		{"bobot 101", ubah(func(r *repository.RubrikMasuk) { r.Kriteria[0].Bobot = 101 }), "kriteria[0].bobot"},
		{"cpmk kosong", ubah(func(r *repository.RubrikMasuk) { r.Kriteria[1].CPMK = 0 }), "kriteria[1].cpmk"},
		{"cpmk melewati batas kolom INT", ubah(func(r *repository.RubrikMasuk) { r.Kriteria[0].CPMK = 3_000_000_000 }), "kriteria[0].cpmk"},
		{"cpmk negatif", ubah(func(r *repository.RubrikMasuk) { r.Kriteria[1].CPMK = -1 }), "kriteria[1].cpmk"},
	} {
		t.Run(tc.nama, func(t *testing.T) {
			f := &fakeRubrikRepo{}
			_, err := NewRubrikService(f).Buat(context.Background(), tc.in)
			d := detailValidasi(t, err)
			if d[tc.field] == "" {
				t.Fatalf("detail = %v, want ada pesan untuk %q", d, tc.field)
			}
			if f.dipanggil != 0 {
				t.Fatal("repo tidak boleh dipanggil saat validasi gagal")
			}
		})
	}
}

func TestRubrikMasukanDirapikanDanTidakMengubahAsli(t *testing.T) {
	asli := rubrikSah()
	asli.Nama = "  Rubrik Baru  "
	asli.Kriteria[0].Nama = "  A  "
	f := &fakeRubrikRepo{hasil: &repository.RubrikDetail{}}
	if _, err := NewRubrikService(f).Buat(context.Background(), asli); err != nil {
		t.Fatal(err)
	}
	if f.masuk.Nama != "Rubrik Baru" || f.masuk.Kriteria[0].Nama != "A" {
		t.Fatalf("teks tidak di-trim: %+v", f.masuk)
	}
	if asli.Kriteria[0].Nama != "  A  " {
		t.Fatal("slice masukan pemanggil tidak boleh diubah")
	}
}

func TestRubrikPemetaanGalat(t *testing.T) {
	for _, tc := range []struct {
		repoErr error
		want    error
	}{
		{repository.ErrTidakDitemukan, ErrRubrikTidakAda},
		{repository.ErrKodeRubrikAda, ErrKodeRubrikSudahAda},
		{repository.ErrRubrikTerkunci, ErrRubrikTerkunci},
		{repository.ErrRubrikDipakai, ErrRubrikDipakai},
	} {
		svc := NewRubrikService(&fakeRubrikRepo{err: tc.repoErr})
		if _, err := svc.Buat(context.Background(), rubrikSah()); !errors.Is(err, tc.want) {
			t.Errorf("Buat: err = %v, want %v", err, tc.want)
		}
		if _, err := svc.Ubah(context.Background(), 1, rubrikSah()); !errors.Is(err, tc.want) {
			t.Errorf("Ubah: err = %v, want %v", err, tc.want)
		}
		if _, err := svc.Detail(context.Background(), 1); !errors.Is(err, tc.want) {
			t.Errorf("Detail: err = %v, want %v", err, tc.want)
		}
		if _, err := svc.BuatVersi(context.Background(), 1); !errors.Is(err, tc.want) {
			t.Errorf("BuatVersi: err = %v, want %v", err, tc.want)
		}
	}

	t.Run("kode berubah pada PUT menjadi 422 pada field kode", func(t *testing.T) {
		svc := NewRubrikService(&fakeRubrikRepo{err: repository.ErrKodeRubrikBerubah})
		_, err := svc.Ubah(context.Background(), 1, rubrikSah())
		if d := detailValidasi(t, err); d["kode"] == "" {
			t.Fatalf("detail = %v", d)
		}
	})

	t.Run("galat lain diteruskan", func(t *testing.T) {
		boom := errors.New("db mati")
		if _, err := NewRubrikService(&fakeRubrikRepo{err: boom}).Buat(context.Background(), rubrikSah()); !errors.Is(err, boom) {
			t.Fatalf("err = %v", err)
		}
	})
}

func TestRubrikDaftarOffset(t *testing.T) {
	f := &fakeRubrikRepo{}
	if _, _, err := NewRubrikService(f).Daftar(context.Background(), 3, 5); err != nil {
		t.Fatal(err)
	}
	if f.id != 5*1000+10 { // limit 5, offset 10
		t.Fatalf("limit/offset salah: %d", f.id)
	}
}

func TestRubrikHapusPetaGalat(t *testing.T) {
	for _, tc := range []struct{ repoErr, want error }{
		{nil, nil},
		{repository.ErrTidakDitemukan, ErrRubrikTidakAda},
		{repository.ErrRubrikTerkunci, ErrRubrikTerkunci},
		{repository.ErrRubrikDipakai, ErrRubrikDipakai},
	} {
		if err := NewRubrikService(&fakeRubrikRepo{err: tc.repoErr}).Hapus(context.Background(), 1); !errors.Is(err, tc.want) {
			t.Errorf("Hapus: err = %v, want %v", err, tc.want)
		}
	}
}
