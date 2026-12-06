package http

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

const asalUji = "http://localhost:3110"

func panggilCORS(t *testing.T, daftar, method, origin string, header map[string]string) (*httptest.ResponseRecorder, bool) {
	t.Helper()
	diteruskan := false
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		diteruskan = true
		w.WriteHeader(http.StatusOK)
	})
	req := httptest.NewRequest(method, "/api/v1/hasil", nil)
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	for k, v := range header {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	CORS(daftar)(next).ServeHTTP(rec, req)
	return rec, diteruskan
}

func TestCORSAsalDiizinkan(t *testing.T) {
	rec, diteruskan := panggilCORS(t, asalUji, http.MethodGet, asalUji, nil)
	if !diteruskan || rec.Code != http.StatusOK {
		t.Fatalf("diteruskan=%v status=%d, want true/200", diteruskan, rec.Code)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != asalUji {
		t.Fatalf("Allow-Origin = %q, want %q", got, asalUji)
	}
	if got := rec.Header().Get("Access-Control-Expose-Headers"); got != "Content-Disposition" {
		t.Fatalf("Expose-Headers = %q", got)
	}
	if rec.Header().Get("Vary") == "" {
		t.Fatal("Vary: Origin harus ada")
	}
}

func TestCORSAsalTidakDiizinkan(t *testing.T) {
	rec, diteruskan := panggilCORS(t, asalUji, http.MethodGet, "http://jahat.example", nil)
	if !diteruskan {
		t.Fatal("request biasa tetap diteruskan; pemblokiran dilakukan browser")
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("Allow-Origin = %q, want kosong", got)
	}
}

func TestCORSTanpaOriginDiteruskan(t *testing.T) {
	rec, diteruskan := panggilCORS(t, asalUji, http.MethodGet, "", nil)
	if !diteruskan || rec.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("diteruskan=%v header=%v", diteruskan, rec.Header())
	}
}

func TestCORSPreflightDiizinkan(t *testing.T) {
	rec, diteruskan := panggilCORS(t, asalUji, http.MethodOptions, asalUji, map[string]string{
		"Access-Control-Request-Method":  "POST",
		"Access-Control-Request-Headers": "authorization,content-type",
	})
	if diteruskan {
		t.Fatal("preflight tidak boleh diteruskan ke router")
	}
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}
	h := rec.Header()
	if h.Get("Access-Control-Allow-Origin") != asalUji ||
		h.Get("Access-Control-Allow-Methods") != "GET, POST, PUT, DELETE, OPTIONS" ||
		h.Get("Access-Control-Allow-Headers") != "Authorization, Content-Type" ||
		h.Get("Access-Control-Max-Age") != "600" {
		t.Fatalf("header preflight salah: %v", h)
	}
}

func TestCORSPreflightAsalAsing(t *testing.T) {
	rec, diteruskan := panggilCORS(t, asalUji, http.MethodOptions, "http://jahat.example", map[string]string{
		"Access-Control-Request-Method": "GET",
	})
	if diteruskan || rec.Code != http.StatusNoContent {
		t.Fatalf("diteruskan=%v status=%d", diteruskan, rec.Code)
	}
	if rec.Header().Get("Access-Control-Allow-Origin") != "" || rec.Header().Get("Access-Control-Allow-Methods") != "" {
		t.Fatalf("asal asing tidak boleh dapat header izin: %v", rec.Header())
	}
}

func TestCORSOptionsBiasaDiteruskan(t *testing.T) {
	// OPTIONS tanpa Access-Control-Request-Method bukan preflight.
	_, diteruskan := panggilCORS(t, asalUji, http.MethodOptions, asalUji, nil)
	if !diteruskan {
		t.Fatal("OPTIONS non-preflight harus diteruskan")
	}
}

func TestParseOrigins(t *testing.T) {
	got := parseOrigins(" http://localhost:3110/ , http://10.0.0.1:3110,, ")
	if len(got) != 2 || !got["http://localhost:3110"] || !got["http://10.0.0.1:3110"] {
		t.Fatalf("parseOrigins = %v", got)
	}
}
