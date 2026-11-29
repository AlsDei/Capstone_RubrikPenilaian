package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/auth"
	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/repository"
	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/service"
)

type fakeAudit struct {
	param service.ParamAudit
	hasil *service.HasilAudit
	err   error
}

func (f *fakeAudit) Daftar(_ context.Context, p service.ParamAudit) (*service.HasilAudit, error) {
	f.param = p
	return f.hasil, f.err
}

var rahasiaTes = []byte("rahasia-tes-minimal-32-karakter-xx")

func tokenTes(t *testing.T, peran string) string {
	t.Helper()
	tok, err := auth.CreateToken("U1", peran, rahasiaTes, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

func panggilAudit(t *testing.T, f *fakeAudit, peran, url string) *httptest.ResponseRecorder {
	t.Helper()
	router := NewRouter(fakePinger{}, nil, rahasiaTes, NewAuditHandler(f).Rute)
	req := httptest.NewRequest(http.MethodGet, url, nil)
	if peran != "" {
		req.Header.Set("Authorization", "Bearer "+tokenTes(t, peran))
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestAuditHanyaKoordinator(t *testing.T) {
	f := &fakeAudit{hasil: &service.HasilAudit{Halaman: 1, PerHalaman: 20}}
	tests := []struct {
		peran string
		want  int
	}{
		{"", http.StatusUnauthorized},
		{"mahasiswa", http.StatusForbidden},
		{"dosen", http.StatusForbidden},
		{"mitra", http.StatusForbidden},
		{"koordinator", http.StatusOK},
	}
	for _, tc := range tests {
		t.Run("peran="+tc.peran, func(t *testing.T) {
			if rec := panggilAudit(t, f, tc.peran, "/api/v1/audit"); rec.Code != tc.want {
				t.Fatalf("status = %d, want %d", rec.Code, tc.want)
			}
		})
	}
}

func TestAuditParameterDanBentukRespons(t *testing.T) {
	kel, alasan := "CP-2026-1-01", "koreksi"
	f := &fakeAudit{hasil: &service.HasilAudit{
		Halaman: 2, PerHalaman: 5, Total: 7,
		Data: []repository.BarisAudit{
			{ID: 9, Waktu: time.Now(), Aktor: "KOOR01", Aksi: "BUKA_KEMBALI", KodeKelompok: &kel, Alasan: &alasan},
		},
	}}
	rec := panggilAudit(t, f, "koordinator", "/api/v1/audit?kode_kelompok=CP-2026-1-01&komponen=laporan-akhir&halaman=2&per_halaman=5")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	want := service.ParamAudit{KodeKelompok: "CP-2026-1-01", Komponen: "laporan-akhir", Halaman: 2, PerHalaman: 5}
	if f.param != want {
		t.Fatalf("param = %+v, want %+v", f.param, want)
	}
	var out map[string]any
	if err := json.NewDecoder(rec.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	item := out["data"].([]any)[0].(map[string]any)
	if item["nilai_lama"] != nil || item["nilai_baru"] != nil || item["komponen"] != nil {
		t.Fatalf("kolom NULL harus menjadi null: %v", item)
	}
	if item["alasan"] != "koreksi" || out["total"].(float64) != 7 {
		t.Fatalf("respons salah: %v", out)
	}
}

func TestAuditDataKosongBerupaArray(t *testing.T) {
	f := &fakeAudit{hasil: &service.HasilAudit{Halaman: 1, PerHalaman: 20}}
	rec := panggilAudit(t, f, "koordinator", "/api/v1/audit")
	var out map[string]json.RawMessage
	_ = json.NewDecoder(rec.Body).Decode(&out)
	if string(out["data"]) != "[]" {
		t.Fatalf("data = %s, want []", out["data"])
	}
	if f.param.Halaman != 1 || f.param.PerHalaman != 20 {
		t.Fatalf("bawaan salah: %+v", f.param)
	}
}

func TestAuditValidasiDanGalat(t *testing.T) {
	f := &fakeAudit{hasil: &service.HasilAudit{}}
	for _, q := range []string{"halaman=0", "halaman=abc", "per_halaman=0", "per_halaman=101", "halaman=-1"} {
		if rec := panggilAudit(t, f, "koordinator", "/api/v1/audit?"+q); rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("%s: status = %d, want 422", q, rec.Code)
		}
	}
	f.err = errors.New("db mati")
	if rec := panggilAudit(t, f, "koordinator", "/api/v1/audit"); rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
}
