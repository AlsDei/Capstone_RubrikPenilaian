package http

import (
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/auth"
	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/repository"
	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/service"
	_ "github.com/jackc/pgx/v5/stdlib"
)

// Tes matriks peran (E5/E9): setiap rute diuji untuk setiap peran lewat router yang dirakit
// dengan repository dan service asli di atas PostgreSQL, persis seperti cmd/server/main.go.

var semuaPeran = []string{"mahasiswa", "dosen", "mitra", "koordinator"}

// ruteMatriks adalah harapan independen dari kode: peran yang BOLEH memanggil tiap rute.
// Peran selain itu harus 403 dan tanpa token harus 401.
var ruteMatriks = []struct {
	metode, jalur string
	boleh         []string
}{
	{"GET", "/api/v1/audit", []string{"koordinator"}},
	{"GET", "/api/v1/penilai/tugas", []string{"dosen", "mitra"}},
	{"GET", "/api/v1/penugasan/{id}/penilaian", []string{"dosen", "mitra", "koordinator"}},
	{"PUT", "/api/v1/penugasan/{id}/penilaian", []string{"dosen", "mitra"}},
	{"POST", "/api/v1/penugasan/{id}/penilaian/kirim", []string{"dosen", "mitra"}},
	{"GET", "/api/v1/penugasan", []string{"koordinator"}},
	{"POST", "/api/v1/penugasan", []string{"koordinator"}},
	{"DELETE", "/api/v1/penugasan/{id}", []string{"koordinator"}},
	{"GET", "/api/v1/rekap", []string{"koordinator"}},
	{"POST", "/api/v1/hasil/{kode_kelompok}/{komponen}/finalisasi", []string{"koordinator"}},
	{"POST", "/api/v1/hasil/{kode_kelompok}/{komponen}/buka-kembali", []string{"koordinator"}},
	{"POST", "/api/v1/hasil/{kode_kelompok}/{komponen}/rilis", []string{"koordinator"}},
	{"GET", "/api/v1/hasil", []string{"koordinator"}},
	{"GET", "/api/v1/hasil/{kode_kelompok}/{komponen}", []string{"koordinator"}},
	{"GET", "/api/v1/komponen", []string{"koordinator"}},
	{"PUT", "/api/v1/komponen", []string{"koordinator"}},
	{"POST", "/api/v1/rubrik", []string{"koordinator"}},
	{"GET", "/api/v1/rubrik", []string{"koordinator"}},
	{"GET", "/api/v1/rubrik/{id}", []string{"koordinator"}},
	{"PUT", "/api/v1/rubrik/{id}", []string{"koordinator"}},
	{"DELETE", "/api/v1/rubrik/{id}", []string{"koordinator"}},
	{"POST", "/api/v1/rubrik/{id}/versi", []string{"koordinator"}},
	{"GET", "/api/v1/kelompok/{kode_kelompok}/nilai", []string{"mahasiswa", "koordinator"}},
}

// rute yang sengaja publik atau punya aturan sendiri (diuji di auth_handler_test dan ratelimit_test).
var ruteDikecualikanMatriks = map[string]bool{
	"GET /healthz":                     true,
	"POST /api/v1/auth/login":          true,
	"POST /api/v1/auth/ganti-password": true,
}

type lingkunganMatriks struct {
	db                          *sql.DB
	router                      http.Handler
	token                       map[string]string // peran -> token
	tokenDosen2                 string
	kelompokA, kelompokB        string
	penugasanDosen1, penugasan2 int64
}

func (l *lingkunganMatriks) panggil(t *testing.T, metode, jalur, token string) int {
	t.Helper()
	req := httptest.NewRequest(metode, jalur, strings.NewReader(`{}`))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	l.router.ServeHTTP(rec, req)
	return rec.Code
}

