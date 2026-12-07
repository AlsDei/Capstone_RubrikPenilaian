package main

import (
	"io/fs"
	"testing"
	"testing/fstest"
)

// SEED_DIR berisi folder data seed dosen apa adanya: koordinator.csv harus diambil dari yang tersemat.
func TestCadanganFS(t *testing.T) {
	c := cadanganFS{
		fstest.MapFS{"dosen.csv": {Data: []byte("utama")}},
		fstest.MapFS{"dosen.csv": {Data: []byte("cadangan")}, "koordinator.csv": {Data: []byte("tersemat")}},
	}
	for nama, want := range map[string]string{"dosen.csv": "utama", "koordinator.csv": "tersemat"} {
		b, err := fs.ReadFile(c, nama)
		if err != nil || string(b) != want {
			t.Errorf("%s = %q, %v; want %q", nama, b, err, want)
		}
	}
	if _, err := c.Open("tidak-ada.csv"); err == nil {
		t.Error("berkas yang tidak ada di keduanya harus galat")
	}
}
