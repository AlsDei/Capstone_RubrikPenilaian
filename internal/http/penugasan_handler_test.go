package http

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/repository"
	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/service"
)

// Memakai fakePinger (health_test.go), rahasiaTes dan tokenTes (audit_handler_test.go).

type fakePenugasanSvc struct {
	aktor      string
	masukan    repository.PenugasanBaru
	hapusID    int64
	kelompok   string
	komponen   string
	halaman    int
	perHalaman int
	daftar     []repository.Penugasan
	total      int
	err        error
}

func (f *fakePenugasanSvc) Tambah(_ context.Context, aktor string, in repository.PenugasanBaru) (*repository.Penugasan, error) {
	f.aktor, f.masukan = aktor, in
	if f.err != nil {
		return nil, f.err
	}
	return &repository.Penugasan{
		ID: 7, Penilai: in.Penilai, NamaPenilai: "Dosen Uji", PeranPenilai: "dosen",
		KodeKelompok: in.KodeKelompok, Komponen: in.Komponen,
		StatusPenilaian: "belum_dinilai", DibuatPada: time.Now(),
	}, nil
}

func (f *fakePenugasanSvc) Hapus(_ context.Context, aktor string, id int64) error {
	f.aktor, f.hapusID = aktor, id
	return f.err
}

func (f *fakePenugasanSvc) Daftar(_ context.Context, kel, kom string, halaman, per int) ([]repository.Penugasan, int, error) {
	f.kelompok, f.komponen, f.halaman, f.perHalaman = kel, kom, halaman, per
	return f.daftar, f.total, f.err
}

