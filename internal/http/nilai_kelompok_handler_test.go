package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/auth"
	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/repository"
	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/service"
)

type fakeNilaiKelompokSvc struct {
	identitas, peran, kode string
	dipanggil              int
	hasil                  *repository.NilaiKelompok
	err                    error
}

func (f *fakeNilaiKelompokSvc) Ambil(_ context.Context, identitas, peran, kode string) (*repository.NilaiKelompok, error) {
	f.dipanggil++
	f.identitas, f.peran, f.kode = identitas, peran, kode
	return f.hasil, f.err
}

func panggilNilaiKelompok(t *testing.T, f *fakeNilaiKelompokSvc, identitas, peran, kode string) *httptest.ResponseRecorder {
	t.Helper()
	router := NewRouter(fakePinger{}, nil, rahasiaTes, NewNilaiKelompokHandler(f).Rute)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/kelompok/"+kode+"/nilai", nil)
	if peran != "" {
		tok, err := auth.CreateToken(identitas, peran, rahasiaTes, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+tok)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestNilaiKelompokPeranDiizinkan(t *testing.T) {
	for _, tc := range []struct {
		peran string
		want  int
	}{
		{"", 401}, {"dosen", 403}, {"mitra", 403}, {"mahasiswa", 200}, {"koordinator", 200},
	} {
		f := &fakeNilaiKelompokSvc{hasil: &repository.NilaiKelompok{Komponen: []repository.NilaiKomponen{}}}
		rec := panggilNilaiKelompok(t, f, "U1", tc.peran, "CP-1")
		if rec.Code != tc.want || (tc.want != 200 && f.dipanggil != 0) {
			t.Errorf("peran=%q: status=%d dipanggil=%d, want %d", tc.peran, rec.Code, f.dipanggil, tc.want)
		}
	}
}

func TestNilaiKelompokMeneruskanIdentitasPeranDanKode(t *testing.T) {
	f := &fakeNilaiKelompokSvc{hasil: &repository.NilaiKelompok{Komponen: []repository.NilaiKomponen{}}}
	panggilNilaiKelompok(t, f, "5025000001", "mahasiswa", "CP-2026-1-07")
	if f.identitas != "5025000001" || f.peran != "mahasiswa" || f.kode != "CP-2026-1-07" {
		t.Fatalf("service menerima %q %q %q", f.identitas, f.peran, f.kode)
	}
}

func TestNilaiKelompokPemetaanGalat(t *testing.T) {
	for _, tc := range []struct {
		err    error
		status int
		kode   string
	}{
		{service.ErrDilarangLihatKelompok, 403, "DILARANG"},
		{service.ErrKelompokTidakAda, 404, "TIDAK_DITEMUKAN"},
		{errors.New("db mati"), 500, "KESALAHAN_SERVER"},
	} {
		rec := panggilNilaiKelompok(t, &fakeNilaiKelompokSvc{err: tc.err}, "U1", "mahasiswa", "CP-1")
		if rec.Code != tc.status || kodeGalat(t, rec) != tc.kode {
			t.Errorf("err=%v: status=%d, want %d %s", tc.err, rec.Code, tc.status, tc.kode)
		}
	}
}

// AC-6: respons mahasiswa hanya memuat nilai gabungan; tidak ada kunci atau nilai yang menunjuk penilai.
func TestNilaiKelompokBentukResponsTanpaPenilai(t *testing.T) {
	f := &fakeNilaiKelompokSvc{hasil: &repository.NilaiKelompok{
		KodeKelompok: "CP-1", NamaKelompok: "Kelompok 1",
		Komponen: []repository.NilaiKomponen{{
			Kode: "user-requirement", Nama: "User Requirement", BobotKomponen: 25, NilaiGabungan: "81.50",
			Kriteria: []repository.NilaiKriteria{{Nama: "1.1", CPMK: 1, Bobot: 32, NilaiGabungan: "80.00"}},
			Catatan:  []string{"Sudah baik"},
		}},
	}}
	rec := panggilNilaiKelompok(t, f, "5025000001", "mahasiswa", "CP-1")
	if rec.Code != 200 {
		t.Fatalf("status = %d", rec.Code)
	}

	var out struct {
		KodeKelompok string `json:"kode_kelompok"`
		NamaKelompok string `json:"nama_kelompok"`
		Komponen     []struct {
			Kode          string `json:"kode"`
			BobotKomponen int    `json:"bobot_komponen"`
			NilaiGabungan string `json:"nilai_gabungan"`
			Kriteria      []struct {
				Nama          string `json:"nama"`
				CPMK          int    `json:"cpmk"`
				Bobot         int    `json:"bobot"`
				NilaiGabungan string `json:"nilai_gabungan"`
			} `json:"kriteria"`
			Catatan []string `json:"catatan"`
		} `json:"komponen"`
	}
	raw := rec.Body.String()
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		t.Fatal(err)
	}
	if out.KodeKelompok != "CP-1" || len(out.Komponen) != 1 || out.Komponen[0].NilaiGabungan != "81.50" ||
		out.Komponen[0].Kriteria[0].NilaiGabungan != "80.00" || out.Komponen[0].Catatan[0] != "Sudah baik" {
		t.Fatalf("respons salah: %s", raw)
	}
	for _, terlarang := range []string{"penilai", "nama_penilai", "peran", "skor", "nilai_total", "penugasan", "selisih", "kalibrasi", "kriteria_id"} {
		if strings.Contains(raw, `"`+terlarang) {
			t.Errorf("respons memuat kunci terlarang %q: %s", terlarang, raw)
		}
	}
}

func TestNilaiKelompokKomponenKosongBerupaArray(t *testing.T) {
	f := &fakeNilaiKelompokSvc{hasil: &repository.NilaiKelompok{KodeKelompok: "CP-1", Komponen: []repository.NilaiKomponen{}}}
	rec := panggilNilaiKelompok(t, f, "5025000001", "mahasiswa", "CP-1")
	var out map[string]json.RawMessage
	if err := json.NewDecoder(rec.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if string(out["komponen"]) != "[]" {
		t.Fatalf("komponen = %s, want [] (AC-7)", out["komponen"])
	}
}
