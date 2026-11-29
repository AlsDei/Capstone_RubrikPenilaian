package seeddata

import "testing"

func TestCSVTersemat(t *testing.T) {
	for _, nama := range []string{"pengguna.csv", "kelompok.csv", "anggota.csv"} {
		b, err := FS.ReadFile(nama)
		if err != nil {
			t.Fatalf("%s tidak tersemat: %v", nama, err)
		}
		if len(b) == 0 {
			t.Fatalf("%s kosong", nama)
		}
	}
}
