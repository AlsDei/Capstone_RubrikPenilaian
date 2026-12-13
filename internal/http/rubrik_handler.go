package http

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/repository"
	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/service"
)

// RubrikUseCase dipisah sebagai interface agar handler mudah dites dengan fake.
type RubrikUseCase interface {
	Buat(ctx context.Context, in repository.RubrikMasuk) (*repository.RubrikDetail, error)
	Daftar(ctx context.Context, halaman, perHalaman int) ([]repository.RubrikRingkas, int, error)
	Detail(ctx context.Context, id int64) (*repository.RubrikDetail, error)
	Ubah(ctx context.Context, id int64, in repository.RubrikMasuk) (*repository.RubrikDetail, error)
	BuatVersi(ctx context.Context, id int64) (*repository.RubrikDetail, error)
	Hapus(ctx context.Context, id int64) error
}

type RubrikHandler struct {
	svc RubrikUseCase
}

func NewRubrikHandler(svc RubrikUseCase) *RubrikHandler {
	return &RubrikHandler{svc: svc}
}

// Rute mendaftarkan rute rubrik; diteruskan ke NewRouter sebagai RegistrasiRute.
func (h *RubrikHandler) Rute(mux *http.ServeMux, jwtSecret []byte) {
	koordinator := RequireAuth(jwtSecret, "koordinator")
	mux.Handle("POST /api/v1/rubrik", koordinator(http.HandlerFunc(h.Buat)))
	mux.Handle("GET /api/v1/rubrik", koordinator(http.HandlerFunc(h.Daftar)))
	mux.Handle("GET /api/v1/rubrik/{id}", koordinator(http.HandlerFunc(h.Detail)))
	mux.Handle("PUT /api/v1/rubrik/{id}", koordinator(http.HandlerFunc(h.Ubah)))
	mux.Handle("DELETE /api/v1/rubrik/{id}", koordinator(http.HandlerFunc(h.Hapus)))
	mux.Handle("POST /api/v1/rubrik/{id}/versi", koordinator(http.HandlerFunc(h.BuatVersi)))
}

type kriteriaRequest struct {
	Nama      string `json:"nama"`
	Bobot     int    `json:"bobot"`
	CPMK      int    `json:"cpmk"`
	Deskripsi string `json:"deskripsi"`
}

type rubrikRequest struct {
	Kode     string            `json:"kode"`
	Nama     string            `json:"nama"`
	Kriteria []kriteriaRequest `json:"kriteria"`
}

func (r rubrikRequest) keMasuk() repository.RubrikMasuk {
	m := repository.RubrikMasuk{Kode: r.Kode, Nama: r.Nama, Kriteria: make([]repository.KriteriaMasuk, len(r.Kriteria))}
	for i, k := range r.Kriteria {
		m.Kriteria[i] = repository.KriteriaMasuk{Nama: k.Nama, Bobot: k.Bobot, CPMK: k.CPMK, Deskripsi: k.Deskripsi}
	}
	return m
}

type rubrikList struct {
	Data       []repository.RubrikRingkas `json:"data"`
	Halaman    int                        `json:"halaman"`
	PerHalaman int                        `json:"per_halaman"`
	Total      int                        `json:"total"`
}

// bacaBodyJSON membaca body JSON sesuai E6: maksimal 1 MB, field tak dikenal ditolak.
// Bila gagal, respons 400 sudah ditulis dan hasilnya false.
func bacaBodyJSON(w http.ResponseWriter, r *http.Request, tujuan any) bool {
	return bacaBodyOpsi(w, r, tujuan, false)
}

// bacaBodyOpsi seperti bacaBodyJSON; bolehKosong menerima body kosong (tujuan dibiarkan nol).
func bacaBodyOpsi(w http.ResponseWriter, r *http.Request, tujuan any, bolehKosong bool) bool {
	mentah, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		tulisError(w, http.StatusBadRequest, "PERMINTAAN_RUSAK", "body tidak dapat dibaca")
		return false
	}
	// shortcut: pencocokan teks, jadi "\u0000" (garis miring literal) ikut ditolak; cukup untuk 400 yang aman.
	if bytes.Contains(mentah, []byte(`\u0000`)) {
		tulisError(w, http.StatusBadRequest, "PERMINTAAN_RUSAK", "body memuat karakter tidak valid")
		return false
	}
	dec := json.NewDecoder(bytes.NewReader(mentah))
	dec.DisallowUnknownFields()
	if err := dec.Decode(tujuan); err != nil && !(bolehKosong && errors.Is(err, io.EOF)) {
		tulisError(w, http.StatusBadRequest, "PERMINTAAN_RUSAK", "body tidak dapat dibaca")
		return false
	}
	return true
}

