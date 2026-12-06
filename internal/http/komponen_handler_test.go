package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/repository"
	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/service"
)

type fakeKomponenSvc struct {
	halaman    int
	perHalaman int
	data       []repository.KomponenItem
	total      int
	err        error
	dipanggil  bool

	gantiMasuk   []repository.KomponenMasuk
	gantiPanggil int
	gantiHasil   []repository.KomponenItem
	gantiErr     error
}

func (f *fakeKomponenSvc) Ganti(_ context.Context, daftar []repository.KomponenMasuk) ([]repository.KomponenItem, error) {
	f.gantiPanggil++
	f.gantiMasuk = daftar
	return f.gantiHasil, f.gantiErr
}

func (f *fakeKomponenSvc) Daftar(_ context.Context, halaman, perHalaman int) ([]repository.KomponenItem, int, error) {
	f.dipanggil = true
	f.halaman, f.perHalaman = halaman, perHalaman
	return f.data, f.total, f.err
}

func panggilKomponen(t *testing.T, f *fakeKomponenSvc, peran, query string) *httptest.ResponseRecorder {
	t.Helper()
	router := NewRouter(fakePinger{}, nil, rahasiaTes, NewKomponenHandler(f).Rute)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/komponen"+query, nil)
	if peran != "" {
		req.Header.Set("Authorization", "Bearer "+tokenTes(t, peran))
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestKomponenHanyaKoordinator(t *testing.T) {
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
			if rec := panggilKomponen(t, &fakeKomponenSvc{}, tc.peran, ""); rec.Code != tc.want {
				t.Fatalf("status = %d, want %d", rec.Code, tc.want)
			}
		})
	}
}

