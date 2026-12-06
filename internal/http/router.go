package http

import (
	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/service"
	"net/http"
)

// RegistrasiRute memungkinkan tiap handler mendaftarkan rutenya sendiri tanpa
// mengubah tanda tangan NewRouter (mengurangi bentrok antaranggota tim).
type RegistrasiRute func(mux *http.ServeMux, jwtSecret []byte)

// NewRouter merangkai semua rute. Rute lain (auth, rubrik, penugasan, hasil, ...)
// ditambahkan di sini seiring pengerjaan; jangan lupa perbarui openapi.yaml (BASE-07).
func NewRouter(db Pinger, authSvc *service.AuthService, jwtSecret []byte, tambahan ...RegistrasiRute) http.Handler {
	mux := http.NewServeMux()
	authHandler := NewAuthHandler(authSvc)

	mux.HandleFunc("GET /healthz", HealthHandler(db))
	mux.HandleFunc("POST /api/v1/auth/login", authHandler.Login)

	mux.Handle("POST /api/v1/auth/ganti-password",
		RequireAuthGanti(jwtSecret)(http.HandlerFunc(authHandler.GantiPassword)))

	for _, daftar := range tambahan {
		daftar(mux, jwtSecret)
	}

	return mux
}