// Buat POST /api/v1/rubrik.
func (h *RubrikHandler) Buat(w http.ResponseWriter, r *http.Request) {
	var req rubrikRequest
	if !bacaBodyJSON(w, r, &req) {
		return
	}
	d, err := h.svc.Buat(r.Context(), req.keMasuk())
	if err != nil {
		tulisErrorRubrik(w, err)
		return
	}
	tulisJSON(w, http.StatusCreated, d)
}

// Daftar GET /api/v1/rubrik?halaman=&per_halaman=
func (h *RubrikHandler) Daftar(w http.ResponseWriter, r *http.Request) {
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
		tulisErrorRubrik(w, err)
		return
	}
	if data == nil {
		data = []repository.RubrikRingkas{} // JSON harus [] bukan null
	}
	tulisJSON(w, http.StatusOK, rubrikList{Data: data, Halaman: halaman, PerHalaman: perHalaman, Total: total})
}

// Detail GET /api/v1/rubrik/{id}.
func (h *RubrikHandler) Detail(w http.ResponseWriter, r *http.Request) {
	id, ok := parseIDPath(r)
	if !ok {
		tulisError(w, http.StatusBadRequest, "PERMINTAAN_RUSAK", "id rubrik harus berupa angka positif")
		return
	}
	d, err := h.svc.Detail(r.Context(), id)
	if err != nil {
		tulisErrorRubrik(w, err)
		return
	}
	tulisJSON(w, http.StatusOK, d)
}

// Ubah PUT /api/v1/rubrik/{id}.
func (h *RubrikHandler) Ubah(w http.ResponseWriter, r *http.Request) {
	id, ok := parseIDPath(r)
	if !ok {
		tulisError(w, http.StatusBadRequest, "PERMINTAAN_RUSAK", "id rubrik harus berupa angka positif")
		return
	}
	var req rubrikRequest
	if !bacaBodyJSON(w, r, &req) {
		return
	}
	d, err := h.svc.Ubah(r.Context(), id, req.keMasuk())
	if err != nil {
		tulisErrorRubrik(w, err)
		return
	}
	tulisJSON(w, http.StatusOK, d)
}

// BuatVersi POST /api/v1/rubrik/{id}/versi (tanpa body).
func (h *RubrikHandler) BuatVersi(w http.ResponseWriter, r *http.Request) {
	id, ok := parseIDPath(r)
	if !ok {
		tulisError(w, http.StatusBadRequest, "PERMINTAAN_RUSAK", "id rubrik harus berupa angka positif")
		return
	}
	d, err := h.svc.BuatVersi(r.Context(), id)
	if err != nil {
		tulisErrorRubrik(w, err)
		return
	}
	tulisJSON(w, http.StatusCreated, d)
}

// Hapus DELETE /api/v1/rubrik/{id}.
func (h *RubrikHandler) Hapus(w http.ResponseWriter, r *http.Request) {
	id, ok := parseIDPath(r)
	if !ok {
		tulisError(w, http.StatusBadRequest, "PERMINTAAN_RUSAK", "id rubrik harus berupa angka positif")
		return
	}
	if err := h.svc.Hapus(r.Context(), id); err != nil {
		tulisErrorRubrik(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func tulisErrorRubrik(w http.ResponseWriter, err error) {
	var ve *service.ValidasiError
	switch {
	case errors.As(err, &ve):
		tulisErrorDetail(w, http.StatusUnprocessableEntity, "VALIDASI_GAGAL", "input rubrik tidak valid", ve.Detail)
	case errors.Is(err, service.ErrRubrikTidakAda):
		tulisError(w, http.StatusNotFound, "TIDAK_DITEMUKAN", "rubrik tidak ditemukan")
	case errors.Is(err, service.ErrKodeRubrikSudahAda):
		tulisError(w, http.StatusConflict, "KODE_SUDAH_ADA", "kode rubrik sudah dipakai")
	case errors.Is(err, service.ErrRubrikTerkunci):
		tulisError(w, http.StatusConflict, "RUBRIK_TERKUNCI", "rubrik sudah dipakai menilai; buat versi baru untuk mengubahnya")
	case errors.Is(err, service.ErrRubrikDipakai):
		tulisError(w, http.StatusConflict, "RUBRIK_DIPAKAI", "rubrik masih dipakai komponen; ubah komponen lebih dulu")
	default:
		tulisError(w, http.StatusInternalServerError, "KESALAHAN_SERVER", "terjadi kesalahan pada server")
	}
}
