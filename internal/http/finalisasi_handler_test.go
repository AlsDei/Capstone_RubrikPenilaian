package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/domain"
	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/repository"
	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/service"
)

type fakeHasil struct {
	aksi                  string
	aktor, kode, komponen string
	alasan                string
	hasil                 *repository.HasilItem
	err                   error
}

func (f *fakeHasil) Finalisasi(_ context.Context, aktor, kode, komponen string) (*repository.HasilItem, error) {
	f.aksi, f.aktor, f.kode, f.komponen = "finalisasi", aktor, kode, komponen
	return f.hasil, f.err
}

func (f *fakeHasil) BukaKembali(_ context.Context, aktor, kode, komponen, alasan string) (*repository.HasilItem, error) {
	f.aksi, f.aktor, f.kode, f.komponen, f.alasan = "buka-kembali", aktor, kode, komponen, alasan
	return f.hasil, f.err
}

func (f *fakeHasil) Rilis(_ context.Context, aktor, kode, komponen string) (*repository.HasilItem, error) {
	f.aksi, f.aktor, f.kode, f.komponen = "rilis", aktor, kode, komponen
	return f.hasil, f.err
}

func panggilHasil(t *testing.T, f *fakeHasil, peran, aksi, body string) *httptest.ResponseRecorder {
	t.Helper()
	router := NewRouter(fakePinger{}, nil, rahasiaTes, NewHasilHandler(f).Rute)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/hasil/CP-2026-1-01/user-requirement/"+aksi, strings.NewReader(body))
	if peran != "" {
		req.Header.Set("Authorization", "Bearer "+tokenTes(t, peran))
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func kodeGalatHasil(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var out struct {
		Error struct {
			Kode string `json:"kode"`
		} `json:"error"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&out); err != nil {
		t.Fatalf("body bukan format galat: %v", err)
	}
	return out.Error.Kode
}

func TestHasilHanyaKoordinator(t *testing.T) {
	nilai := "81.50"
	for _, aksi := range []string{"finalisasi", "buka-kembali", "rilis"} {
		for _, tc := range []struct {
			peran string
			want  int
		}{
			{"", http.StatusUnauthorized},
			{"mahasiswa", http.StatusForbidden},
			{"dosen", http.StatusForbidden},
			{"mitra", http.StatusForbidden},
			{"koordinator", http.StatusOK},
		} {
			t.Run(aksi+"/peran="+tc.peran, func(t *testing.T) {
				f := &fakeHasil{hasil: &repository.HasilItem{Status: "final", NilaiGabungan: &nilai}}
				body := ""
				if aksi == "buka-kembali" {
					body = `{"alasan":"koreksi skor kriteria pertama"}`
				}
				if rec := panggilHasil(t, f, tc.peran, aksi, body); rec.Code != tc.want {
					t.Fatalf("status = %d, want %d", rec.Code, tc.want)
				}
			})
		}
	}
}

func TestHasilSukses(t *testing.T) {
	nilai := "81.50"
	f := &fakeHasil{hasil: &repository.HasilItem{
		KodeKelompok: "CP-2026-1-01", Komponen: "user-requirement", Status: "final",
		NilaiGabungan: &nilai, JumlahPenugasan: 2, JumlahDikirim: 2,
	}}
	rec := panggilHasil(t, f, "koordinator", "finalisasi", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if f.aksi != "finalisasi" || f.aktor != "U1" || f.kode != "CP-2026-1-01" || f.komponen != "user-requirement" {
		t.Fatalf("argumen salah: %+v", f)
	}
	var out map[string]any
	_ = json.NewDecoder(rec.Body).Decode(&out)
	if out["status"] != "final" || out["nilai_gabungan"] != "81.50" || out["perlu_kalibrasi"] != false {
		t.Fatalf("respons salah: %v", out)
	}
}

func TestHasilPemetaanGalat(t *testing.T) {
	tests := []struct {
		err    error
		status int
		kode   string
	}{
		{service.ErrHasilTidakAda, http.StatusNotFound, "TIDAK_DITEMUKAN"},
		{domain.ErrBelumLengkap, http.StatusConflict, "BELUM_LENGKAP"},
		{domain.ErrPerluKalibrasi, http.StatusConflict, "PERLU_KALIBRASI"},
		{domain.ErrStatusTidakValid, http.StatusConflict, "STATUS_TIDAK_VALID"},
		{domain.ErrBelumFinal, http.StatusConflict, "BELUM_FINAL"},
		{service.ErrSedangDiproses, http.StatusConflict, "SEDANG_DIPROSES"},
		{domain.ErrAlasanTidakValid, http.StatusUnprocessableEntity, "VALIDASI_GAGAL"},
		{errors.New("db mati"), http.StatusInternalServerError, "KESALAHAN_SERVER"},
	}
	for _, tc := range tests {
		t.Run(tc.kode, func(t *testing.T) {
			f := &fakeHasil{err: tc.err}
			rec := panggilHasil(t, f, "koordinator", "finalisasi", "")
			if rec.Code != tc.status || kodeGalatHasil(t, rec) != tc.kode {
				t.Fatalf("status = %d, want %d", rec.Code, tc.status)
			}
		})
	}
}

func TestBukaKembaliBody(t *testing.T) {
	t.Run("alasan diteruskan apa adanya", func(t *testing.T) {
		f := &fakeHasil{hasil: &repository.HasilItem{Status: "berjalan"}}
		rec := panggilHasil(t, f, "koordinator", "buka-kembali", `{"alasan":"  koreksi skor  "}`)
		if rec.Code != http.StatusOK || f.alasan != "  koreksi skor  " {
			t.Fatalf("status=%d alasan=%q (pemangkasan dilakukan service, bukan handler)", rec.Code, f.alasan)
		}
	})
	t.Run("JSON rusak 400", func(t *testing.T) {
		f := &fakeHasil{}
		rec := panggilHasil(t, f, "koordinator", "buka-kembali", `{"alasan":`)
		if rec.Code != http.StatusBadRequest || kodeGalatHasil(t, rec) != "PERMINTAAN_RUSAK" || f.aksi != "" {
			t.Fatalf("status = %d aksi=%q", rec.Code, f.aksi)
		}
	})
	t.Run("field tak dikenal 400", func(t *testing.T) {
		f := &fakeHasil{}
		rec := panggilHasil(t, f, "koordinator", "buka-kembali", `{"alasan":"koreksi skor kriteria","lain":1}`)
		if rec.Code != http.StatusBadRequest || f.aksi != "" {
			t.Fatalf("status = %d aksi=%q, want 400 dan service tidak dipanggil", rec.Code, f.aksi)
		}
	})
	t.Run("body lebih dari 1 MB 400", func(t *testing.T) {
		f := &fakeHasil{}
		besar := `{"alasan":"` + strings.Repeat("a", 1<<20) + `"}`
		rec := panggilHasil(t, f, "koordinator", "buka-kembali", besar)
		if rec.Code != http.StatusBadRequest || f.aksi != "" {
			t.Fatalf("status = %d aksi=%q, want 400 dan service tidak dipanggil", rec.Code, f.aksi)
		}
	})
	t.Run("tanpa alasan atau body kosong 422 (AC-8)", func(t *testing.T) {
		for _, body := range []string{``, `{}`, `{"alasan":""}`} {
			f := &fakeHasil{err: domain.ErrAlasanTidakValid}
			rec := panggilHasil(t, f, "koordinator", "buka-kembali", body)
			if rec.Code != http.StatusUnprocessableEntity {
				t.Fatalf("body %q: status = %d, want 422", body, rec.Code)
			}
		}
	})
}
