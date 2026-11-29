package http

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/service"
)

// auditLister dipisah sebagai interface agar handler mudah dites dengan fake.
type auditLister interface {
	Daftar(ctx context.Context, p service.ParamAudit) (*service.HasilAudit, error)
}

type AuditHandler struct {
	svc auditLister
}

func NewAuditHandler(svc auditLister) *AuditHandler {
	return &AuditHandler{svc: svc}
}

// Rute mendaftarkan rute audit; diteruskan ke NewRouter sebagai RegistrasiRute.
func (h *AuditHandler) Rute(mux *http.ServeMux, jwtSecret []byte) {
	mux.Handle("GET /api/v1/audit",
		RequireAuth(jwtSecret, "koordinator")(http.HandlerFunc(h.Daftar)))
}

type auditItem struct {
	ID           int64           `json:"id"`
	Waktu        time.Time       `json:"waktu"`
	Aktor        string          `json:"aktor"`
	Aksi         string          `json:"aksi"`
	KodeKelompok *string         `json:"kode_kelompok"`
	Komponen     *string         `json:"komponen"`
	NilaiLama    json.RawMessage `json:"nilai_lama"`
	NilaiBaru    json.RawMessage `json:"nilai_baru"`
	Alasan       *string         `json:"alasan"`
}

type auditList struct {
	Data       []auditItem `json:"data"`
	Halaman    int         `json:"halaman"`
	PerHalaman int         `json:"per_halaman"`
	Total      int         `json:"total"`
}

// Daftar GET /api/v1/audit?kode_kelompok=&komponen=&halaman=&per_halaman=
func (h *AuditHandler) Daftar(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	halaman, ok1 := bacaAngkaQuery(q.Get("halaman"), 1, 1, 1_000_000)
	perHalaman, ok2 := bacaAngkaQuery(q.Get("per_halaman"), 20, 1, 100)
	if !ok1 || !ok2 {
		tulisError(w, http.StatusUnprocessableEntity, "VALIDASI_GAGAL",
			"halaman harus bilangan bulat >= 1 dan per_halaman 1 sampai 100")
		return
	}

	hasil, err := h.svc.Daftar(r.Context(), service.ParamAudit{
		KodeKelompok: q.Get("kode_kelompok"),
		Komponen:     q.Get("komponen"),
		Halaman:      halaman,
		PerHalaman:   perHalaman,
	})
	if err != nil {
		tulisError(w, http.StatusInternalServerError, "KESALAHAN_SERVER", "terjadi kesalahan pada server")
		return
	}

	out := auditList{
		Data:       make([]auditItem, 0, len(hasil.Data)),
		Halaman:    hasil.Halaman,
		PerHalaman: hasil.PerHalaman,
		Total:      hasil.Total,
	}
	for _, b := range hasil.Data {
		out.Data = append(out.Data, auditItem{
			ID: b.ID, Waktu: b.Waktu, Aktor: b.Aktor, Aksi: b.Aksi,
			KodeKelompok: b.KodeKelompok, Komponen: b.Komponen,
			NilaiLama: b.NilaiLama, NilaiBaru: b.NilaiBaru, Alasan: b.Alasan,
		})
	}
	tulisJSON(w, http.StatusOK, out)
}

// bacaAngkaQuery: string kosong memakai bawaan; selain itu harus bilangan bulat di [min, maks].
func bacaAngkaQuery(s string, bawaan, min, maks int) (int, bool) {
	if s == "" {
		return bawaan, true
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < min || n > maks {
		return 0, false
	}
	return n, true
}
