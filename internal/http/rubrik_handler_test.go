package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/repository"
	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/service"
)

type fakeRubrikSvc struct {
	masuk     repository.RubrikMasuk
	id        int64
	halaman   int
	per       int
	dipanggil int
	err       error
}

func (f *fakeRubrikSvc) Buat(_ context.Context, in repository.RubrikMasuk) (*repository.RubrikDetail, error) {
	f.dipanggil++
	f.masuk = in
	return &repository.RubrikDetail{ID: 7, Kode: in.Kode, Versi: 1, Nama: in.Nama, Kriteria: []repository.KriteriaDetail{}}, f.err
}
func (f *fakeRubrikSvc) Daftar(_ context.Context, halaman, perHalaman int) ([]repository.RubrikRingkas, int, error) {
	f.dipanggil++
	f.halaman, f.per = halaman, perHalaman
	return nil, 0, f.err
}
func (f *fakeRubrikSvc) Detail(_ context.Context, id int64) (*repository.RubrikDetail, error) {
	f.dipanggil++
	f.id = id
	return &repository.RubrikDetail{ID: id, Kriteria: []repository.KriteriaDetail{}}, f.err
}
func (f *fakeRubrikSvc) Ubah(_ context.Context, id int64, in repository.RubrikMasuk) (*repository.RubrikDetail, error) {
	f.dipanggil++
	f.id, f.masuk = id, in
	return &repository.RubrikDetail{ID: id, Kode: in.Kode, Kriteria: []repository.KriteriaDetail{}}, f.err
}
func (f *fakeRubrikSvc) BuatVersi(_ context.Context, id int64) (*repository.RubrikDetail, error) {
	f.dipanggil++
	f.id = id
	return &repository.RubrikDetail{ID: id + 1, Versi: 2, Kriteria: []repository.KriteriaDetail{}}, f.err
}
func (f *fakeRubrikSvc) Hapus(_ context.Context, id int64) error {
	f.dipanggil++
	f.id = id
	return f.err
}

func panggilRubrik(t *testing.T, f *fakeRubrikSvc, peran, metode, url, body string) *httptest.ResponseRecorder {
	t.Helper()
	router := NewRouter(fakePinger{}, nil, rahasiaTes, NewRubrikHandler(f).Rute)
	req := httptest.NewRequest(metode, url, strings.NewReader(body))
	if peran != "" {
		req.Header.Set("Authorization", "Bearer "+tokenTes(t, peran))
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

const bodyRubrikSah = `{"kode":"rubrik-baru","nama":"Rubrik Baru","kriteria":[
	{"nama":"A","bobot":60,"cpmk":1,"deskripsi":"uraian"},{"nama":"B","bobot":40,"cpmk":2}]}`

var rutRubrik = []struct{ metode, url, body string }{
	{"POST", "/api/v1/rubrik", bodyRubrikSah},
	{"GET", "/api/v1/rubrik", ""},
	{"GET", "/api/v1/rubrik/1", ""},
	{"PUT", "/api/v1/rubrik/1", bodyRubrikSah},
	{"DELETE", "/api/v1/rubrik/1", ""},
	{"POST", "/api/v1/rubrik/1/versi", ""},
}

func TestRubrikHanyaKoordinator(t *testing.T) {
	for _, r := range rutRubrik {
		for _, tc := range []struct {
			peran string
			want  int
		}{
			{"", http.StatusUnauthorized},
			{"mahasiswa", http.StatusForbidden},
			{"dosen", http.StatusForbidden},
			{"mitra", http.StatusForbidden},
		} {
			f := &fakeRubrikSvc{}
			rec := panggilRubrik(t, f, tc.peran, r.metode, r.url, r.body)
			if rec.Code != tc.want || f.dipanggil != 0 {
				t.Errorf("%s %s peran=%q: status=%d dipanggil=%d, want %d tanpa memanggil service",
					r.metode, r.url, tc.peran, rec.Code, f.dipanggil, tc.want)
			}
		}
	}
}

func TestRubrikBuatBerhasil(t *testing.T) {
	f := &fakeRubrikSvc{}
	rec := panggilRubrik(t, f, "koordinator", "POST", "/api/v1/rubrik", bodyRubrikSah)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body)
	}
	if f.masuk.Kode != "rubrik-baru" || len(f.masuk.Kriteria) != 2 ||
		f.masuk.Kriteria[0].Bobot != 60 || f.masuk.Kriteria[0].CPMK != 1 || f.masuk.Kriteria[0].Deskripsi != "uraian" {
		t.Fatalf("masukan ke service salah: %+v", f.masuk)
	}
	var out map[string]any
	if err := json.NewDecoder(rec.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"id", "kode", "versi", "nama", "terkunci", "dibuat_pada", "kriteria"} {
		if _, ada := out[k]; !ada {
			t.Errorf("respons tidak memuat %q: %v", k, out)
		}
	}
}

