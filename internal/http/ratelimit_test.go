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

func TestPembatasLoginBlokirSetelahBatasGagalDanPulihSetelahJendela(t *testing.T) {
	p := NewPembatasLogin()
	t0 := time.Now()
	for i := 0; i < maksGagalLogin-1; i++ {
		p.Gagal("A", t0)
	}
	if p.Diblokir("A", t0) != 0 {
		t.Fatal("di bawah batas tidak boleh diblokir")
	}
	p.Gagal("A", t0)
	if p.Diblokir("A", t0) <= 0 {
		t.Fatal("mencapai batas harus diblokir")
	}
	if p.Diblokir("B", t0) != 0 {
		t.Fatal("identitas lain tidak boleh ikut diblokir")
	}
	if p.Diblokir("A", t0.Add(jendelaLogin+time.Second)) != 0 {
		t.Fatal("setelah jendela lewat harus pulih")
	}
	p.Gagal("C", t0)
	p.Reset("C")
	if len(p.gagal) != 0 {
		t.Fatalf("map seharusnya kosong, isi %d", len(p.gagal))
	}
}

func TestLoginHandlerMengembalikan429SetelahBatasKegagalan(t *testing.T) {
	svc := &fakeAuthSvc{loginErr: service.ErrKredensialSalah}
	h := NewAuthHandler(svc)
	kirim := func() *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h.Login(rec, httptest.NewRequest("POST", "/api/v1/auth/login", strings.NewReader(`{"identitas":"KOOR01","password":"salah"}`)))
		return rec
	}
	for i := 0; i < maksGagalLogin; i++ {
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

func TestKunciLoginMembedakanAlamatKlien(t *testing.T) {
	a := httptest.NewRequest("POST", "/", nil)
	a.RemoteAddr = "1.1.1.1:1111"
	b := httptest.NewRequest("POST", "/", nil)
	b.RemoteAddr = "2.2.2.2:2222"
	if kunciLogin(a, "KOOR01") == kunciLogin(b, "KOOR01") {
		t.Fatal("alamat berbeda harus menghasilkan kunci berbeda")
	}
	a2 := httptest.NewRequest("POST", "/", nil)
	a2.RemoteAddr = "1.1.1.1:9999" // port acak tidak boleh mengubah kunci
	if kunciLogin(a, "KOOR01") != kunciLogin(a2, "KOOR01") {
		t.Fatal("port berbeda tidak boleh mengubah kunci")
	}
}

func TestLoginTerblokirDariSatuAlamatTidakMengunciAlamatLain(t *testing.T) {
	svc := &fakeAuthSvc{loginErr: service.ErrKredensialSalah}
	h := NewAuthHandler(svc)
	kirim := func(addr string) int {
		req := httptest.NewRequest("POST", "/api/v1/auth/login", strings.NewReader(`{"identitas":"KOOR01","password":"salah"}`))
		req.RemoteAddr = addr
		rec := httptest.NewRecorder()
		h.Login(rec, req)
		return rec.Code
	}
	for i := 0; i < maksGagalLogin; i++ {
		kirim("6.6.6.6:1")
	}
	if c := kirim("6.6.6.6:2"); c != http.StatusTooManyRequests {
		t.Fatalf("penyerang: %d, want 429", c)
	}
	if c := kirim("7.7.7.7:1"); c != http.StatusUnauthorized {
		t.Fatalf("pengguna sah dari alamat lain: %d, want 401 (bukan 429)", c)
	}
}

func TestPembatasLoginMemoriDibatasi(t *testing.T) {
	p := NewPembatasLogin()
	now := time.Now()
	for i := 0; i < maksEntriLogin+500; i++ {
		p.Gagal(strings.Repeat("x", 1)+string(rune('a'+i%26))+time.Duration(i).String(), now)
	}
	if len(p.gagal) > maksEntriLogin {
		t.Fatalf("entri %d melebihi batas %d", len(p.gagal), maksEntriLogin)
	}
}

func TestLoginBodyTerlaluBesarDitolak(t *testing.T) {
	h := NewAuthHandler(&fakeAuthSvc{})
	besar := `{"identitas":"` + strings.Repeat("a", 2<<20) + `","password":"x"}`
	rec := httptest.NewRecorder()
	h.Login(rec, httptest.NewRequest("POST", "/api/v1/auth/login", strings.NewReader(besar)))
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "PERMINTAAN_RUSAK") {
		t.Fatalf("status %d body %s", rec.Code, rec.Body)
	}
}