func siapkanMatriks(t *testing.T) *lingkunganMatriks {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL tidak diisi; tes integrasi dilewati")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := db.Ping(); err != nil {
		t.Fatalf("database tes tidak terjangkau: %v", err)
	}

	sfx := fmt.Sprintf("%d", time.Now().UnixNano())
	l := &lingkunganMatriks{db: db, token: map[string]string{}, kelompokA: "MP-A-" + sfx, kelompokB: "MP-B-" + sfx}
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := db.Exec(q, args...); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	pengguna := map[string]string{
		"mahasiswa": "MP-MHS-" + sfx, "dosen": "MP-DSN1-" + sfx, "mitra": "MP-MTR-" + sfx, "koordinator": "MP-KOR-" + sfx,
	}
	dosen2 := "MP-DSN2-" + sfx
	for peran, id := range pengguna {
		exec(`INSERT INTO pengguna (identitas, nama, peran, password_hash, harus_ganti_password) VALUES ($1,$1,$2,'x',FALSE)`, id, peran)
	}
	exec(`INSERT INTO pengguna (identitas, nama, peran, password_hash, harus_ganti_password) VALUES ($1,$1,'dosen','x',FALSE)`, dosen2)
	exec(`INSERT INTO kelompok (kode_kelompok, nama) VALUES ($1,$1),($2,$2)`, l.kelompokA, l.kelompokB)
	exec(`INSERT INTO anggota_kelompok (nrp, kode_kelompok) VALUES ($1,$2)`, pengguna["mahasiswa"], l.kelompokA)
	exec(`INSERT INTO hasil_komponen (kode_kelompok, komponen) VALUES ($1,'user-requirement')`, l.kelompokA)
	if err := db.QueryRow(`INSERT INTO penugasan (penilai, kode_kelompok, komponen) VALUES ($1,$2,'user-requirement') RETURNING id`,
		pengguna["dosen"], l.kelompokA).Scan(&l.penugasanDosen1); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`INSERT INTO penugasan (penilai, kode_kelompok, komponen) VALUES ($1,$2,'user-requirement') RETURNING id`,
		dosen2, l.kelompokA).Scan(&l.penugasan2); err != nil {
		t.Fatal(err)
	}

	buatToken := func(id, peran string) string {
		tok, err := auth.CreateToken(id, peran, rahasiaTes, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		return tok
	}
	for peran, id := range pengguna {
		l.token[peran] = buatToken(id, peran)
	}
	l.tokenDosen2 = buatToken(dosen2, "dosen")

	h := []RegistrasiRute{
		NewAuditHandler(service.NewAuditService(repository.NewAuditRepo(db))).Rute,
		NewPenilaianHandler(service.NewPenilaianService(repository.NewPenilaianRepo(db))).Rute,
		NewPenugasanHandler(service.NewPenugasanService(repository.NewPenugasanRepo(db))).Rute,
		NewRekapHandler(service.NewRekapService(repository.NewRekapRepo(db))).Rute,
		NewHasilHandler(service.NewFinalisasiService(repository.NewFinalisasiRepo(db))).Rute,
		NewHasilBacaHandler(service.NewHasilService(repository.NewHasilRepo(db))).Rute,
		NewKomponenHandler(service.NewKomponenService(repository.NewKomponenRepo(db))).Rute,
		NewRubrikHandler(service.NewRubrikService(repository.NewRubrikRepo(db))).Rute,
		NewNilaiKelompokHandler(service.NewNilaiKelompokService(repository.NewNilaiKelompokRepo(db))).Rute,
	}
	l.router = NewRouter(fakePinger{}, nil, rahasiaTes, h...)
	return l
}

// contoh mengisi parameter jalur; kelompok milik mahasiswa uji dipakai agar sel "sendiri" lolos.
func (l *lingkunganMatriks) contoh(jalur string) string {
	return strings.NewReplacer("{id}", "0", "{kode_kelompok}", l.kelompokA, "{komponen}", "user-requirement").Replace(jalur)
}

// Setiap rute di kode harus ada di matriks (dan sebaliknya), supaya rute baru tidak lolos tanpa uji peran.
func TestMatriksPeranMencakupSemuaRute(t *testing.T) {
	dalamMatriks := map[string]bool{}
	for _, r := range ruteMatriks {
		dalamMatriks[kunciRute(r.metode, r.jalur)] = true
	}
	var selisih []string
	for k, berkas := range ruteDiKode(t) {
		if !dalamMatriks[k] && !ruteDikecualikanMatriks[k] {
			selisih = append(selisih, "rute di kode belum ada di matriks: "+k+" ("+berkas+")")
		}
	}
	kode := ruteDiKode(t)
	for k := range dalamMatriks {
		if _, ada := kode[k]; !ada {
			selisih = append(selisih, "baris matriks tanpa rute di kode: "+k)
		}
	}
	sort.Strings(selisih)
	for _, s := range selisih {
		t.Error(s)
	}
}

