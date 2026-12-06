package http

import (
	"context"
	"errors"
	"net/http"

	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/repository"
	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/service"
)

// NilaiKelompokUseCase dipisah sebagai interface agar handler mudah dites dengan fake.
type NilaiKelompokUseCase interface {
	Ambil(ctx context.Context, identitas, peran, kodeKelompok string) (*repository.NilaiKelompok, error)
}

type NilaiKelompokHandler struct {
	svc NilaiKelompokUseCase
}

func NewNilaiKelompokHandler(svc NilaiKelompokUseCase) *NilaiKelompokHandler {
	return &NilaiKelompokHandler{svc: svc}
}

// Rute mendaftarkan rute nilai kelompok; diteruskan ke NewRouter sebagai RegistrasiRute.
// Pemeriksaan kepemilikan kelompok ada di service, bukan di sini.
func (h *NilaiKelompokHandler) Rute(mux *http.ServeMux, jwtSecret []byte) {
	mux.Handle("GET /api/v1/kelompok/{kode_kelompok}/nilai",
		RequireAuth(jwtSecret, "mahasiswa", "koordinator")(http.HandlerFunc(h.Nilai)))
}

// Nilai GET /api/v1/kelompok/{kode_kelompok}/nilai
func (h *NilaiKelompokHandler) Nilai(w http.ResponseWriter, r *http.Request) {
	n, err := h.svc.Ambil(r.Context(), IdentitasDariContext(r.Context()), PeranDariContext(r.Context()), r.PathValue("kode_kelompok"))
	switch {
	case errors.Is(err, service.ErrDilarangLihatKelompok):
		tulisError(w, http.StatusForbidden, "DILARANG", "anda tidak berhak melihat nilai kelompok ini")
	case errors.Is(err, service.ErrKelompokTidakAda):
		tulisError(w, http.StatusNotFound, "TIDAK_DITEMUKAN", "kelompok tidak ditemukan")
	case err != nil:
		tulisError(w, http.StatusInternalServerError, "KESALAHAN_SERVER", "terjadi kesalahan pada server")
	default:
		tulisJSON(w, http.StatusOK, n)
	}
}
