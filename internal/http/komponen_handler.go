package http

import (
	"context"
	"net/http"

	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/repository"
)

// KomponenUseCase dipisah sebagai interface agar handler mudah dites dengan fake.
type KomponenUseCase interface {
	Daftar(ctx context.Context, halaman, perHalaman int) ([]repository.KomponenItem, int, error)
}

type KomponenHandler struct {
	svc KomponenUseCase
}

func NewKomponenHandler(svc KomponenUseCase) *KomponenHandler {
	return &KomponenHandler{svc: svc}
}

// Rute mendaftarkan rute komponen; diteruskan ke NewRouter sebagai RegistrasiRute.
func (h *KomponenHandler) Rute(mux *http.ServeMux, jwtSecret []byte) {
	mux.Handle("GET /api/v1/komponen",
		RequireAuth(jwtSecret, "koordinator")(http.HandlerFunc(h.Daftar)))
}

type komponenList struct {
	Data       []repository.KomponenItem `json:"data"`
	Halaman    int                       `json:"halaman"`
	PerHalaman int                       `json:"per_halaman"`
	Total      int                       `json:"total"`
}

// Daftar GET /api/v1/komponen?halaman=&per_halaman=
func (h *KomponenHandler) Daftar(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	halaman, ok1 := bacaAngkaQuery(q.Get("halaman"), 1, 1, 1_000_000)
	perHalaman, ok2 := bacaAngkaQuery(q.Get("per_halaman"), 20, 1, 100)
	if !ok1 || !ok2 {
		tulisError(w, http.StatusUnprocessableEntity, "VALIDASI_GAGAL",
			"halaman harus bilangan bulat >= 1 dan per_halaman 1 sampai 100")
		return
	}

	data, total, err := h.svc.Daftar(r.Context(), halaman, perHalaman)
	if err != nil {
		tulisError(w, http.StatusInternalServerError, "KESALAHAN_SERVER", "terjadi kesalahan pada server")
		return
	}
	if data == nil {
		data = []repository.KomponenItem{} // JSON harus [] bukan null
	}
	tulisJSON(w, http.StatusOK, komponenList{Data: data, Halaman: halaman, PerHalaman: perHalaman, Total: total})
}
