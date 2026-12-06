package demo

import (
	"context"
	"database/sql"
	"fmt"
	"math/big"
	"os"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

var komponenSeed = []string{"laporan-akhir", "laporan-progress", "presentasi-akhir", "user-requirement"}

func bukaDB(t *testing.T) *sql.DB {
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
	return db
}

func siapkan(t *testing.T, db *sql.DB) Opsi {
	t.Helper()
	sfx := fmt.Sprintf("%d", time.Now().UnixNano())
	o := Opsi{Aktor: "KO-D" + sfx, Komponen: komponenSeed, Rilis: 1}
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := db.Exec(q, args...); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	exec(`INSERT INTO pengguna (identitas, nama, peran, password_hash) VALUES ($1, 'Koordinator Demo Uji', 'koordinator', 'x')`, o.Aktor)
	for i := 0; i < 2; i++ {
		kel := fmt.Sprintf("D%d-%s", i, sfx)
		exec(`INSERT INTO kelompok (kode_kelompok, nama) VALUES ($1, $1)`, kel)
		o.Kelompok = append(o.Kelompok, kel)
		d, m := fmt.Sprintf("DD%d-%s", i, sfx), fmt.Sprintf("DM%d-%s", i, sfx)
		exec(`INSERT INTO pengguna (identitas, nama, peran, password_hash) VALUES ($1, $1, 'dosen', 'x')`, d)
		exec(`INSERT INTO pengguna (identitas, nama, peran, password_hash) VALUES ($1, $1, 'mitra', 'x')`, m)
		o.Dosen, o.Mitra = append(o.Dosen, d), append(o.Mitra, m)
	}
	return o
}

func TestIsiDemoMembuatHasilFinalDanDirilis(t *testing.T) {
	db := bukaDB(t)
	ctx := context.Background()
	o := siapkan(t, db)

	lap, err := IsiDemo(ctx, db, o)
	if err != nil {
		t.Fatal(err)
	}
	if lap.Difinalisasi != 8 || lap.Dilewati != 0 || lap.Dirilis != 4 {
		t.Fatalf("laporan = %+v, want 8 final, 0 dilewati, 4 dirilis (kelompok pertama)", lap)
	}

	for g, kel := range o.Kelompok {
		want := "final"
		if g < o.Rilis {
			want = "dirilis"
		}
		for _, k := range komponenSeed {
			var status string
			var nilai sql.NullString
			var kalibrasi bool
			if err := db.QueryRow(`SELECT status, nilai_gabungan::text, perlu_kalibrasi FROM hasil_komponen WHERE kode_kelompok = $1 AND komponen = $2`,
				kel, k).Scan(&status, &nilai, &kalibrasi); err != nil {
				t.Fatalf("%s x %s: %v", kel, k, err)
			}
			if status != want || !nilai.Valid || kalibrasi {
				t.Fatalf("%s x %s: status=%s nilai=%v kalibrasi=%v, want %s dengan nilai", kel, k, status, nilai, kalibrasi, want)
			}
		}
		var penugasan, terkirim int
		_ = db.QueryRow(`SELECT count(*) FROM penugasan WHERE kode_kelompok = $1`, kel).Scan(&penugasan)
		_ = db.QueryRow(`SELECT count(*) FROM penilaian pn JOIN penugasan p ON p.id = pn.penugasan_id
			WHERE p.kode_kelompok = $1 AND pn.status = 'dikirim'`, kel).Scan(&terkirim)
		if penugasan != 8 || terkirim != 8 {
			t.Fatalf("%s: penugasan=%d terkirim=%d, want 8/8 (2 penilai x 4 komponen)", kel, penugasan, terkirim)
		}
		var audit int
		_ = db.QueryRow(`SELECT count(*) FROM audit_log WHERE kode_kelompok = $1 AND aksi = 'FINALISASI'`, kel).Scan(&audit)
		if audit != 4 {
			t.Fatalf("%s: audit FINALISASI = %d, want 4", kel, audit)
		}
	}
}

// Nilai gabungan dibandingkan dengan hitungan independen dari SkorDemo dan bobot kriteria di database.
func TestIsiDemoNilaiSesuaiHitunganManual(t *testing.T) {
	db := bukaDB(t)
	o := siapkan(t, db)
	if _, err := IsiDemo(context.Background(), db, o); err != nil {
		t.Fatal(err)
	}

	for c, k := range komponenSeed {
		rows, err := db.Query(`SELECT k.bobot FROM kriteria k JOIN komponen km ON km.rubrik_id = k.rubrik_id
			WHERE km.kode = $1 ORDER BY k.id`, k)
		if err != nil {
			t.Fatal(err)
		}
		var bobot []int
		for rows.Next() {
			var b int
			if err := rows.Scan(&b); err != nil {
				t.Fatal(err)
			}
			bobot = append(bobot, b)
		}
		rows.Close()

		for g, kel := range o.Kelompok {
			total := new(big.Rat)
			for i, b := range bobot {
				rata := big.NewRat(int64(SkorDemo(g, c, i, 0)+SkorDemo(g, c, i, 1)), 2)
				total.Add(total, new(big.Rat).Mul(rata, big.NewRat(int64(b), 100)))
			}
			var got string
			if err := db.QueryRow(`SELECT nilai_gabungan::text FROM hasil_komponen WHERE kode_kelompok = $1 AND komponen = $2`,
				kel, k).Scan(&got); err != nil {
				t.Fatal(err)
			}
			if got != total.FloatString(2) {
				t.Fatalf("%s x %s: nilai_gabungan = %s, want %s", kel, k, got, total.FloatString(2))
			}
		}
	}
}

func TestIsiDemoDapatDijalankanUlang(t *testing.T) {
	db := bukaDB(t)
	ctx := context.Background()
	o := siapkan(t, db)
	if _, err := IsiDemo(ctx, db, o); err != nil {
		t.Fatal(err)
	}
	lap, err := IsiDemo(ctx, db, o)
	if err != nil {
		t.Fatal(err)
	}
	if lap.Difinalisasi != 0 || lap.Dilewati != 8 || lap.Dirilis != 0 {
		t.Fatalf("jalan ulang = %+v, want semua dilewati", lap)
	}
	var n int
	_ = db.QueryRow(`SELECT count(*) FROM penugasan WHERE kode_kelompok = $1`, o.Kelompok[0]).Scan(&n)
	if n != 8 {
		t.Fatalf("penugasan = %d, want tetap 8", n)
	}
}

func TestIsiDemoMenolakOpsiKosong(t *testing.T) {
	if _, err := IsiDemo(context.Background(), nil, Opsi{}); err == nil {
		t.Fatal("err = nil, want galat opsi")
	}
}

func TestSkorDemoSelisihAmanDanDiRentang(t *testing.T) {
	for g := 0; g < 30; g++ {
		for c := 0; c < 4; c++ {
			for i := 0; i < 3; i++ {
				a, b := SkorDemo(g, c, i, 0), SkorDemo(g, c, i, 1)
				d := a - b
				if d < 0 {
					d = -d
				}
				if a < 0 || a > 100 || b < 0 || b > 100 || d > 20 {
					t.Fatalf("g=%d c=%d i=%d: %d vs %d", g, c, i, a, b)
				}
			}
		}
	}
}
