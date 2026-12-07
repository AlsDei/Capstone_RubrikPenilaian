package http

import (
	"bytes"
	"context"
	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/auth"
	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/repository"
	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/service"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type fakePenilaianSvc struct {
	tugasList []repository.TugasItem
	total     int
	detail    *repository.PenilaianDetail
	err       error
}

func (f *fakePenilaianSvc) ListTugas(_ context.Context, _ string, _, _ int) ([]repository.TugasItem, int, error) {
	return f.tugasList, f.total, f.err
}
func (f *fakePenilaianSvc) GetPenilaian(_ context.Context, _ int64, _, _ string) (*repository.PenilaianDetail, error) {
	return f.detail, f.err
}
func (f *fakePenilaianSvc) SimpanDraf(_ context.Context, _ int64, _, _ string, _ []repository.SkorItem) (*repository.PenilaianDetail, error) {
	return f.detail, f.err
}
func (f *fakePenilaianSvc) KirimPenilaian(_ context.Context, _ int64, _ string, _ *string, _ []repository.SkorItem) (*repository.PenilaianDetail, error) {
	return f.detail, f.err
}

func buatRouterPenilaianTes(svc PenilaianUseCase, secret []byte) http.Handler {
	mux := http.NewServeMux()
	h := NewPenilaianHandler(svc)
	mux.Handle("GET /api/v1/penilai/tugas",
		RequireAuth(secret, "dosen", "mitra")(http.HandlerFunc(h.ListTugas)))
	mux.Handle("PUT /api/v1/penugasan/{id}/penilaian",
		RequireAuth(secret, "dosen", "mitra")(http.HandlerFunc(h.SimpanDraf)))
	mux.Handle("POST /api/v1/penugasan/{id}/penilaian/kirim",
		RequireAuth(secret, "dosen", "mitra")(http.HandlerFunc(h.KirimPenilaian)))
	return mux
}

func TestListTugas_DosenDiizinkan_MahasiswaDilarang(t *testing.T) {
	secret := []byte("rahasia-tes")
	router := buatRouterPenilaianTes(&fakePenilaianSvc{
		tugasList: []repository.TugasItem{{PenugasanID: 1, KodeKelompok: "CP-2026-1-01"}},
		total:     1,
	}, secret)

	tokenDosen, _ := auth.CreateToken("DSN01", "dosen", secret, time.Now())
	reqDosen := httptest.NewRequest(http.MethodGet, "/api/v1/penilai/tugas", nil)
	reqDosen.Header.Set("Authorization", "Bearer "+tokenDosen)
	recDosen := httptest.NewRecorder()
	router.ServeHTTP(recDosen, reqDosen)
	if recDosen.Code != http.StatusOK {
		t.Fatalf("dosen status = %d, want 200", recDosen.Code)
	}

	tokenMhs, _ := auth.CreateToken("5000240001", "mahasiswa", secret, time.Now())
	reqMhs := httptest.NewRequest(http.MethodGet, "/api/v1/penilai/tugas", nil)
	reqMhs.Header.Set("Authorization", "Bearer "+tokenMhs)
	recMhs := httptest.NewRecorder()
	router.ServeHTTP(recMhs, reqMhs)
	if recMhs.Code != http.StatusForbidden {
		t.Fatalf("mahasiswa status = %d, want 403", recMhs.Code)
	}
}

func TestSimpanDraf_ErrorMapping(t *testing.T) {
	secret := []byte("rahasia-tes")
	tokenDosen, _ := auth.CreateToken("DSN01", "dosen", secret, time.Now())

	tests := []struct {
		nama string
		err  error
		want int
	}{
		{"bukan milik (AC-2)", service.ErrBukanMilikPenilai, http.StatusForbidden},
		{"sudah final (AC-5)", service.ErrNilaiTerkunci, http.StatusConflict},
		{"skor tidak valid (AC-2)", service.ErrSkorTidakValid, http.StatusUnprocessableEntity},
	}

	for _, tc := range tests {
		t.Run(tc.nama, func(t *testing.T) {
			router := buatRouterPenilaianTes(&fakePenilaianSvc{err: tc.err}, secret)
			req := httptest.NewRequest(http.MethodPut, "/api/v1/penugasan/1/penilaian", bytes.NewBufferString(`{"skor":[{"kriteria_id":1,"nilai":90}]}`))
			req.Header.Set("Authorization", "Bearer "+tokenDosen)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d", rec.Code, tc.want)
			}
		})
	}
}

func TestKirimPenilaian_BodyKosongSukses(t *testing.T) {
	secret := []byte("rahasia-tes")
	tokenDosen, _ := auth.CreateToken("DSN01", "dosen", secret, time.Now())
	router := buatRouterPenilaianTes(&fakePenilaianSvc{
		detail: &repository.PenilaianDetail{PenugasanID: 1, Status: "dikirim"},
	}, secret)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/penugasan/1/penilaian/kirim", nil)
	req.Header.Set("Authorization", "Bearer "+tokenDosen)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
}

func TestPenilaian_SkorTanpaNilaiDitolak(t *testing.T) {
	secret := []byte("rahasia-tes")
	tokenDosen, _ := auth.CreateToken("DSN01", "dosen", secret, time.Now())
	router := buatRouterPenilaianTes(&fakePenilaianSvc{
		detail: &repository.PenilaianDetail{PenugasanID: 1},
	}, secret)

	tests := []struct {
		nama, body string
		want       int
	}{
		{"nilai tidak dikirim", `{"skor":[{"kriteria_id":1}]}`, http.StatusUnprocessableEntity},
		{"nilai null", `{"skor":[{"kriteria_id":1,"nilai":null}]}`, http.StatusUnprocessableEntity},
		{"nilai 0 tetap sah", `{"skor":[{"kriteria_id":1,"nilai":0}]}`, http.StatusOK},
	}
	rute := []struct{ metode, path string }{
		{http.MethodPut, "/api/v1/penugasan/1/penilaian"},
		{http.MethodPost, "/api/v1/penugasan/1/penilaian/kirim"},
	}

	for _, tc := range tests {
		for _, r := range rute {
			t.Run(tc.nama+" "+r.metode, func(t *testing.T) {
				req := httptest.NewRequest(r.metode, r.path, bytes.NewBufferString(tc.body))
				req.Header.Set("Authorization", "Bearer "+tokenDosen)
				rec := httptest.NewRecorder()
				router.ServeHTTP(rec, req)
				if rec.Code != tc.want {
					t.Fatalf("status = %d, want %d", rec.Code, tc.want)
				}
			})
		}
	}
}
