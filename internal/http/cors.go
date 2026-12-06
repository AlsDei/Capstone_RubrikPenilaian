package http

import (
	"net/http"
	"strings"
)

const (
	corsMethods = "GET, POST, PUT, DELETE, OPTIONS"
	corsHeaders = "Authorization, Content-Type"
	// Content-Disposition harus diekspos agar apiBlob (unduh CSV rekap) bisa
	// membaca nama berkas pada permintaan lintas asal.
	corsExpose = "Content-Disposition"
	corsMaxAge = "600"
)

// CORS membungkus handler dengan kebijakan lintas asal. origins berasal dari
// config.CORSAllowedOrigins: daftar asal dipisah koma, mis.
// "http://localhost:3110,http://<alamat-vps>:3110". Hanya asal yang cocok persis
// yang diberi izin; asal lain tidak mendapat header CORS sehingga diblokir browser.
// Preflight (OPTIONS + Access-Control-Request-Method) dijawab 204 di sini dan
// tidak diteruskan ke router, karena preflight tidak membawa token.
func CORS(origins string) func(http.Handler) http.Handler {
	izin := parseOrigins(origins)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Add("Vary", "Origin")

			origin := r.Header.Get("Origin")
			if origin == "" {
				next.ServeHTTP(w, r)
				return
			}

			diizinkan := izin[origin]
			if diizinkan {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Access-Control-Expose-Headers", corsExpose)
			}

			if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
				if diizinkan {
					w.Header().Set("Access-Control-Allow-Methods", corsMethods)
					w.Header().Set("Access-Control-Allow-Headers", corsHeaders)
					w.Header().Set("Access-Control-Max-Age", corsMaxAge)
					w.Header().Add("Vary", "Access-Control-Request-Method")
					w.Header().Add("Vary", "Access-Control-Request-Headers")
				}
				w.WriteHeader(http.StatusNoContent)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// parseOrigins memecah daftar asal, memangkas spasi dan garis miring penutup
// (header Origin tidak pernah berakhiran "/"), dan membuang entri kosong.
func parseOrigins(daftar string) map[string]bool {
	hasil := map[string]bool{}
	for _, o := range strings.Split(daftar, ",") {
		o = strings.TrimRight(strings.TrimSpace(o), "/")
		if o != "" {
			hasil[o] = true
		}
	}
	return hasil
}
