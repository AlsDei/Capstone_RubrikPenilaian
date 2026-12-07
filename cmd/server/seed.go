package main

// Subperintah "seed": impor CSV akun, kelompok, dan anggota (BASE-01, BASE-04).
//
//	docker compose run --rm app seed
//
// Env: DATABASE_URL (wajib), SEED_PASSWORD (wajib, 8-72 byte; kata sandi semua akun seed),
// SEED_DIR (opsional; bila diisi, CSV dibaca dari folder itu, mis. folder data seed dosen apa adanya;
// berkas yang tidak ada di sana, seperti koordinator.csv, diambil dari CSV yang tersemat).
// Kode keluar 0 bila semua baris masuk atau dilewati, 1 bila ada kegagalan fatal,
// 2 bila ada baris rusak (sisanya tetap masuk).

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"time"

	seeddata "github.com/AlsDei/Capstone_RubrikPenilaian/db/seed"
	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/auth"
	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/seed"
)

func runSeed() int {
	dsn := os.Getenv("DATABASE_URL")
	pw := os.Getenv("SEED_PASSWORD")
	if dsn == "" {
		return seedGagal("DATABASE_URL wajib diisi")
	}
	if len(pw) < 8 || len(pw) > 72 {
		return seedGagal("SEED_PASSWORD wajib diisi (8-72 byte; batas 72 dari bcrypt)")
	}

	var sumber fs.FS = seeddata.FS
	if dir := os.Getenv("SEED_DIR"); dir != "" {
		sumber = cadanganFS{os.DirFS(dir), seeddata.FS}
	}

	// Satu hash dipakai semua akun seed: cukup untuk data fiktif dan jauh lebih cepat.
	hash, err := auth.HashPassword(pw)
	if err != nil {
		return seedGagal("hash gagal: %v", err)
	}

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return seedGagal("buka database: %v", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		return seedGagal("database tidak terjangkau: %v", err)
	}

	hasil, err := seed.Run(ctx, seed.NewDB(db), sumber, hash)
	rusak := 0
	for _, h := range hasil {
		// Laporan per berkas mengikuti Kamus Data bagian 5: diproses, berhasil, gagal[{baris, alasan}].
		// berhasil = baru + sudah ada (idempoten); baru dicatat terpisah.
		gagalBaris := h.Galat
		if gagalBaris == nil {
			gagalBaris = []seed.Galat{}
		}
		laporan := struct {
			Berkas   string       `json:"berkas"`
			Diproses int          `json:"diproses"`
			Berhasil int          `json:"berhasil"`
			Baru     int          `json:"baru"`
			Gagal    []seed.Galat `json:"gagal"`
		}{h.Berkas, h.Baru + h.Dilewati + len(h.Galat), h.Baru + h.Dilewati, h.Baru, gagalBaris}
		_ = json.NewEncoder(os.Stdout).Encode(laporan)
		rusak += len(h.Galat)
	}
	if err != nil {
		return seedGagal("%v", err)
	}
	if rusak > 0 {
		return 2
	}
	return 0
}

func seedGagal(format string, a ...any) int {
	fmt.Fprintf(os.Stderr, "seed gagal: "+format+"\n", a...)
	return 1
}

// cadanganFS membuka berkas dari utama, lalu dari cadangan bila berkas tidak ada di utama.
type cadanganFS struct{ utama, cadangan fs.FS }

func (c cadanganFS) Open(nama string) (fs.File, error) {
	f, err := c.utama.Open(nama)
	if errors.Is(err, fs.ErrNotExist) {
		return c.cadangan.Open(nama)
	}
	return f, err
}
