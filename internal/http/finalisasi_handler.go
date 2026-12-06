package http

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/domain"
	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/repository"
	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/service"
)

// batasBodyHasil adalah ukuran maksimal body JSON (E6: 1 MB).
const batasBodyHasil = 1 << 20

// HasilUseCase dipisah sebagai interface agar handler mudah dites dengan fake.
type HasilUseCase interface {
	Finalisasi(ctx context.Context, aktor, kodeKelompok, komponen string) (*repository.HasilItem, error)
	BukaKembali(ctx context.Context, aktor, kodeKelompok, komponen, alasan string) (*repository.HasilItem, error)
	Rilis(ctx context.Context, aktor, kodeKelompok, komponen string) (*repository.HasilItem, error)
}

type HasilHandler struct {
	svc HasilUseCase
}

func NewHasilHandler(svc HasilUseCase) *HasilHandler {
	return &HasilHandler{svc: svc}
}

// Rute mendaftarkan rute hasil; diteruskan ke NewRouter sebagai RegistrasiRute.
func (h *HasilHandler) Rute(mux *http.ServeMux, jwtSecret []byte) {
	koordinator := RequireAuth(jwtSecret, "koordinator")
	mux.Handle("POST /api/v1/hasil/{kode_kelompok}/{komponen}/finalisasi",
		koordinator(http.HandlerFunc(h.Finalisasi)))
	mux.Handle("POST /api/v1/hasil/{kode_kelompok}/{komponen}/buka-kembali",
		koordinator(http.HandlerFunc(h.BukaKembali)))
	mux.Handle("POST /api/v1/hasil/{kode_kelompok}/{komponen}/rilis",
		koordinator(http.HandlerFunc(h.Rilis)))
}

// Finalisasi POST /api/v1/hasil/{kode_kelompok}/{komponen}/finalisasi
func (h *HasilHandler) Finalisasi(w http.ResponseWriter, r *http.Request) {
	hasil, err := h.svc.Finalisasi(r.Context(), IdentitasDariContext(r.Context()),
		r.PathValue("kode_kelompok"), r.PathValue("komponen"))
	if err != nil {
		tulisErrorHasil(w, err)
		return
	}
	tulisJSON(w, http.StatusOK, hasil)
}

type bukaKembaliRequest struct {
	Alasan string `json:"alasan"`
}

// BukaKembali POST /api/v1/hasil/{kode_kelompok}/{komponen}/buka-kembali
func (h *HasilHandler) BukaKembali(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, batasBodyHasil)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	var req bukaKembaliRequest
	// Body kosong diperlakukan sebagai alasan kosong (422), bukan JSON rusak (400).
	if err := dec.Decode(&req); err != nil && !errors.Is(err, io.EOF) {
		tulisError(w, http.StatusBadRequest, "PERMINTAAN_RUSAK", "body tidak dapat dibaca")
		return
	}
	hasil, err := h.svc.BukaKembali(r.Context(), IdentitasDariContext(r.Context()),
		r.PathValue("kode_kelompok"), r.PathValue("komponen"), req.Alasan)
	if err != nil {
		tulisErrorHasil(w, err)
		return
	}
	tulisJSON(w, http.StatusOK, hasil)
}

// Rilis POST /api/v1/hasil/{kode_kelompok}/{komponen}/rilis
func (h *HasilHandler) Rilis(w http.ResponseWriter, r *http.Request) {
	hasil, err := h.svc.Rilis(r.Context(), IdentitasDariContext(r.Context()),
		r.PathValue("kode_kelompok"), r.PathValue("komponen"))
	if err != nil {
		tulisErrorHasil(w, err)
		return
	}
	tulisJSON(w, http.StatusOK, hasil)
}

func tulisErrorHasil(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrHasilTidakAda):
		tulisError(w, http.StatusNotFound, "TIDAK_DITEMUKAN", "hasil kelompok dan komponen tidak ditemukan")
	case errors.Is(err, domain.ErrBelumLengkap):
		tulisError(w, http.StatusConflict, "BELUM_LENGKAP",
			"minimal 2 penilai harus sudah mengirim dan tidak boleh ada penugasan yang belum dikirim")
	case errors.Is(err, domain.ErrPerluKalibrasi):
		tulisError(w, http.StatusConflict, "PERLU_KALIBRASI", "masih ada kriteria yang perlu dikalibrasi")
	case errors.Is(err, domain.ErrStatusTidakValid):
		tulisError(w, http.StatusConflict, "STATUS_TIDAK_VALID", "status komponen tidak mengizinkan aksi ini")
	case errors.Is(err, domain.ErrBelumFinal):
		tulisError(w, http.StatusConflict, "BELUM_FINAL", "komponen harus final sebelum dirilis")
	case errors.Is(err, service.ErrSedangDiproses):
		tulisError(w, http.StatusConflict, "SEDANG_DIPROSES", "komponen sedang diproses, silakan coba lagi")
	case errors.Is(err, domain.ErrAlasanTidakValid):
		tulisError(w, http.StatusUnprocessableEntity, "VALIDASI_GAGAL", "alasan wajib diisi, 10 sampai 500 karakter")
	default:
		tulisError(w, http.StatusInternalServerError, "KESALAHAN_SERVER", "terjadi kesalahan pada server")
	}
}
