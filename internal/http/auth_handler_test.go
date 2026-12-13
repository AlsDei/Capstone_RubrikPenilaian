package http

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/auth"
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

// Router tes: handler asli dengan service palsu.
func buatRouterTes(svc *fakeAuthSvc) http.Handler {
	mux := http.NewServeMux()
	h := NewAuthHandler(svc)
	mux.HandleFunc("POST /api/v1/auth/login", h.Login)
	mux.Handle("POST /api/v1/auth/ganti-password",
		RequireAuthGanti(rahasiaTes)(http.HandlerFunc(h.GantiPassword)))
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

func TestGantiPassword(t *testing.T) {
	token, err := auth.CreateTokenGanti("DSN01", "dosen", true, rahasiaTes, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	berhasil := &service.LoginHasil{Token: "token-baru", Identitas: "DSN01", Peran: "dosen"}
	const body = `{"password_baru":"kata-sandi-baru"}`

	tests := []struct {
		nama, token, body string
		galat             error
		want              int
	}{
		{"berhasil", token, body, nil, http.StatusOK},
		{"sudah pernah ganti", token, body, service.ErrTidakPerluGanti, http.StatusConflict},
		{"password tidak memenuhi syarat", token, body, service.ErrValidasiPassword, http.StatusUnprocessableEntity},
		{"password kosong", token, `{"password_baru":""}`, nil, http.StatusUnprocessableEntity},
		{"body rusak", token, `{`, nil, http.StatusBadRequest},
		{"tanpa token", "", body, nil, http.StatusUnauthorized},
	}
	for _, tc := range tests {
		t.Run(tc.nama, func(t *testing.T) {
			router := buatRouterTes(&fakeAuthSvc{gantiHasil: berhasil, gantiErr: tc.galat})
			req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/ganti-password", bytes.NewBufferString(tc.body))
			if tc.token != "" {
				req.Header.Set("Authorization", "Bearer "+tc.token)
			}
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d", rec.Code, tc.want)
			}
		})
	}
}
