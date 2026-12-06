package http

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/auth"
	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/service"
)

func TestPembatasLoginBlokirSetelahLimaGagalDanPulihSetelahJendela(t *testing.T) {
	p := NewPembatasLogin()
	t0 := time.Now()
	for i := 0; i < 4; i++ {
		p.Gagal("A", t0)
	}
	if p.Diblokir("A", t0) != 0 {
		t.Fatal("4 gagal tidak boleh diblokir")
	}
	p.Gagal("A", t0)
	if p.Diblokir("A", t0) <= 0 {
		t.Fatal("5 gagal harus diblokir")
	}
	if p.Diblokir("B", t0) != 0 {
		t.Fatal("identitas lain tidak boleh ikut diblokir")
	}
	if p.Diblokir("A", t0.Add(jendelaLogin+time.Second)) != 0 {
		t.Fatal("setelah 15 menit harus pulih")
	}
	p.Gagal("C", t0)
	p.Reset("C")
	if len(p.gagal) != 0 {
		t.Fatalf("map seharusnya kosong, isi %d", len(p.gagal))
	}
}

func TestLoginHandlerMengembalikan429SetelahLimaKegagalan(t *testing.T) {
	svc := &fakeAuthSvc{loginErr: service.ErrKredensialSalah}
	h := NewAuthHandler(svc)
	kirim := func() *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h.Login(rec, httptest.NewRequest("POST", "/api/v1/auth/login", strings.NewReader(`{"identitas":"KOOR01","password":"salah"}`)))
		return rec
	}
	for i := 0; i < 5; i++ {
		if rec := kirim(); rec.Code != http.StatusUnauthorized {
			t.Fatalf("percobaan %d: status %d, want 401", i+1, rec.Code)
		}
	}
	rec := kirim()
	if rec.Code != http.StatusTooManyRequests || !strings.Contains(rec.Body.String(), "TERLALU_BANYAK_PERMINTAAN") || rec.Header().Get("Retry-After") == "" {
		t.Fatalf("status %d body %s", rec.Code, rec.Body)
	}
	// Password benar pun tetap ditolak selama diblokir.
	svc.loginErr, svc.loginHasil = nil, &service.LoginHasil{Token: "t"}
	if rec := kirim(); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("saat diblokir status %d, want 429", rec.Code)
	}
}

func TestRequireAuthTokenHarusGantiPasswordHanyaBolehGantiPassword(t *testing.T) {
	secret := []byte("rahasia")
	tok, _ := auth.CreateTokenGanti("U1", "dosen", true, secret, time.Now())
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	panggil := func(mw func(http.Handler) http.Handler) int {
		req := httptest.NewRequest("GET", "/x", nil)
		req.Header.Set("Authorization", "Bearer "+tok)
		rec := httptest.NewRecorder()
		mw(ok).ServeHTTP(rec, req)
		return rec.Code
	}
	if c := panggil(RequireAuth(secret)); c != http.StatusForbidden {
		t.Fatalf("RequireAuth: %d, want 403", c)
	}
	if c := panggil(RequireAuthGanti(secret)); c != http.StatusNoContent {
		t.Fatalf("RequireAuthGanti: %d, want 204", c)
	}
	biasa, _ := auth.CreateToken("U1", "dosen", secret, time.Now())
	tok = biasa
	if c := panggil(RequireAuth(secret)); c != http.StatusNoContent {
		t.Fatalf("token biasa: %d, want 204", c)
	}
}
