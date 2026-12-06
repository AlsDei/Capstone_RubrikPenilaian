package http

import (
	"context"
	"net/http"

	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/repository"
)

// HasilBacaUseCase dipisah sebagai interface agar handler mudah dites dengan fake.
type HasilBacaUseCase interface {
	Daftar(ctx context.Context, kodeKelompok, komponen string, halaman, perHalaman int) ([]repository.HasilItem, int, error)
	Detail(ctx context.Context, kodeKelompok, komponen string) (*repository.HasilDetail, error)
}

// HasilBacaHandler melayani GET hasil untuk koordinator; aksi (POST) ada di HasilHandler.
type HasilBacaHandler struct {
	svc HasilBacaUseCase
}

func NewHasilBacaHandler(svc HasilBacaUseCase) *HasilBacaHandler {
	return &HasilBacaHandler{svc: svc}
}

// Rute mendaftarkan rute baca hasil; diteruskan ke NewRouter sebagai RegistrasiRute.
func (h *HasilBacaHandler) Rute(mux *http.ServeMux, jwtSecret []byte) {
	mux.Handle("GET /api/v1/hasil",
		RequireAuth(jwtSecret, "koordinator")(http.HandlerFunc(h.Daftar)))

	mux.Handle("GET /api/v1/hasil/{kode_kelompok}/{komponen}",
		RequireAuth(jwtSecret, "koordinator")(http.HandlerFunc(h.Detail)))
}

type hasilListResponse struct {
	Data       []repository.HasilItem `json:"data"`
	Halaman    int                    `json:"halaman"`
	PerHalaman int                    `json:"per_halaman"`
	Total      int                    `json:"total"`
}

// Daftar GET /api/v1/hasil?kode_kelompok=&komponen=&halaman=&per_halaman=
func (h *HasilBacaHandler) Daftar(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	halaman, ok1 := bacaAngkaQuery(q.Get("halaman"), 1, 1, 1_000_000)
	perHalaman, ok2 := bacaAngkaQuery(q.Get("per_halaman"), 20, 1, 100)
	if !ok1 || !ok2 {
		tulisError(w, http.StatusUnprocessableEntity, "VALIDASI_GAGAL",
			"halaman harus bilangan bulat >= 1 dan per_halaman 1 sampai 100")
		return
	}

	data, total, err := h.svc.Daftar(r.Context(), q.Get("kode_kelompok"), q.Get("komponen"), halaman, perHalaman)
	if err != nil {
		tulisErrorHasil(w, err)
		return
	}
	if data == nil {
		data = []repository.HasilItem{} // JSON harus [] bukan null
	}
	tulisJSON(w, http.StatusOK, hasilListResponse{Data: data, Halaman: halaman, PerHalaman: perHalaman, Total: total})
}

// Detail GET /api/v1/hasil/{kode_kelompok}/{komponen}
func (h *HasilBacaHandler) Detail(w http.ResponseWriter, r *http.Request) {
	d, err := h.svc.Detail(r.Context(), r.PathValue("kode_kelompok"), r.PathValue("komponen"))
	if err != nil {
		tulisErrorHasil(w, err)
		return
	}
	tulisJSON(w, http.StatusOK, d)
}
