package seeddata

import "testing"

func TestCSVTersemat(t *testing.T) {
	for _, nama := range []string{"koordinator.csv", "dosen.csv", "mitra.csv", "mahasiswa.csv", "kelompok.csv", "anggota_kelompok.csv"} {
		b, err := FS.ReadFile(nama)
		if err != nil {
			t.Fatalf("%s tidak tersemat: %v", nama, err)
		}
		if len(b) == 0 {
			t.Fatalf("%s kosong", nama)
		}
	}
}