func TestRubrikBodyRusakAtauTidakDikenal(t *testing.T) {
	for nama, body := range map[string]string{
		"json rusak":        `{"kode":`,
		"field tak dikenal": `{"kode":"abc","nama":"x","kriteria":[],"lain":1}`,
		"tipe salah":        `{"kode":"abc","nama":"x","kriteria":[{"nama":"A","bobot":"60","cpmk":1}]}`,
		"bobot desimal":     `{"kode":"abc","nama":"x","kriteria":[{"nama":"A","bobot":60.5,"cpmk":1}]}`,
		"body kosong":       ``,
	} {
		for _, m := range []struct{ metode, url string }{{"POST", "/api/v1/rubrik"}, {"PUT", "/api/v1/rubrik/1"}} {
			f := &fakeRubrikSvc{}
			rec := panggilRubrik(t, f, "koordinator", m.metode, m.url, body)
			if rec.Code != http.StatusBadRequest || kodeGalat(t, rec) != "PERMINTAAN_RUSAK" || f.dipanggil != 0 {
				t.Errorf("%s %s: status=%d dipanggil=%d, want 400 PERMINTAAN_RUSAK", nama, m.metode, rec.Code, f.dipanggil)
			}
		}
	}
}

func TestRubrikBodyMelebihi1MB(t *testing.T) {
	besar := `{"kode":"abc","nama":"` + strings.Repeat("x", 1<<20+10) + `","kriteria":[]}`
	f := &fakeRubrikSvc{}
	rec := panggilRubrik(t, f, "koordinator", "POST", "/api/v1/rubrik", besar)
	if rec.Code != http.StatusBadRequest || f.dipanggil != 0 {
		t.Fatalf("status = %d dipanggil=%d, want 400 tanpa memanggil service", rec.Code, f.dipanggil)
	}
}

func TestRubrikPemetaanGalat(t *testing.T) {
	for _, tc := range []struct {
		err    error
		status int
		kode   string
	}{
		{&service.ValidasiError{Detail: map[string]string{"kriteria": "jumlah bobot harus tepat 100, saat ini 99"}}, 422, "VALIDASI_GAGAL"},
		{service.ErrRubrikTidakAda, 404, "TIDAK_DITEMUKAN"},
		{service.ErrKodeRubrikSudahAda, 409, "KODE_SUDAH_ADA"},
		{service.ErrRubrikTerkunci, 409, "RUBRIK_TERKUNCI"},
		{service.ErrRubrikDipakai, 409, "RUBRIK_DIPAKAI"},
		{context.DeadlineExceeded, 500, "KESALAHAN_SERVER"},
	} {
		for _, r := range rutRubrik {
			if r.metode == "GET" && r.url == "/api/v1/rubrik" {
				continue
			}
			rec := panggilRubrik(t, &fakeRubrikSvc{err: tc.err}, "koordinator", r.metode, r.url, r.body)
			if rec.Code != tc.status || kodeGalat(t, rec) != tc.kode {
				t.Errorf("%s %s err=%v: status=%d, want %d %s", r.metode, r.url, tc.err, rec.Code, tc.status, tc.kode)
			}
		}
	}
}

