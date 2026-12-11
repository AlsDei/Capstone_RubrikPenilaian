package http

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// E6: batas panjang catatan (<= 2000) dan alasan (10 sampai 500) lewat HTTP penuh.

func (l *lingkunganMatriks) kriteriaUji(t *testing.T) []int64 {
	t.Helper()
	rows, err := l.db.Query(`SELECT k.id FROM kriteria k JOIN komponen km ON km.rubrik_id = k.rubrik_id
		WHERE km.kode = 'user-requirement' ORDER BY k.id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		out = append(out, id)
	}
	return out
}

func TestE6BatasCatatanPenilaian(t *testing.T) {
	l := siapkanMatriks(t)
	kriteria := l.kriteriaUji(t)
	jalur := fmt.Sprintf("/api/v1/penugasan/%d/penilaian", l.penugasanDosen1)
	body := func(catatan string) string {
		skor := make([]map[string]any, len(kriteria))
		for i, k := range kriteria {
			skor[i] = map[string]any{"kriteria_id": k, "nilai": 80}
		}
		b, _ := json.Marshal(map[string]any{"catatan": catatan, "skor": skor})
		return string(b)
	}
	for _, tc := range []struct {
		nama    string
		catatan string
		want    int
	}{
		{"kosong", "", http.StatusOK},
		{"2000 karakter", strings.Repeat("a", 2000), http.StatusOK},
		{"2000 karakter multibyte", strings.Repeat("é", 2000), http.StatusOK},
		{"2001 karakter", strings.Repeat("a", 2001), http.StatusUnprocessableEntity},
		{"2001 karakter multibyte", strings.Repeat("é", 2001), http.StatusUnprocessableEntity},
	} {
		if got := l.panggilDenganBody(t, "PUT", jalur, l.token["dosen"], body(tc.catatan)); got != tc.want {
			t.Errorf("PUT catatan %s: %d, want %d", tc.nama, got, tc.want)
		}
	}
}

func TestE6BatasAlasanBukaKembali(t *testing.T) {
	l := siapkanMatriks(t)
	jalur := "/api/v1/hasil/" + l.kelompokA + "/user-requirement/buka-kembali"
	for _, tc := range []struct {
		nama   string
		body   string
		tolak  bool // 422 karena alasan; selain itu lolos validasi (komponen belum final -> 409)
		alasan string
	}{
		{nama: "tanpa body", body: ``, tolak: true},
		{nama: "alasan kosong", alasan: "", tolak: true},
		{nama: "9 karakter", alasan: strings.Repeat("a", 9), tolak: true},
		{nama: "10 karakter", alasan: strings.Repeat("a", 10)},
		{nama: "500 karakter", alasan: strings.Repeat("a", 500)},
		{nama: "501 karakter", alasan: strings.Repeat("a", 501), tolak: true},
		{nama: "9 karakter diapit spasi (trim)", alasan: "   " + strings.Repeat("a", 9) + "   ", tolak: true},
		{nama: "spasi saja", alasan: strings.Repeat(" ", 20), tolak: true},
	} {
		body := tc.body
		if body == "" && tc.nama != "tanpa body" {
			b, _ := json.Marshal(map[string]string{"alasan": tc.alasan})
			body = string(b)
		}
		req := httptest.NewRequest("POST", jalur, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+l.token["koordinator"])
		rec := httptest.NewRecorder()
		l.router.ServeHTTP(rec, req)
		if tc.tolak && rec.Code != http.StatusUnprocessableEntity {
			t.Errorf("%s: %d, want 422", tc.nama, rec.Code)
		}
		if !tc.tolak && rec.Code != http.StatusConflict {
			t.Errorf("%s: %d, want 409 (lolos validasi, komponen belum final)", tc.nama, rec.Code)
		}
	}
}

// Injeksi SQL pada filter kode_kelompok dan komponen: nilai jahat diperlakukan sebagai data biasa
// (tidak cocok dengan baris mana pun), tidak pernah 5xx, dan tabel tetap utuh.
func TestInjeksiSQLFilterKelompokDanKomponen(t *testing.T) {
	l := siapkanMatriks(t)
	hitung := func(tabel string) (n int) {
		t.Helper()
		if err := l.db.QueryRow(`SELECT count(*) FROM ` + tabel).Scan(&n); err != nil {
			t.Fatalf("tabel %s rusak setelah injeksi: %v", tabel, err)
		}
		return
	}
	// Hanya keberadaan tabel yang dicek: paket lain menulis ke database yang sama secara paralel,
	// sehingga jumlah baris global tidak stabil.
	tabel := []string{"audit_log", "penugasan", "hasil_komponen", "kelompok", "pengguna", "komponen"}

	payload := []string{
		`' OR '1'='1`,
		`' OR 1=1 --`,
		`x'; DROP TABLE audit_log; --`,
		`" OR ""="`,
		`') UNION SELECT NULL,NULL,NULL --`,
		`%`,
		`_`,
		`\`,
		"x\x00y",
	}
	daftar := []string{"/api/v1/hasil", "/api/v1/penugasan", "/api/v1/audit"}
	for _, jalur := range daftar {
		for _, p := range payload {
			for _, kunci := range []string{"kode_kelompok", "komponen"} {
				u := jalur + "?" + kunci + "=" + url.QueryEscape(p)
				req := httptest.NewRequest("GET", u, nil)
				req.Header.Set("Authorization", "Bearer "+l.token["koordinator"])
				rec := httptest.NewRecorder()
				l.router.ServeHTTP(rec, req)
				if rec.Code >= 500 {
					t.Errorf("%s: status %d (galat server)", u, rec.Code)
					continue
				}
				if rec.Code == http.StatusOK {
					var r struct {
						Total int `json:"total"`
					}
					if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
						t.Errorf("%s: body bukan JSON: %v", u, err)
					} else if r.Total != 0 {
						t.Errorf("%s: total=%d, payload seharusnya tidak cocok dengan baris mana pun", u, r.Total)
					}
				}
			}
		}
	}

	// Parameter jalur: kode_kelompok dan komponen jahat tidak ditemukan, bukan galat server.
	for _, p := range payload {
		for _, u := range []string{
			"/api/v1/hasil/" + url.PathEscape(p) + "/user-requirement",
			"/api/v1/hasil/" + l.kelompokA + "/" + url.PathEscape(p),
			"/api/v1/kelompok/" + url.PathEscape(p) + "/nilai",
		} {
			req := httptest.NewRequest("GET", u, nil)
			req.Header.Set("Authorization", "Bearer "+l.token["koordinator"])
			rec := httptest.NewRecorder()
			l.router.ServeHTTP(rec, req)
			if rec.Code >= 500 || rec.Code == http.StatusOK {
				t.Errorf("%s: status %d, want 4xx", u, rec.Code)
			}
		}
	}

	// Kontrol: filter sah tetap bekerja (kelompok uji punya 2 penugasan), jadi 0 di atas bukan karena filter rusak.
	req := httptest.NewRequest("GET", "/api/v1/penugasan?kode_kelompok="+url.QueryEscape(l.kelompokA), nil)
	req.Header.Set("Authorization", "Bearer "+l.token["koordinator"])
	rec := httptest.NewRecorder()
	l.router.ServeHTTP(rec, req)
	var r struct {
		Total int `json:"total"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil || r.Total != 2 {
		t.Errorf("kontrol filter sah: status %d total %d err %v, want total 2", rec.Code, r.Total, err)
	}

	for _, tb := range tabel {
		hitung(tb) // gagal bila tabel hilang atau rusak
	}
	var penugasanUji int
	if err := l.db.QueryRow(`SELECT count(*) FROM penugasan WHERE kode_kelompok = $1`, l.kelompokA).Scan(&penugasanUji); err != nil || penugasanUji != 2 {
		t.Errorf("data uji berubah setelah injeksi: penugasan = %d (err %v), want 2", penugasanUji, err)
	}
}

// Escape \u0000 di badan JSON menghasilkan byte NUL pada teks dan ditolak PostgreSQL; harus 400, bukan 500.
func TestBodyJSONDenganNULDitolak(t *testing.T) {
	l := siapkanMatriks(t)
	for _, tc := range []struct{ nama, metode, jalur, token, body string }{
		{"catatan penilaian", "PUT", fmt.Sprintf("/api/v1/penugasan/%d/penilaian", l.penugasanDosen1), l.token["dosen"], `{"catatan":"a\u0000b","skor":[]}`},
		{"penilai penugasan", "POST", "/api/v1/penugasan", l.token["koordinator"], `{"penilai":"x\u0000y","kode_kelompok":"` + l.kelompokA + `","komponen":"user-requirement"}`},
		{"alasan buka kembali", "POST", "/api/v1/hasil/" + l.kelompokA + "/user-requirement/buka-kembali", l.token["koordinator"], `{"alasan":"alasan\u0000panjang"}`},
	} {
		if got := l.panggilDenganBody(t, tc.metode, tc.jalur, tc.token, tc.body); got != http.StatusBadRequest {
			t.Errorf("%s: %d, want 400", tc.nama, got)
		}
	}
}
