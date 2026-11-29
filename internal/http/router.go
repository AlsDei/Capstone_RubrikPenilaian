package http

import (
	"net/http"
	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/service"
)

// NewRouter merangkai semua rute. Rute lain (auth, rubrik, penugasan, hasil, ...)
// ditambahkan di sini seiring pengerjaan; jangan lupa perbarui openapi.yaml (BASE-07).
func NewRouter(db Pinger, authSvc *service.AuthService, jwtSecret []byte) http.Handler {
	mux := http.NewServeMux()
	authHandler := NewAuthHandler(authSvc)

	mux.HandleFunc("GET /healthz", HealthHandler(db))
	mux.HandleFunc("POST /api/v1/auth/login", authHandler.Login)

	mux.Handle("POST /api/v1/auth/ganti-password",
		RequireAuth(jwtSecret)(http.HandlerFunc(authHandler.GantiPassword)))
		
	return mux
}
