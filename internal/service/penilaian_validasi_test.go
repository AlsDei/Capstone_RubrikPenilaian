package service

import (
	"strings"
	"testing"

	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/repository"
)

func TestValidasiInputPenilaian(t *testing.T) {
	sk := func(id int64, n int) repository.SkorItem { return repository.SkorItem{KriteriaID: id, Nilai: n} }
	tests := []struct {
		nama    string
		catatan string
		skor    []repository.SkorItem
		galat   bool
	}{
		{"kosong sah", "", nil, false},
		{"batas bawah 0", "", []repository.SkorItem{sk(1, 0)}, false},
		{"batas atas 100", "", []repository.SkorItem{sk(1, 100)}, false},
		{"di bawah rentang", "", []repository.SkorItem{sk(1, -1)}, true},
		{"di atas rentang", "", []repository.SkorItem{sk(1, 101)}, true},
		{"kriteria ganda", "", []repository.SkorItem{sk(1, 50), sk(1, 60)}, true},
		{"kriteria berbeda sah", "", []repository.SkorItem{sk(1, 50), sk(2, 60)}, false},
		{"catatan 2000 karakter sah", strings.Repeat("a", 2000), nil, false},
		{"catatan 2001 karakter", strings.Repeat("a", 2001), nil, true},
		{"catatan dihitung per karakter, bukan byte", strings.Repeat("é", 2000), nil, false},
	}
	for _, tc := range tests {
		t.Run(tc.nama, func(t *testing.T) {
			err := validasiInputPenilaian(tc.catatan, tc.skor)
			if (err != nil) != tc.galat {
				t.Fatalf("err = %v, galat diharapkan %v", err, tc.galat)
			}
			if err != nil && err != ErrSkorTidakValid {
				t.Fatalf("err = %v, want ErrSkorTidakValid", err)
			}
		})
	}
}
