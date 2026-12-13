package http

import (
	"context"
	"errors"
	"net/http"

	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/repository"
	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/service"
)

// KomponenUseCase dipisah sebagai interface agar handler mudah dites dengan fake.
type KomponenUseCase interface {
	Daftar(ctx context.Context, halaman, perHalaman int) ([]repository.KomponenItem, int, error)
	Ganti(ctx context.Context, daftar []repository.KomponenMasuk) ([]repository.KomponenItem, error)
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
	mux.Handle("PUT /api/v1/komponen",
		RequireAuth(jwtSecret, "koordinator")(http.HandlerFunc(h.Ganti)))
}

// komponenRequest mengikuti skema KomponenInput. rubrik_nama bersifat readOnly di kontrak;
// diterima (dan diabaikan) agar klien boleh mengirim ulang hasil GET apa adanya.
type komponenRequest struct {
	Komponen []struct {
		Kode          string `json:"kode"`
		Nama          string `json:"nama"`
		RubrikID      int64  `json:"rubrik_id"`
		BobotKomponen int    `json:"bobot_komponen"`
		RubrikNama    string `json:"rubrik_nama"`
	} `json:"komponen"`
}

// Ganti PUT /api/v1/komponen: mengganti seluruh daftar komponen dan bobot secara atomik.
func (h *KomponenHandler) Ganti(w http.ResponseWriter, r *http.Request) {
	var req komponenRequest
	if !bacaBodyJSON(w, r, &req) {
		return
	}
	masuk := make([]repository.KomponenMasuk, len(req.Komponen))
	for i, k := range req.Komponen {
		masuk[i] = repository.KomponenMasuk{Kode: k.Kode, Nama: k.Nama, RubrikID: k.RubrikID, BobotKomponen: k.BobotKomponen}
	}

	data, err := h.svc.Ganti(r.Context(), masuk)
	if err != nil {
		var ve *service.ValidasiError
		switch {
		case errors.As(err, &ve):
			tulisErrorDetail(w, http.StatusUnprocessableEntity, "VALIDASI_GAGAL", "input komponen tidak valid", ve.Detail)
		case errors.Is(err, service.ErrRubrikTidakAda):
			tulisError(w, http.StatusNotFound, "TIDAK_DITEMUKAN", "rubrik yang dirujuk tidak ditemukan")
		case errors.Is(err, service.ErrKomponenTerpakai):
			tulisError(w, http.StatusConflict, "KOMPONEN_TERPAKAI",
				"komponen yang sudah memiliki penugasan atau hasil tidak dapat dihapus, dipindah rubrik, atau diubah bobotnya")
		default:
			tulisError(w, http.StatusInternalServerError, "KESALAHAN_SERVER", "terjadi kesalahan pada server")
		}
		return
	}
	if data == nil {
		data = []repository.KomponenItem{}
	}
	// Seluruh daftar baru dalam satu halaman (maksimal 100 komponen, divalidasi service).
	tulisJSON(w, http.StatusOK, komponenList{Data: data, Halaman: 1, PerHalaman: len(data), Total: len(data)})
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