func TestRubrikValidasiMenyertakanDetail(t *testing.T) {
	err := &service.ValidasiError{Detail: map[string]string{"kriteria": "jumlah bobot harus tepat 100, saat ini 99"}}
	rec := panggilRubrik(t, &fakeRubrikSvc{err: err}, "koordinator", "POST", "/api/v1/rubrik", bodyRubrikSah)
	var out struct {
		Error struct {
			Kode   string            `json:"kode"`
			Detail map[string]string `json:"detail"`
		} `json:"error"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if out.Error.Detail["kriteria"] == "" {
		t.Fatalf("detail tidak ada: %+v", out)
	}
}

func TestRubrikIDTidakValid(t *testing.T) {
	for _, r := range []struct{ metode, url string }{
		{"GET", "/api/v1/rubrik/abc"}, {"GET", "/api/v1/rubrik/0"}, {"GET", "/api/v1/rubrik/-1"},
		{"PUT", "/api/v1/rubrik/abc"}, {"POST", "/api/v1/rubrik/abc/versi"},
	} {
		f := &fakeRubrikSvc{}
		rec := panggilRubrik(t, f, "koordinator", r.metode, r.url, bodyRubrikSah)
		if rec.Code != http.StatusBadRequest || f.dipanggil != 0 {
			t.Errorf("%s %s: status=%d dipanggil=%d, want 400", r.metode, r.url, rec.Code, f.dipanggil)
		}
	}
}

func TestRubrikIDDanVersiDiteruskan(t *testing.T) {
	f := &fakeRubrikSvc{}
	if rec := panggilRubrik(t, f, "koordinator", "PUT", "/api/v1/rubrik/42", bodyRubrikSah); rec.Code != 200 || f.id != 42 {
		t.Fatalf("PUT: status=%d id=%d", rec.Code, f.id)
	}
	if rec := panggilRubrik(t, f, "koordinator", "POST", "/api/v1/rubrik/42/versi", ""); rec.Code != 201 || f.id != 42 {
		t.Fatalf("versi: status=%d id=%d", rec.Code, f.id)
	}
}

func TestRubrikDaftar(t *testing.T) {
	f := &fakeRubrikSvc{}
	rec := panggilRubrik(t, f, "koordinator", "GET", "/api/v1/rubrik?halaman=2&per_halaman=5", "")
	if rec.Code != 200 || f.halaman != 2 || f.per != 5 {
		t.Fatalf("status=%d halaman=%d per=%d", rec.Code, f.halaman, f.per)
	}
	var out map[string]json.RawMessage
	if err := json.NewDecoder(rec.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if string(out["data"]) != "[]" {
		t.Fatalf("data = %s, want []", out["data"])
	}
	for _, q := range []string{"?halaman=0", "?per_halaman=101", "?halaman=x"} {
		f := &fakeRubrikSvc{}
		if rec := panggilRubrik(t, f, "koordinator", "GET", "/api/v1/rubrik"+q, ""); rec.Code != 422 || f.dipanggil != 0 {
			t.Errorf("%s: status=%d", q, rec.Code)
		}
	}
}

func TestRubrikHapusBerhasil204(t *testing.T) {
	f := &fakeRubrikSvc{}
	rec := panggilRubrik(t, f, "koordinator", "DELETE", "/api/v1/rubrik/5", "")
	if rec.Code != http.StatusNoContent || rec.Body.Len() != 0 || f.id != 5 {
		t.Fatalf("status=%d body=%q id=%d, want 204 kosong id=5", rec.Code, rec.Body.String(), f.id)
	}
}
