package http

import (
	"context"
	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/auth"
	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/service"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type fakeRekapSvc struct {
	hasil *service.RekapHasil
	err   error
}

func (f *fakeRekapSvc) Rekap(_ context.Context, _ string, _ bool, _, _ int) (*service.RekapHasil, error) {
	return f.hasil, f.err
}

func buatRouterRekapTes(svc RekapUseCase, secret []byte) http.Handler {
	mux := http.NewServeMux()
	NewRekapHandler(svc).Rute(mux, secret)
	return mux
}

func TestRekap_HanyaKoordinator(t *testing.T) {
	secret := []byte("rahasia-tes")
	router := buatRouterRekapTes(&fakeRekapSvc{hasil: &service.RekapHasil{Data: []service.RekapItem{}}}, secret)

	tokenDosen, _ := auth.CreateToken("DSN01", "dosen", secret, time.Now())
	reqDsn := httptest.NewRequest(http.MethodGet, "/api/v1/rekap", nil)
	reqDsn.Header.Set("Authorization", "Bearer "+tokenDosen)
	recDsn := httptest.NewRecorder()
	router.ServeHTTP(recDsn, reqDsn)
	if recDsn.Code != http.StatusForbidden {
		t.Fatalf("dosen status = %d, want 403", recDsn.Code)
	}

	tokenKoor, _ := auth.CreateToken("KOOR01", "koordinator", secret, time.Now())
	reqKoor := httptest.NewRequest(http.MethodGet, "/api/v1/rekap", nil)
	reqKoor.Header.Set("Authorization", "Bearer "+tokenKoor)
	recKoor := httptest.NewRecorder()
	router.ServeHTTP(recKoor, reqKoor)
	if recKoor.Code != http.StatusOK {
		t.Fatalf("koordinator status = %d, want 200", recKoor.Code)
	}
}

func TestRekap_BelumLengkap409(t *testing.T) {
	secret := []byte("rahasia-tes")
	router := buatRouterRekapTes(&fakeRekapSvc{err: service.ErrRekapBelumLengkap}, secret)
	tokenKoor, _ := auth.CreateToken("KOOR01", "koordinator", secret, time.Now())

	req := httptest.NewRequest(http.MethodGet, "/api/v1/rekap?format=csv", nil)
	req.Header.Set("Authorization", "Bearer "+tokenKoor)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409", rec.Code)
	}
}

func TestRekap_FormatCSVMahasiswa(t *testing.T) {
	secret := []byte("rahasia-tes")
	nrp := "5000240001"
	nama := "Zahra Nugroho"
	router := buatRouterRekapTes(&fakeRekapSvc{
		hasil: &service.RekapHasil{
			DaftarKodeKomponen: []string{"user-requirement", "laporan-progress"},
			Data: []service.RekapItem{
				{
					KodeKelompok:  "CP-2026-1-01",
					NamaKelompok:  "Kelompok 1",
					NRP:           &nrp,
					NamaMahasiswa: &nama,
					Komponen: []service.RekapKomponenItem{
						{Kode: "user-requirement", NilaiGabungan: "80.00"},
						{Kode: "laporan-progress", NilaiGabungan: "90.00"},
					},
					NilaiAkhir: "85.00",
				},
			},
			Total: 1,
		},
	}, secret)

	tokenKoor, _ := auth.CreateToken("KOOR01", "koordinator", secret, time.Now())
	req := httptest.NewRequest(http.MethodGet, "/api/v1/rekap?tingkat=mahasiswa&format=csv", nil)
	req.Header.Set("Authorization", "Bearer "+tokenKoor)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/csv") {
		t.Fatalf("Content-Type = %q, want text/csv", ct)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "kode_kelompok,nama_kelompok,nrp,nama_mahasiswa,user-requirement,laporan-progress,nilai_akhir") {
		t.Fatalf("header CSV tidak sesuai: %s", body)
	}
	if !strings.Contains(body, "CP-2026-1-01,Kelompok 1,5000240001,Zahra Nugroho,80.00,90.00,85.00") {
		t.Fatalf("baris CSV tidak sesuai: %s", body)
	}
}
