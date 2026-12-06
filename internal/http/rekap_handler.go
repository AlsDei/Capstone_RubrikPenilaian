package http

import (
	"context"
	"encoding/csv"
	"errors"
	"net/http"
	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/service"
)

type RekapUseCase interface {
	Rekap(ctx context.Context, tingkat string, paginate bool, halaman, perHalaman int) (*service.RekapHasil, error)
}

type RekapHandler struct {
	svc RekapUseCase
}

func NewRekapHandler(svc RekapUseCase) *RekapHandler {
	return &RekapHandler{svc: svc}
}

// Rute mendaftarkan rute rekap; diteruskan ke NewRouter sebagai RegistrasiRute.
func (h *RekapHandler) Rute(mux *http.ServeMux, jwtSecret []byte) {
	mux.Handle("GET /api/v1/rekap",
		RequireAuth(jwtSecret, "koordinator")(http.HandlerFunc(h.Rekap)))
}

type rekapListResponse struct {
	Data       []service.RekapItem `json:"data"`
	Halaman    int                 `json:"halaman"`
	PerHalaman int                 `json:"per_halaman"`
	Total      int                 `json:"total"`
}

// Rekap, GET /api/v1/rekap?tingkat=kelompok|mahasiswa&format=json|csv
func (h *RekapHandler) Rekap(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	tingkat := q.Get("tingkat")
	if tingkat == "" {
		tingkat = "kelompok"
	}
	if tingkat != "kelompok" && tingkat != "mahasiswa" {
		tulisError(w, http.StatusUnprocessableEntity, "VALIDASI_GAGAL", "tingkat harus 'kelompok' atau 'mahasiswa'")
		return
	}

	format := q.Get("format")
	if format == "" {
		format = "json"
	}
	if format != "json" && format != "csv" {
		tulisError(w, http.StatusUnprocessableEntity, "VALIDASI_GAGAL", "format harus 'json' atau 'csv'")
		return
	}

	halaman, ok1 := bacaAngkaQuery(q.Get("halaman"), 1, 1, 1_000_000)
	perHalaman, ok2 := bacaAngkaQuery(q.Get("per_halaman"), 20, 1, 100)
	if !ok1 || !ok2 {
		tulisError(w, http.StatusUnprocessableEntity, "VALIDASI_GAGAL",
			"halaman harus bilangan bulat >= 1 dan per_halaman 1 sampai 100")
		return
	}

	hasil, err := h.svc.Rekap(r.Context(), tingkat, format == "json", halaman, perHalaman)
	if errors.Is(err, service.ErrRekapBelumLengkap) {
		tulisError(w, http.StatusConflict, "BELUM_LENGKAP", "belum seluruh komponen berstatus final")
		return
	}
	if err != nil {
		tulisError(w, http.StatusInternalServerError, "KESALAHAN_SERVER", "terjadi kesalahan pada server")
		return
	}

	if format == "csv" {
		tulisRekapCSV(w, tingkat, hasil)
		return
	}

	tulisJSON(w, http.StatusOK, rekapListResponse{
		Data:       hasil.Data,
		Halaman:    hasil.Halaman,
		PerHalaman: hasil.PerHalaman,
		Total:      hasil.Total,
	})
}

func tulisRekapCSV(w http.ResponseWriter, tingkat string, hasil *service.RekapHasil) {
	filename := "rekap-" + tingkat + ".csv"
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	w.WriteHeader(http.StatusOK)

	cw := csv.NewWriter(w)
	header := []string{"kode_kelompok", "nama_kelompok"}
	if tingkat == "mahasiswa" {
		header = append(header, "nrp", "nama_mahasiswa")
	}
	header = append(header, hasil.DaftarKodeKomponen...)
	header = append(header, "nilai_akhir")
	_ = cw.Write(header)

	for _, item := range hasil.Data {
		row := []string{item.KodeKelompok, item.NamaKelompok}
		if tingkat == "mahasiswa" {
			nrp, nama := "", ""
			if item.NRP != nil {
				nrp = *item.NRP
			}
			if item.NamaMahasiswa != nil {
				nama = *item.NamaMahasiswa
			}
			row = append(row, nrp, nama)
		}
		for _, k := range item.Komponen {
			row = append(row, k.NilaiGabungan)
		}
		row = append(row, item.NilaiAkhir)
		_ = cw.Write(row)
	}
	cw.Flush()
}
