package domain

import "testing"

func TestRataRataKriteria(t *testing.T) {
	tests := []struct {
		nama string
		skor []int
		want string
		ok   bool
	}{
		{"kosong", nil, "", false},
		{"satu penilai", []int{80}, "80.00", true},
		{"dua penilai", []int{80, 90}, "85.00", true},
		{"setengah", []int{70, 75}, "72.50", true},
		{"sepertiga dibulatkan", []int{0, 0, 1}, "0.33", true},
		{"setengah ke atas", []int{1, 0, 0, 0, 0, 0, 0, 0}, "0.13", true}, // 1/8 = 0,125
	}
	for _, tc := range tests {
		t.Run(tc.nama, func(t *testing.T) {
			got, ok := RataRataKriteria(tc.skor)
			if ok != tc.ok {
				t.Fatalf("ok = %v, want %v", ok, tc.ok)
			}
			if ok && BulatDuaDesimal(got) != tc.want {
				t.Fatalf("rata-rata = %s, want %s", BulatDuaDesimal(got), tc.want)
			}
		})
	}
}
