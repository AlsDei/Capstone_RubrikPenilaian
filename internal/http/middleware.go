package http

import (
	"context"
	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/auth"
	"net/http"
	"strings"
)

type ctxKey string

const (
	ctxIdentitas ctxKey = "identitas"
	ctxPeran     ctxKey = "peran"
)

func RequireAuth(secret []byte, peranDiizinkan ...string) func(http.Handler) http.Handler {
	izin := make(map[string]bool, len(peranDiizinkan))
	for _, p := range peranDiizinkan {
		izin[p] = true
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			if !strings.HasPrefix(header, "Bearer ") {
				tulisError(w, http.StatusUnauthorized, "TIDAK_TERAUTENTIKASI", "token tidak ada atau tidak valid")
				return
			}
			tokenStr := strings.TrimPrefix(header, "Bearer ")

			identitas, peran, err := auth.ParseToken(tokenStr, secret)
			if err != nil {
				tulisError(w, http.StatusUnauthorized, "TIDAK_TERAUTENTIKASI", "token tidak valid atau kedaluwarsa")
				return
			}

			if len(izin) > 0 && !izin[peran] {
				tulisError(w, http.StatusForbidden, "DILARANG", "peran tidak diizinkan mengakses endpoint ini")
				return
			}

			ctx := context.WithValue(r.Context(), ctxIdentitas, identitas)
			ctx = context.WithValue(ctx, ctxPeran, peran)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func IdentitasDariContext(ctx context.Context) string {
	v, _ := ctx.Value(ctxIdentitas).(string)
	return v
}

func PeranDariContext(ctx context.Context) string {
	v, _ := ctx.Value(ctxPeran).(string)
	return v
}
