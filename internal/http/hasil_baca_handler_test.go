package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/repository"
	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/service"
)

type fakeHasilBaca struct {
	dipanggil           bool
	kode, komponen      string
	halaman, perHalaman int
	data                []repository.HasilItem
	total               int
	detail              *repository.HasilDetail
	kodeDetail          string
	komponenDetail      string
	err                 error
}

func (f *fakeHasilBaca) Daftar(_ context.Context, kode, komponen string, halaman, perHalaman int) ([]repository.HasilItem, int, error) {
	f.dipanggil = true
	f.kode, f.komponen, f.halaman, f.perHalaman = kode, komponen, halaman, perHalaman
	return f.data, f.total, f.err
}

func (f *fakeHasilBaca) Detail(_ context.Context, kode, komponen string) (*repository.HasilDetail, error) {
	f.dipanggil = true
	f.kodeDetail, f.komponenDetail = kode, komponen
	return f.detail, f.err
}

func panggilDaftarHasil(t *testing.T, f *fakeHasilBaca, peran, query string) *httptest.ResponseRecorder {
	t.Helper()
	router := NewRouter(fakePinger{}, nil, rahasiaTes, NewHasilBacaHandler(f).Rute)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/hasil"+query, nil)
	if peran != "" {
		req.Header.Set("Authorization", "Bearer "+tokenTes(t, peran))
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestDaftarHasilHanyaKoordinator(t *testing.T) {
	for _, tc := range []struct {
		peran string
		want  int
	}{
		{"", http.StatusUnauthorized},
		{"mahasiswa", http.StatusForbidden},
		{"dosen", http.StatusForbidden},
		{"mitra", http.StatusForbidden},
		{"koordinator", http.StatusOK},
	} {
		t.Run("peran="+tc.peran, func(t *testing.T) {
			f := &fakeHasilBaca{}
			if rec := panggilDaftarHasil(t, f, tc.peran, ""); rec.Code != tc.want {
				t.Fatalf("status = %d, want %d", rec.Code, tc.want)
			}
		})
	}
}

func TestDaftarHasilParameter(t *testing.T) {
	t.Run("default", func(t *testing.T) {
		f := &fakeHasilBaca{}
		panggilDaftarHasil(t, f, "koordinator", "")
		if f.halaman != 1 || f.perHalaman != 20 || f.kode != "" || f.komponen != "" {
			t.Fatalf("argumen = %+v", f)
		}
	})
	t.Run("filter dan paginasi diteruskan", func(t *testing.T) {
		f := &fakeHasilBaca{}
		rec := panggilDaftarHasil(t, f, "koordinator",
			"?kode_kelompok=CP-2026-1-01&komponen=user-requirement&halaman=2&per_halaman=5")
		if rec.Code != http.StatusOK || f.kode != "CP-2026-1-01" || f.komponen != "user-requirement" ||
			f.halaman != 2 || f.perHalaman != 5 {
			t.Fatalf("status=%d argumen=%+v", rec.Code, f)
		}
	})
	t.Run("injeksi diteruskan apa adanya sebagai nilai biasa", func(t *testing.T) {
		f := &fakeHasilBaca{}
		rec := panggilDaftarHasil(t, f, "koordinator", "?kode_kelompok=%27%20OR%201%3D1%20--")
		if rec.Code != http.StatusOK || f.kode != "' OR 1=1 --" {
			t.Fatalf("status=%d kode=%q", rec.Code, f.kode)
		}
	})
}

func TestDaftarHasilValidasi(t *testing.T) {
	for _, query := range []string{
		"?halaman=0", "?halaman=-1", "?halaman=abc", "?halaman=1.5",
		"?per_halaman=0", "?per_halaman=101", "?per_halaman=abc",
	} {
		t.Run(query, func(t *testing.T) {
			f := &fakeHasilBaca{}
			rec := panggilDaftarHasil(t, f, "koordinator", query)
			if rec.Code != http.StatusUnprocessableEntity || kodeGalatHasil(t, rec) != "VALIDASI_GAGAL" || f.dipanggil {
				t.Fatalf("status = %d dipanggil=%v, want 422 dan service tidak dipanggil", rec.Code, f.dipanggil)
			}
		})
	}
}

func TestDaftarHasilBentukRespons(t *testing.T) {
	t.Run("kosong berupa array bukan null", func(t *testing.T) {
		f := &fakeHasilBaca{}
		rec := panggilDaftarHasil(t, f, "koordinator", "")
		var out map[string]any
		if err := json.NewDecoder(rec.Body).Decode(&out); err != nil {
			t.Fatal(err)
		}
		data, ok := out["data"].([]any)
		if !ok || len(data) != 0 {
			t.Fatalf("data = %#v, want []", out["data"])
		}
		if out["halaman"] != float64(1) || out["per_halaman"] != float64(20) || out["total"] != float64(0) {
			t.Fatalf("respons salah: %v", out)
		}
	})
	t.Run("isi item", func(t *testing.T) {
		nilai := "81.50"
		f := &fakeHasilBaca{total: 1, data: []repository.HasilItem{{
			KodeKelompok: "CP-2026-1-01", Komponen: "user-requirement", Status: "final",
			NilaiGabungan: &nilai, JumlahPenugasan: 2, JumlahDikirim: 2,
		}}}
		rec := panggilDaftarHasil(t, f, "koordinator", "")
		var out struct {
			Data []map[string]any `json:"data"`
		}
		if err := json.NewDecoder(rec.Body).Decode(&out); err != nil || len(out.Data) != 1 {
			t.Fatalf("err=%v len=%d", err, len(out.Data))
		}
		it := out.Data[0]
		if it["status"] != "final" || it["nilai_gabungan"] != "81.50" || it["perlu_kalibrasi"] != false ||
			it["jumlah_penugasan"] != float64(2) || it["jumlah_dikirim"] != float64(2) {
			t.Fatalf("item salah: %v", it)
		}
	})
}

func TestDaftarHasilGalatServer(t *testing.T) {
	f := &fakeHasilBaca{err: errors.New("db mati")}
	rec := panggilDaftarHasil(t, f, "koordinator", "")
	if rec.Code != http.StatusInternalServerError || kodeGalatHasil(t, rec) != "KESALAHAN_SERVER" {
		t.Fatalf("status = %d", rec.Code)
	}
}

func panggilDetailHasil(t *testing.T, f *fakeHasilBaca, peran string) *httptest.ResponseRecorder {
	t.Helper()
	router := NewRouter(fakePinger{}, nil, rahasiaTes, NewHasilBacaHandler(f).Rute)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/hasil/CP-2026-1-01/user-requirement", nil)
	if peran != "" {
		req.Header.Set("Authorization", "Bearer "+tokenTes(t, peran))
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestDetailHasilHanyaKoordinator(t *testing.T) {
	for _, tc := range []struct {
		peran string
		want  int
	}{
		{"", http.StatusUnauthorized},
		{"mahasiswa", http.StatusForbidden},
		{"dosen", http.StatusForbidden},
		{"mitra", http.StatusForbidden},
		{"koordinator", http.StatusOK},
	} {
		t.Run("peran="+tc.peran, func(t *testing.T) {
			f := &fakeHasilBaca{detail: &repository.HasilDetail{}}
			if rec := panggilDetailHasil(t, f, tc.peran); rec.Code != tc.want {
				t.Fatalf("status = %d, want %d", rec.Code, tc.want)
			}
		})
	}
}

func TestDetailHasilBentukRespons(t *testing.T) {
	nilai := "81.50"
	total := "80.00"
	f := &fakeHasilBaca{detail: &repository.HasilDetail{
		HasilItem: repository.HasilItem{
			KodeKelompok: "CP-2026-1-01", Komponen: "user-requirement", Status: "berjalan",
			NilaiGabungan: &nilai, JumlahPenugasan: 2, JumlahDikirim: 1,
		},
		Kriteria: []repository.KriteriaHasil{{
			KriteriaID: 1, Nama: "Identifikasi", CPMK: 1, Bobot: 40, NilaiGabungan: &total, Selisih: 0,
			Skor: []repository.SkorPenilai{{Penilai: "D1", NamaPenilai: "Dosen Satu", Peran: "dosen", Nilai: 80}},
		}},
		Penilai: []repository.PenilaiHasil{
			{PenugasanID: 10, Penilai: "D1", Peran: "dosen", StatusPenilaian: "dikirim", NilaiTotal: &total},
			{PenugasanID: 11, Penilai: "M1", Peran: "mitra", StatusPenilaian: "draf"},
		},
	}}
	rec := panggilDetailHasil(t, f, "koordinator")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if f.kodeDetail != "CP-2026-1-01" || f.komponenDetail != "user-requirement" {
		t.Fatalf("path value salah: %q %q", f.kodeDetail, f.komponenDetail)
	}

	var out map[string]any
	if err := json.NewDecoder(rec.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	// bagian HasilItem harus rata di tingkat atas, bukan bersarang
	if out["status"] != "berjalan" || out["nilai_gabungan"] != "81.50" || out["jumlah_dikirim"] != float64(1) {
		t.Fatalf("bagian HasilItem tidak rata: %v", out)
	}
	kriteria, _ := out["kriteria"].([]any)
	penilai, _ := out["penilai"].([]any)
	if len(kriteria) != 1 || len(penilai) != 2 {
		t.Fatalf("kriteria=%d penilai=%d", len(kriteria), len(penilai))
	}
	k := kriteria[0].(map[string]any)
	if k["nilai_gabungan"] != "80.00" || k["selisih"] != float64(0) || k["perlu_kalibrasi"] != false {
		t.Fatalf("kriteria salah: %v", k)
	}
	skor := k["skor"].([]any)[0].(map[string]any)
	if skor["penilai"] != "D1" || skor["nama_penilai"] != "Dosen Satu" || skor["nilai"] != float64(80) {
		t.Fatalf("skor salah: %v", skor)
	}
	if p := penilai[0].(map[string]any); p["nilai_total"] != "80.00" || p["status_penilaian"] != "dikirim" {
		t.Fatalf("penilai terkirim salah: %v", p)
	}
	if p := penilai[1].(map[string]any); p["nilai_total"] != nil || p["dikirim_pada"] != nil {
		t.Fatalf("penilai berdraf harus null: %v", p)
	}
}

func TestDetailHasilGalat(t *testing.T) {
	tests := []struct {
		err    error
		status int
		kode   string
	}{
		{service.ErrHasilTidakAda, http.StatusNotFound, "TIDAK_DITEMUKAN"},
		{errors.New("db mati"), http.StatusInternalServerError, "KESALAHAN_SERVER"},
	}
	for _, tc := range tests {
		t.Run(tc.kode, func(t *testing.T) {
			f := &fakeHasilBaca{err: tc.err}
			rec := panggilDetailHasil(t, f, "koordinator")
			if rec.Code != tc.status || kodeGalatHasil(t, rec) != tc.kode {
				t.Fatalf("status = %d, want %d", rec.Code, tc.status)
			}
		})
	}
}