func panggilPenugasan(t *testing.T, f *fakePenugasanSvc, peran, method, url, body string) *httptest.ResponseRecorder {
	t.Helper()
	router := NewRouter(fakePinger{}, nil, rahasiaTes, NewPenugasanHandler(f).Rute)
	var rd io.Reader
	if body != "" {
		rd = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, url, rd)
	if peran != "" {
		req.Header.Set("Authorization", "Bearer "+tokenTes(t, peran))
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func kodeGalat(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var out struct {
		Error struct {
			Kode   string            `json:"kode"`
			Detail map[string]string `json:"detail"`
		} `json:"error"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&out); err != nil {
		t.Fatalf("body bukan format error: %v", err)
	}
	return out.Error.Kode
}

const bodyPenugasan = `{"penilai":"DSN01","kode_kelompok":"CP-2026-1-01","komponen":"user-requirement"}`

func TestPenugasanHanyaKoordinator(t *testing.T) {
	endpoint := []struct {
		nama, method, url, body string
		sukses                  int
	}{
		{"POST", http.MethodPost, "/api/v1/penugasan", bodyPenugasan, http.StatusCreated},
		{"GET", http.MethodGet, "/api/v1/penugasan", "", http.StatusOK},
		{"DELETE", http.MethodDelete, "/api/v1/penugasan/7", "", http.StatusNoContent},
	}
	peran := []struct {
		nama string
		want func(sukses int) int
	}{
		{"", func(int) int { return http.StatusUnauthorized }},
		{"mahasiswa", func(int) int { return http.StatusForbidden }},
		{"dosen", func(int) int { return http.StatusForbidden }},
		{"mitra", func(int) int { return http.StatusForbidden }},
		{"koordinator", func(s int) int { return s }},
	}
	for _, e := range endpoint {
		for _, p := range peran {
			t.Run(e.nama+" peran="+p.nama, func(t *testing.T) {
				rec := panggilPenugasan(t, &fakePenugasanSvc{}, p.nama, e.method, e.url, e.body)
				if want := p.want(e.sukses); rec.Code != want {
					t.Fatalf("status = %d, want %d", rec.Code, want)
				}
			})
		}
	}
}

func TestPenugasanTambahSukses(t *testing.T) {
	f := &fakePenugasanSvc{}
	rec := panggilPenugasan(t, f, "koordinator", http.MethodPost, "/api/v1/penugasan", bodyPenugasan)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201", rec.Code)
	}
	want := repository.PenugasanBaru{Penilai: "DSN01", KodeKelompok: "CP-2026-1-01", Komponen: "user-requirement"}
	if f.masukan != want || f.aktor != "U1" {
		t.Fatalf("masukan=%+v aktor=%q", f.masukan, f.aktor)
	}
	var out map[string]any
	if err := json.NewDecoder(rec.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"id", "penilai", "peran_penilai", "kode_kelompok", "komponen", "status_penilaian", "dibuat_pada"} {
		if _, ada := out[k]; !ada {
			t.Errorf("field %q tidak ada pada respons: %v", k, out)
		}
	}
}

func TestPenugasanTambahBodyRusak(t *testing.T) {
	for nama, body := range map[string]string{
		"json rusak":        `{"penilai":`,
		"body kosong":       ``,
		"field tak dikenal": `{"penilai":"D","kode_kelompok":"K","komponen":"c","peran":"dosen"}`,
		"tipe salah":        `{"penilai":123,"kode_kelompok":"K","komponen":"c"}`,
	} {
		t.Run(nama, func(t *testing.T) {
			rec := panggilPenugasan(t, &fakePenugasanSvc{}, "koordinator", http.MethodPost, "/api/v1/penugasan", body)
			if rec.Code != http.StatusBadRequest || kodeGalat(t, rec) != "PERMINTAAN_RUSAK" {
				t.Fatalf("status = %d, want 400 PERMINTAAN_RUSAK", rec.Code)
			}
		})
	}
}

func TestPenugasanPemetaanGalat(t *testing.T) {
	tests := []struct {
		nama   string
		err    error
		method string
		url    string
		status int
		kode   string
	}{
		{"validasi", &service.ValidasiPenugasanError{Detail: map[string]string{"penilai": "wajib diisi"}}, http.MethodPost, "/api/v1/penugasan", 422, "VALIDASI_GAGAL"},
		{"referensi tidak ada", service.ErrDataPenugasanTidakAda, http.MethodPost, "/api/v1/penugasan", 404, "TIDAK_DITEMUKAN"},
		{"maksimal", service.ErrPenilaiMaksimal, http.MethodPost, "/api/v1/penugasan", 409, "PENILAI_MAKSIMAL"},
		{"duplikat", service.ErrPenugasanDuplikat, http.MethodPost, "/api/v1/penugasan", 409, "PENUGASAN_DUPLIKAT"},
		{"terkunci tambah", service.ErrNilaiTerkunci, http.MethodPost, "/api/v1/penugasan", 409, "NILAI_TERKUNCI"},
		{"sedang diproses", service.ErrSedangDiproses, http.MethodPost, "/api/v1/penugasan", 409, "SEDANG_DIPROSES"},
		{"galat server", errors.New("db mati"), http.MethodPost, "/api/v1/penugasan", 500, "KESALAHAN_SERVER"},
		{"hapus tidak ada", service.ErrPenugasanTidakAda, http.MethodDelete, "/api/v1/penugasan/7", 404, "TIDAK_DITEMUKAN"},
		{"hapus sudah dinilai", service.ErrPenugasanSudahDinilai, http.MethodDelete, "/api/v1/penugasan/7", 409, "PENUGASAN_SUDAH_DINILAI"},
		{"hapus terkunci", service.ErrNilaiTerkunci, http.MethodDelete, "/api/v1/penugasan/7", 409, "NILAI_TERKUNCI"},
		{"daftar galat server", errors.New("db mati"), http.MethodGet, "/api/v1/penugasan", 500, "KESALAHAN_SERVER"},
	}
	for _, tc := range tests {
		t.Run(tc.nama, func(t *testing.T) {
			body := ""
			if tc.method == http.MethodPost {
				body = bodyPenugasan
			}
			rec := panggilPenugasan(t, &fakePenugasanSvc{err: tc.err}, "koordinator", tc.method, tc.url, body)
			if rec.Code != tc.status {
				t.Fatalf("status = %d, want %d", rec.Code, tc.status)
			}
			if got := kodeGalat(t, rec); got != tc.kode {
				t.Fatalf("kode = %q, want %q", got, tc.kode)
			}
		})
	}
}

func TestPenugasanValidasiMembawaDetail(t *testing.T) {
	f := &fakePenugasanSvc{err: &service.ValidasiPenugasanError{Detail: map[string]string{"penilai": "wajib diisi"}}}
	rec := panggilPenugasan(t, f, "koordinator", http.MethodPost, "/api/v1/penugasan", bodyPenugasan)
	var out struct {
		Error struct {
			Detail map[string]string `json:"detail"`
		} `json:"error"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if out.Error.Detail["penilai"] != "wajib diisi" {
		t.Fatalf("detail = %v", out.Error.Detail)
	}
}

func TestPenugasanHapus(t *testing.T) {
	f := &fakePenugasanSvc{}
	rec := panggilPenugasan(t, f, "koordinator", http.MethodDelete, "/api/v1/penugasan/42", "")
	if rec.Code != http.StatusNoContent || f.hapusID != 42 || rec.Body.Len() != 0 {
		t.Fatalf("status=%d id=%d body=%q", rec.Code, f.hapusID, rec.Body.String())
	}
	for _, id := range []string{"abc", "0", "-5"} {
		rec := panggilPenugasan(t, &fakePenugasanSvc{}, "koordinator", http.MethodDelete, "/api/v1/penugasan/"+id, "")
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("id %q: status = %d, want 400", id, rec.Code)
		}
	}
}

func TestPenugasanDaftar(t *testing.T) {
	f := &fakePenugasanSvc{}
	rec := panggilPenugasan(t, f, "koordinator", http.MethodGet, "/api/v1/penugasan", "")
	var out map[string]json.RawMessage
	_ = json.NewDecoder(rec.Body).Decode(&out)
	if string(out["data"]) != "[]" {
		t.Fatalf("data = %s, want []", out["data"])
	}
	if f.halaman != 1 || f.perHalaman != 20 {
		t.Fatalf("bawaan salah: halaman=%d per_halaman=%d", f.halaman, f.perHalaman)
	}

	f = &fakePenugasanSvc{total: 1, daftar: []repository.Penugasan{{ID: 1, Penilai: "DSN01"}}}
	rec = panggilPenugasan(t, f, "koordinator", http.MethodGet,
		"/api/v1/penugasan?kode_kelompok=CP-2026-1-01&komponen=laporan-akhir&halaman=2&per_halaman=5", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if f.kelompok != "CP-2026-1-01" || f.komponen != "laporan-akhir" || f.halaman != 2 || f.perHalaman != 5 {
		t.Fatalf("parameter salah: %+v", f)
	}

	for _, q := range []string{"halaman=0", "halaman=abc", "per_halaman=0", "per_halaman=101"} {
		rec := panggilPenugasan(t, &fakePenugasanSvc{}, "koordinator", http.MethodGet, "/api/v1/penugasan?"+q, "")
		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("%s: status = %d, want 422", q, rec.Code)
		}
	}
}