// E5/E9: peran yang tidak diizinkan ditolak 403, tanpa token 401, peran yang diizinkan tidak ditolak.
func TestMatriksPeranSemuaRute(t *testing.T) {
	l := siapkanMatriks(t)
	for _, r := range ruteMatriks {
		jalur := l.contoh(r.jalur)
		boleh := map[string]bool{}
		for _, p := range r.boleh {
			boleh[p] = true
		}
		t.Run(r.metode+" "+r.jalur, func(t *testing.T) {
			if got := l.panggil(t, r.metode, jalur, ""); got != http.StatusUnauthorized {
				t.Errorf("tanpa token: %d, want 401", got)
			}
			for _, peran := range semuaPeran {
				got := l.panggil(t, r.metode, jalur, l.token[peran])
				if boleh[peran] {
					if got == http.StatusUnauthorized || got == http.StatusForbidden {
						t.Errorf("peran %s seharusnya boleh, dapat %d", peran, got)
					}
				} else if got != http.StatusForbidden {
					t.Errorf("peran %s seharusnya 403, dapat %d", peran, got)
				}
			}
		})
	}
}

// Sel "sendiri": penilai hanya menyentuh penugasannya, mahasiswa hanya kelompoknya (AC-2, AC-6).
func TestMatriksPeranSelSendiri(t *testing.T) {
	l := siapkanMatriks(t)
	pid := func(id int64) string { return fmt.Sprintf("/api/v1/penugasan/%d/penilaian", id) }

	cek := func(nama string, got, want int) {
		t.Helper()
		if got != want {
			t.Errorf("%s: %d, want %d", nama, got, want)
		}
	}
	// Dosen 1 pada penugasannya sendiri: tidak 403.
	if got := l.panggil(t, "GET", pid(l.penugasanDosen1), l.token["dosen"]); got != http.StatusOK {
		t.Errorf("dosen membaca penugasan sendiri: %d, want 200", got)
	}
	// Dosen 1 pada penugasan dosen 2: GET, PUT, kirim semuanya 403.
	cek("dosen GET penugasan orang lain", l.panggil(t, "GET", pid(l.penugasan2), l.token["dosen"]), http.StatusForbidden)
	cek("dosen PUT penugasan orang lain", l.panggilDenganBody(t, "PUT", pid(l.penugasan2), l.token["dosen"],
		`{"catatan":"x","skor":[{"kriteria_id":1,"nilai":50}]}`), http.StatusForbidden)
	cek("dosen kirim penugasan orang lain", l.panggil(t, "POST", pid(l.penugasan2)+"/kirim", l.token["dosen"]), http.StatusForbidden)
	// Sebaliknya: dosen 2 pada penugasan dosen 1.
	cek("dosen2 GET penugasan dosen1", l.panggil(t, "GET", pid(l.penugasanDosen1), l.tokenDosen2), http.StatusForbidden)
	// Mitra bukan pemilik penugasan dosen.
	cek("mitra GET penugasan dosen", l.panggil(t, "GET", pid(l.penugasanDosen1), l.token["mitra"]), http.StatusForbidden)
	// Koordinator boleh membaca penugasan siapa pun, tetapi tidak boleh menulis skor.
	cek("koordinator GET penugasan dosen", l.panggil(t, "GET", pid(l.penugasanDosen1), l.token["koordinator"]), http.StatusOK)
	cek("koordinator PUT skor", l.panggil(t, "PUT", pid(l.penugasanDosen1), l.token["koordinator"]), http.StatusForbidden)

	// Mahasiswa: kelompok sendiri 200; kelompok lain dan kelompok yang tidak ada sama-sama 403.
	nilai := func(k string) string { return "/api/v1/kelompok/" + k + "/nilai" }
	cek("mahasiswa kelompok sendiri", l.panggil(t, "GET", nilai(l.kelompokA), l.token["mahasiswa"]), http.StatusOK)
	cek("mahasiswa kelompok lain", l.panggil(t, "GET", nilai(l.kelompokB), l.token["mahasiswa"]), http.StatusForbidden)
	cek("mahasiswa kelompok tidak ada", l.panggil(t, "GET", nilai("TIDAK-ADA"), l.token["mahasiswa"]), http.StatusForbidden)
	cek("koordinator kelompok tidak ada", l.panggil(t, "GET", nilai("TIDAK-ADA"), l.token["koordinator"]), http.StatusNotFound)
}

func (l *lingkunganMatriks) panggilDenganBody(t *testing.T, metode, jalur, token, body string) int {
	t.Helper()
	req := httptest.NewRequest(metode, jalur, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	l.router.ServeHTTP(rec, req)
	return rec.Code
}
