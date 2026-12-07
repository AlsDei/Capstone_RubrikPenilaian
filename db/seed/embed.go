// Package seeddata menyematkan CSV seed (akun, kelompok, anggota) ke dalam biner server
// lewat go:embed, supaya citra Docker akhir cukup berisi satu biner (templat Docker dosen).
// Dipakai oleh subperintah "seed" pada cmd/server.
package seeddata

import "embed"

// FS berisi CSV seed dosen (dosen, mitra, mahasiswa, kelompok, anggota_kelompok) dan koordinator.csv di akar.
//
//go:embed *.csv
var FS embed.FS
