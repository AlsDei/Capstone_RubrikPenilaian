package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/repository"
	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/service"
)

// PenugasanUseCase dipisah sebagai interface agar handler mudah dites dengan fake.
type PenugasanUseCase interface {
	Tambah(ctx context.Context, aktor string, in repository.PenugasanBaru) (*repository.Penugasan, error)
	Hapus(ctx context.Context, aktor string, id int64) error
	Daftar(ctx context.Context, kodeKelompok, komponen string, halaman, perHalaman int) ([]repository.Penugasan, int, error)
}

type PenugasanHandler struct {
	svc PenugasanUseCase
}

func NewPenugasanHandler(svc PenugasanUseCase) *PenugasanHandler {
	return &PenugasanHandler{svc: svc}
}

// Rute mendaftarkan rute penugasan; diteruskan ke NewRouter sebagai RegistrasiRute.
func (h *PenugasanHandler) Rute(mux *http.ServeMux, jwtSecret []byte) {
	mux.Handle("GET /api/v1/penugasan",
		RequireAuth(jwtSecret, "koordinator")(http.HandlerFunc(h.Daftar)))
	mux.Handle("POST /api/v1/penugasan",
		RequireAuth(jwtSecret, "koordinator")(http.HandlerFunc(h.Tambah)))
	mux.Handle("DELETE /api/v1/penugasan/{id}",
		RequireAuth(jwtSecret, "koordinator")(http.HandlerFunc(h.Hapus)))
}

type penugasanRequest struct {
	Penilai      string `json:"penilai"`
	KodeKelompok string `json:"kode_kelompok"`
	Komponen     string `json:"komponen"`
}

type penugasanList struct {
	Data       []repository.Penugasan `json:"data"`
	Halaman    int                    `json:"halaman"`
	PerHalaman int                    `json:"per_halaman"`
	Total      int                    `json:"total"`
}

// Tambah POST /api/v1/penugasan.
func (h *PenugasanHandler) Tambah(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // E6: body maksimal 1 MB
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields() // E6: field tak dikenal ditolak
	var req penugasanRequest
	if err := dec.Decode(&req); err != nil {
		tulisError(w, http.StatusBadRequest, "PERMINTAAN_RUSAK", "body tidak dapat dibaca")
		return
	}

	p, err := h.svc.Tambah(r.Context(), IdentitasDariContext(r.Context()), repository.PenugasanBaru{
		Penilai:      req.Penilai,
		KodeKelompok: req.KodeKelompok,
		Komponen:     req.Komponen,
	})
	if err != nil {
		tulisErrorPenugasan(w, err)
		return
	}
	tulisJSON(w, http.StatusCreated, p)
}

// Hapus DELETE /api/v1/penugasan/{id}.
func (h *PenugasanHandler) Hapus(w http.ResponseWriter, r *http.Request) {
	id, ok := parseIDPath(r)
	if !ok {
		tulisError(w, http.StatusBadRequest, "PERMINTAAN_RUSAK", "id penugasan harus berupa angka positif")
		return
	}
	if err := h.svc.Hapus(r.Context(), IdentitasDariContext(r.Context()), id); err != nil {
		tulisErrorPenugasan(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Daftar GET /api/v1/penugasan?kode_kelompok=&komponen=&halaman=&per_halaman=
func (h *PenugasanHandler) Daftar(w http.ResponseWriter, r *http.Request) {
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
		tulisErrorPenugasan(w, err)
		return
	}
	if data == nil {
		data = []repository.Penugasan{} // JSON harus [] bukan null
	}
	tulisJSON(w, http.StatusOK, penugasanList{Data: data, Halaman: halaman, PerHalaman: perHalaman, Total: total})
}

func tulisErrorPenugasan(w http.ResponseWriter, err error) {
	var ve *service.ValidasiPenugasanError
	switch {
	case errors.As(err, &ve):
		tulisErrorDetail(w, http.StatusUnprocessableEntity, "VALIDASI_GAGAL", "input penugasan tidak valid", ve.Detail)
	case errors.Is(err, service.ErrDataPenugasanTidakAda), errors.Is(err, service.ErrPenugasanTidakAda):
		tulisError(w, http.StatusNotFound, "TIDAK_DITEMUKAN", "data tidak ditemukan")
	case errors.Is(err, service.ErrPenilaiMaksimal):
		tulisError(w, http.StatusConflict, "PENILAI_MAKSIMAL", "kelompok x komponen ini sudah memiliki 4 penilai")
	case errors.Is(err, service.ErrPenugasanDuplikat):
		tulisError(w, http.StatusConflict, "PENUGASAN_DUPLIKAT", "penilai sudah ditugaskan pada kelompok x komponen ini")
	case errors.Is(err, service.ErrPenugasanSudahDinilai):
		tulisError(w, http.StatusConflict, "PENUGASAN_SUDAH_DINILAI", "penilai sudah mengirim penilaian, penugasan tidak dapat dicabut")
	case errors.Is(err, service.ErrNilaiTerkunci):
		tulisError(w, http.StatusConflict, "NILAI_TERKUNCI", "nilai komponen sudah final atau dirilis")
	case errors.Is(err, service.ErrSedangDiproses):
		tulisError(w, http.StatusConflict, "SEDANG_DIPROSES", "komponen sedang diproses, silakan coba lagi")
	default:
		tulisError(w, http.StatusInternalServerError, "KESALAHAN_SERVER", "terjadi kesalahan pada server")
	}
}

// tulisErrorDetail menulis format error Kamus Data lengkap dengan field detail opsional
// (dipakai frontend untuk memetakan 422 ke field formulir).
func tulisErrorDetail(w http.ResponseWriter, status int, kode, pesan string, detail map[string]string) {
	var r struct {
		Error struct {
			Kode   string            `json:"kode"`
			Pesan  string            `json:"pesan"`
			Detail map[string]string `json:"detail,omitempty"`
		} `json:"error"`
	}
	r.Error.Kode = kode
	r.Error.Pesan = pesan
	r.Error.Detail = detail
	tulisJSON(w, status, r)
}
