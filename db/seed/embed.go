// Package seeddata menyematkan CSV seed (pengguna, kelompok, anggota) ke dalam biner server
// lewat go:embed, supaya citra Docker akhir cukup berisi satu biner (templat Docker dosen).
// Dipakai oleh subperintah "seed" pada cmd/server.
package seeddata

import "embed"

// FS berisi pengguna.csv, kelompok.csv, dan anggota.csv di akar.
//
//go:embed *.csv
var FS embed.FS
