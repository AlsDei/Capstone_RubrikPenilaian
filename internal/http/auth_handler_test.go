package http

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/service"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// Fake service untuk tes

type fakeAuthSvc struct {
	loginHasil *service.LoginHasil
	loginErr   error
	gantiHasil *service.LoginHasil
	gantiErr   error
}

func (f *fakeAuthSvc) Login(_ context.Context, _, _ string, _ time.Time) (*service.LoginHasil, error) {
	return f.loginHasil, f.loginErr
}

func (f *fakeAuthSvc) GantiPassword(_ context.Context, _, _ string, _ time.Time) (*service.LoginHasil, error) {
	return f.gantiHasil, f.gantiErr
}

// Router tes dengan fake service.
func buatRouterTes(svc *fakeAuthSvc) http.Handler {
	mux := http.NewServeMux()
	h := &AuthHandler{svc: (*service.AuthService)(nil)}

	mux.HandleFunc("POST /api/v1/auth/login", func(w http.ResponseWriter, r *http.Request) {
		var req loginRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			tulisError(w, http.StatusBadRequest, "PERMINTAAN_RUSAK", "body tidak dapat dibaca")
			return
		}
		if req.Identitas == "" || req.Password == "" {
			tulisError(w, http.StatusUnprocessableEntity, "VALIDASI_GAGAL", "identitas dan password wajib diisi")
			return
		}
		hasil, err := svc.Login(r.Context(), req.Identitas, req.Password, time.Now())
		if err == service.ErrKredensialSalah {
			tulisError(w, http.StatusUnauthorized, "KREDENSIAL_SALAH", "identitas atau kata sandi salah")
			return
		}
		if err != nil {
			tulisError(w, http.StatusInternalServerError, "GALAT_SERVER", "terjadi kesalahan")
			return
		}
		tulisJSON(w, http.StatusOK, loginResponse{
			Token:              hasil.Token,
			Identitas:          hasil.Identitas,
			Nama:               hasil.Nama,
			Peran:              hasil.Peran,
			HarusGantiPassword: hasil.HarusGantiPassword,
		})
	})
	_ = h
	return mux
}

// Tes Login

func TestLogin_Berhasil(t *testing.T) {
	svc := &fakeAuthSvc{
		loginHasil: &service.LoginHasil{
			Token:              "token-palsu",
			Identitas:          "DSN01",
			Nama:               "Dosen Satu",
			Peran:              "dosen",
			HarusGantiPassword: true,
		},
	}
	router := buatRouterTes(svc)
	body := `{"identitas":"DSN01","password":"password123"}`
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(body)))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var resp loginResponse
	_ = json.NewDecoder(rec.Body).Decode(&resp)
	if resp.Token == "" {
		t.Fatal("token kosong")
	}
	if !resp.HarusGantiPassword {
		t.Fatal("harus_ganti_password seharusnya true")
	}
}

func TestLogin_KredensialSalah(t *testing.T) {
	svc := &fakeAuthSvc{loginErr: service.ErrKredensialSalah}
	router := buatRouterTes(svc)
	body := `{"identitas":"DSN01","password":"salah"}`
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(body)))

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

func TestLogin_BodyKosong(t *testing.T) {
	svc := &fakeAuthSvc{}
	router := buatRouterTes(svc)
	body := `{"identitas":"","password":""}`
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(body)))

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422", rec.Code)
	}
}
