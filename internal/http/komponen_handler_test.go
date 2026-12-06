package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/repository"
)

type fakeKomponenSvc struct {
	halaman    int
	perHalaman int
	data       []repository.KomponenItem
	total      int
	err        error
	dipanggil  bool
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
