package main

// Subperintah "seed-demo": mengisi penilaian contoh untuk SEMUA kelompok x komponen lewat alur nyata
// (penugasan, kirim penilaian, finalisasi, rilis) supaya GET /api/v1/rekap bisa didemokan dengan 200.
//
//	docker compose run --rm app seed-demo
//
// Prasyarat: migrasi dan subperintah seed sudah dijalankan. Env: DATABASE_URL (wajib),
// DEMO_AKTOR (koordinator pelaku, bawaan KOOR01), DEMO_RILIS (banyak kelompok pertama yang
// juga dirilis untuk demo mahasiswa, bawaan 3). Aman dijalankan ulang (yang sudah final dilewati).
// Pengaman: wajib ALLOW_SEED_DEMO=1, mis. docker compose run --rm -e ALLOW_SEED_DEMO=1 app seed-demo
// Hanya untuk lingkungan demo: data dibuat sebagai penilaian sungguhan dan tercatat di audit_log.

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/demo"
)

func runSeedDemo() int {
	if os.Getenv("ALLOW_SEED_DEMO") != "1" {
		return seedGagal("seed-demo menulis penilaian contoh sebagai data sungguhan; jalankan dengan ALLOW_SEED_DEMO=1 hanya di lingkungan demo")
	}
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return seedGagal("DATABASE_URL wajib diisi")
	}
	aktor := os.Getenv("DEMO_AKTOR")
	if aktor == "" {
		aktor = "KOOR01"
	}
	rilis := 3
	if v := os.Getenv("DEMO_RILIS"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return seedGagal("DEMO_RILIS harus bilangan bulat >= 0")
		}
		rilis = n
	}

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return seedGagal("buka database: %v", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		return seedGagal("database tidak terjangkau: %v", err)
	}

	opsi := demo.Opsi{Aktor: aktor, Rilis: rilis}
	for _, q := range []struct {
		sql  string
		dest *[]string
	}{
		{`SELECT kode_kelompok FROM kelompok ORDER BY kode_kelompok`, &opsi.Kelompok},
		{`SELECT identitas FROM pengguna WHERE peran = 'dosen' ORDER BY identitas`, &opsi.Dosen},
		{`SELECT identitas FROM pengguna WHERE peran = 'mitra' ORDER BY identitas`, &opsi.Mitra},
	} {
		if *q.dest, err = bacaKolom(ctx, db, q.sql); err != nil {
			return seedGagal("%v", err)
		}
	}
	if len(opsi.Kelompok) == 0 {
		return seedGagal("belum ada kelompok; jalankan subperintah seed lebih dulu")
	}

	lap, err := demo.IsiDemo(ctx, db, opsi)
	fmt.Printf("{\"kelompok\":%d,\"difinalisasi\":%d,\"dilewati\":%d,\"dirilis\":%d}\n",
		len(opsi.Kelompok), lap.Difinalisasi, lap.Dilewati, lap.Dirilis)
	if err != nil {
		return seedGagal("%v", err)
	}
	return 0
}

func bacaKolom(ctx context.Context, db *sql.DB, query string) ([]string, error) {
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var hasil []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, err
		}
		hasil = append(hasil, s)
	}
	return hasil, rows.Err()
}