func TestKomponenParameterDanBentukRespons(t *testing.T) {
	f := &fakeKomponenSvc{total: 4, data: []repository.KomponenItem{{
		Kode: "user-requirement", Nama: "User Requirement dan Desain",
		RubrikID: 1, BobotKomponen: 25, RubrikNama: "Rubrik Asesmen 1",
	}}}
	rec := panggilKomponen(t, f, "koordinator", "?halaman=2&per_halaman=1")
	if rec.Code != http.StatusOK || f.halaman != 2 || f.perHalaman != 1 {
		t.Fatalf("status=%d halaman=%d per=%d", rec.Code, f.halaman, f.perHalaman)
	}
	var out struct {
		Data       []map[string]any `json:"data"`
		Halaman    int              `json:"halaman"`
		PerHalaman int              `json:"per_halaman"`
		Total      int              `json:"total"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if out.Halaman != 2 || out.PerHalaman != 1 || out.Total != 4 || len(out.Data) != 1 {
		t.Fatalf("respons salah: %+v", out)
	}
	it := out.Data[0]
	if it["kode"] != "user-requirement" || it["rubrik_id"] != float64(1) ||
		it["bobot_komponen"] != float64(25) || it["rubrik_nama"] != "Rubrik Asesmen 1" {
		t.Fatalf("item salah: %v", it)
	}
}

func TestKomponenBawaanDanDataKosongBerupaArray(t *testing.T) {
	f := &fakeKomponenSvc{}
	rec := panggilKomponen(t, f, "koordinator", "")
	if f.halaman != 1 || f.perHalaman != 20 {
		t.Fatalf("bawaan salah: halaman=%d per_halaman=%d", f.halaman, f.perHalaman)
	}
	var out map[string]json.RawMessage
	if err := json.NewDecoder(rec.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if string(out["data"]) != "[]" {
		t.Fatalf("data = %s, want []", out["data"])
	}
}

func TestKomponenValidasi(t *testing.T) {
	for _, q := range []string{"?halaman=0", "?halaman=abc", "?halaman=-1", "?per_halaman=0", "?per_halaman=101"} {
		t.Run(q, func(t *testing.T) {
			f := &fakeKomponenSvc{}
			rec := panggilKomponen(t, f, "koordinator", q)
			if rec.Code != http.StatusUnprocessableEntity || kodeGalat(t, rec) != "VALIDASI_GAGAL" || f.dipanggil {
				t.Fatalf("status = %d dipanggil=%v, want 422 dan service tidak dipanggil", rec.Code, f.dipanggil)
			}
		})
	}
}

func TestKomponenGalatServer(t *testing.T) {
	rec := panggilKomponen(t, &fakeKomponenSvc{err: errors.New("db mati")}, "koordinator", "")
	if rec.Code != http.StatusInternalServerError || kodeGalat(t, rec) != "KESALAHAN_SERVER" {
		t.Fatalf("status = %d", rec.Code)
	}
}

func panggilGantiKomponen(t *testing.T, f *fakeKomponenSvc, peran, body string) *httptest.ResponseRecorder {
	t.Helper()
	router := NewRouter(fakePinger{}, nil, rahasiaTes, NewKomponenHandler(f).Rute)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/komponen", strings.NewReader(body))
	if peran != "" {
		req.Header.Set("Authorization", "Bearer "+tokenTes(t, peran))
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

const bodyKomponenSah = `{"komponen":[
	{"kode":"k1","nama":"Komponen 1","rubrik_id":1,"bobot_komponen":60},
	{"kode":"k2","nama":"Komponen 2","rubrik_id":2,"bobot_komponen":40,"rubrik_nama":"dari GET, diabaikan"}]}`

func TestKomponenGantiHanyaKoordinator(t *testing.T) {
	for _, tc := range []struct {
		peran string
		want  int
	}{
		{"", 401}, {"mahasiswa", 403}, {"dosen", 403}, {"mitra", 403}, {"koordinator", 200},
	} {
		f := &fakeKomponenSvc{}
		rec := panggilGantiKomponen(t, f, tc.peran, bodyKomponenSah)
		if rec.Code != tc.want || (tc.want != 200 && f.gantiPanggil != 0) {
			t.Errorf("peran=%q: status=%d panggil=%d, want %d", tc.peran, rec.Code, f.gantiPanggil, tc.want)
		}
	}
}

func TestKomponenGantiMeneruskanDaftarDanMengembalikanSemua(t *testing.T) {
	f := &fakeKomponenSvc{gantiHasil: []repository.KomponenItem{
		{Kode: "k1", Nama: "Komponen 1", RubrikID: 1, BobotKomponen: 60, RubrikNama: "R1"},
		{Kode: "k2", Nama: "Komponen 2", RubrikID: 2, BobotKomponen: 40, RubrikNama: "R2"},
	}}
	rec := panggilGantiKomponen(t, f, "koordinator", bodyKomponenSah)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body)
	}
	if len(f.gantiMasuk) != 2 || f.gantiMasuk[1] != (repository.KomponenMasuk{Kode: "k2", Nama: "Komponen 2", RubrikID: 2, BobotKomponen: 40}) {
		t.Fatalf("masukan ke service salah: %+v", f.gantiMasuk)
	}
	var out struct {
		Data       []map[string]any `json:"data"`
		Halaman    int              `json:"halaman"`
		PerHalaman int              `json:"per_halaman"`
		Total      int              `json:"total"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if len(out.Data) != 2 || out.Halaman != 1 || out.PerHalaman != 2 || out.Total != 2 || out.Data[0]["rubrik_nama"] != "R1" {
		t.Fatalf("respons salah: %+v", out)
	}
}

func TestKomponenGantiBodyBermasalah(t *testing.T) {
	for nama, body := range map[string]string{
		"json rusak":        `{"komponen":[`,
		"field tak dikenal": `{"komponen":[],"lain":1}`,
		"field item asing":  `{"komponen":[{"kode":"k","nama":"n","rubrik_id":1,"bobot_komponen":100,"x":1}]}`,
		"tipe salah":        `{"komponen":[{"kode":"k","nama":"n","rubrik_id":"1","bobot_komponen":100}]}`,
		"bobot desimal":     `{"komponen":[{"kode":"k","nama":"n","rubrik_id":1,"bobot_komponen":99.5}]}`,
		"melebihi 1 MB":     `{"komponen":[{"kode":"k","nama":"` + strings.Repeat("x", 1<<20+10) + `"}]}`,
	} {
		f := &fakeKomponenSvc{}
		rec := panggilGantiKomponen(t, f, "koordinator", body)
		if rec.Code != http.StatusBadRequest || kodeGalat(t, rec) != "PERMINTAAN_RUSAK" || f.gantiPanggil != 0 {
			t.Errorf("%s: status=%d panggil=%d, want 400 PERMINTAAN_RUSAK", nama, rec.Code, f.gantiPanggil)
		}
	}
}

func TestKomponenGantiPemetaanGalat(t *testing.T) {
	for _, tc := range []struct {
		err    error
		status int
		kode   string
	}{
		{&service.ValidasiError{Detail: map[string]string{"komponen": "jumlah bobot_komponen harus tepat 100, saat ini 99"}}, 422, "VALIDASI_GAGAL"},
		{service.ErrRubrikTidakAda, 404, "TIDAK_DITEMUKAN"},
		{service.ErrKomponenTerpakai, 409, "KOMPONEN_TERPAKAI"},
		{errors.New("db mati"), 500, "KESALAHAN_SERVER"},
	} {
		rec := panggilGantiKomponen(t, &fakeKomponenSvc{gantiErr: tc.err}, "koordinator", bodyKomponenSah)
		if rec.Code != tc.status || kodeGalat(t, rec) != tc.kode {
			t.Errorf("err=%v: status=%d, want %d %s", tc.err, rec.Code, tc.status, tc.kode)
		}
	}
}
