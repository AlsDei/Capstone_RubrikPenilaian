package http

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/repository"
	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/service"
	"io"
	"net/http"
	"strconv"
)

// PenilaianUseCase untuk unit test.
type PenilaianUseCase interface {
	ListTugas(ctx context.Context, penilai string, halaman, perHalaman int) ([]repository.TugasItem, int, error)
	GetPenilaian(ctx context.Context, penugasanID int64, aktor, peran string) (*repository.PenilaianDetail, error)
	SimpanDraf(ctx context.Context, penugasanID int64, aktor, catatan string, skor []repository.SkorItem) (*repository.PenilaianDetail, error)
	KirimPenilaian(ctx context.Context, penugasanID int64, aktor string, catatan *string, skor []repository.SkorItem) (*repository.PenilaianDetail, error)
}

type PenilaianHandler struct {
	svc PenilaianUseCase
}

func NewPenilaianHandler(svc PenilaianUseCase) *PenilaianHandler {
	return &PenilaianHandler{svc: svc}
}

// Rute mendaftarkan rute penilaian diteruskan ke NewRouter sebagai RegistrasiRute.
func (h *PenilaianHandler) Rute(mux *http.ServeMux, jwtSecret []byte) {
	mux.Handle("GET /api/v1/penilai/tugas",
		RequireAuth(jwtSecret, "dosen", "mitra")(http.HandlerFunc(h.ListTugas)))
	mux.Handle("GET /api/v1/penugasan/{id}/penilaian",
		RequireAuth(jwtSecret, "dosen", "mitra", "koordinator")(http.HandlerFunc(h.GetPenilaian)))
	mux.Handle("PUT /api/v1/penugasan/{id}/penilaian",
		RequireAuth(jwtSecret, "dosen", "mitra")(http.HandlerFunc(h.SimpanDraf)))
	mux.Handle("POST /api/v1/penugasan/{id}/penilaian/kirim",
		RequireAuth(jwtSecret, "dosen", "mitra")(http.HandlerFunc(h.KirimPenilaian)))
}

type tugasListResponse struct {
	Data       []repository.TugasItem `json:"data"`
	Halaman    int                    `json:"halaman"`
	PerHalaman int                    `json:"per_halaman"`
	Total      int                    `json:"total"`
}

type penilaianInputRequest struct {
	Skor    []repository.SkorItem `json:"skor"`
	Catatan *string               `json:"catatan"`
}

// ListTugas, GET /api/v1/penilai/tugas.
func (h *PenilaianHandler) ListTugas(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	halaman, ok1 := bacaAngkaQuery(q.Get("halaman"), 1, 1, 1_000_000)
	perHalaman, ok2 := bacaAngkaQuery(q.Get("per_halaman"), 20, 1, 100)
	if !ok1 || !ok2 {
		tulisError(w, http.StatusUnprocessableEntity, "VALIDASI_GAGAL", "parameter halaman atau per_halaman tidak valid")
		return
	}

	penilai := IdentitasDariContext(r.Context())
	data, total, err := h.svc.ListTugas(r.Context(), penilai, halaman, perHalaman)
	if err != nil {
		tulisError(w, http.StatusInternalServerError, "KESALAHAN_SERVER", "terjadi kesalahan pada server")
		return
	}

	tulisJSON(w, http.StatusOK, tugasListResponse{
		Data:       data,
		Halaman:    halaman,
		PerHalaman: perHalaman,
		Total:      total,
	})
}

// GetPenilaian, GET /api/v1/penugasan/{id}/penilaian.
func (h *PenilaianHandler) GetPenilaian(w http.ResponseWriter, r *http.Request) {
	id, ok := parseIDPath(r)
	if !ok {
		tulisError(w, http.StatusBadRequest, "PERMINTAAN_RUSAK", "id penugasan harus berupa angka positif")
		return
	}

	aktor := IdentitasDariContext(r.Context())
	peran := PeranDariContext(r.Context())
	detail, err := h.svc.GetPenilaian(r.Context(), id, aktor, peran)
	if err != nil {
		tulisErrorPenilaian(w, err)
		return
	}
	tulisJSON(w, http.StatusOK, detail)
}

// SimpanDraf, PUT /api/v1/penugasan/{id}/penilaian.
func (h *PenilaianHandler) SimpanDraf(w http.ResponseWriter, r *http.Request) {
	id, ok := parseIDPath(r)
	if !ok {
		tulisError(w, http.StatusBadRequest, "PERMINTAAN_RUSAK", "id penugasan harus berupa angka positif")
		return
	}

	var req penilaianInputRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		tulisError(w, http.StatusBadRequest, "PERMINTAAN_RUSAK", "body tidak dapat dibaca")
		return
	}
	catatan := ""
	if req.Catatan != nil {
		catatan = *req.Catatan
	}

	aktor := IdentitasDariContext(r.Context())
	detail, err := h.svc.SimpanDraf(r.Context(), id, aktor, catatan, req.Skor)
	if err != nil {
		tulisErrorPenilaian(w, err)
		return
	}
	tulisJSON(w, http.StatusOK, detail)
}

// KirimPenilaian, POST /api/v1/penugasan/{id}/penilaian/kirim.
func (h *PenilaianHandler) KirimPenilaian(w http.ResponseWriter, r *http.Request) {
	id, ok := parseIDPath(r)
	if !ok {
		tulisError(w, http.StatusBadRequest, "PERMINTAAN_RUSAK", "id penugasan harus berupa angka positif")
		return
	}

	var req penilaianInputRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil && !errors.Is(err, io.EOF) {
		tulisError(w, http.StatusBadRequest, "PERMINTAAN_RUSAK", "body tidak dapat dibaca")
		return
	}

	aktor := IdentitasDariContext(r.Context())
	detail, err := h.svc.KirimPenilaian(r.Context(), id, aktor, req.Catatan, req.Skor)
	if err != nil {
		tulisErrorPenilaian(w, err)
		return
	}
	tulisJSON(w, http.StatusOK, detail)
}

func parseIDPath(r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

func tulisErrorPenilaian(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrBukanMilikPenilai):
		tulisError(w, http.StatusForbidden, "DILARANG", "anda tidak berhak mengakses penugasan ini")
	case errors.Is(err, service.ErrPenugasanTidakAda):
		tulisError(w, http.StatusNotFound, "TIDAK_DITEMUKAN", "penugasan tidak ditemukan")
	case errors.Is(err, service.ErrNilaiTerkunci):
		tulisError(w, http.StatusConflict, "NILAI_TERKUNCI", "nilai komponen sudah final atau dirilis")
	case errors.Is(err, service.ErrSedangDiproses):
		tulisError(w, http.StatusConflict, "SEDANG_DIPROSES", "penilaian sedang diproses, silakan coba lagi")
	case errors.Is(err, service.ErrSkorTidakValid):
		tulisError(w, http.StatusUnprocessableEntity, "VALIDASI_GAGAL", "skor harus 0-100 dan semua kriteria rubrik wajib valid")
	default:
		tulisError(w, http.StatusInternalServerError, "KESALAHAN_SERVER", "terjadi kesalahan pada server")
	}
}
