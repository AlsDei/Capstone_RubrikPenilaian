package service

import (
	"context"
	"errors"
	"testing"

	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/repository"
)

type fakeKomponenRepo struct {
	limit  int
	offset int
	data   []repository.KomponenItem
	total  int
	err    error
}

func (f *fakeKomponenRepo) Daftar(_ context.Context, limit, offset int) ([]repository.KomponenItem, int, error) {
	f.limit, f.offset = limit, offset
	return f.data, f.total, f.err
}

func TestKomponenDaftarOffset(t *testing.T) {
	tests := []struct {
		halaman, perHalaman int
		limit, offset       int
	}{
		{1, 20, 20, 0},
		{2, 20, 20, 20},
		{3, 5, 5, 10},
		{1, 100, 100, 0},
	}
	for _, tc := range tests {
		f := &fakeKomponenRepo{}
		if _, _, err := NewKomponenService(f).Daftar(context.Background(), tc.halaman, tc.perHalaman); err != nil {
			t.Fatal(err)
		}
		if f.limit != tc.limit || f.offset != tc.offset {
			t.Fatalf("halaman=%d per=%d: limit=%d offset=%d", tc.halaman, tc.perHalaman, f.limit, f.offset)
		}
	}
}

func TestKomponenDaftarMeneruskanHasilDanGalat(t *testing.T) {
	f := &fakeKomponenRepo{data: []repository.KomponenItem{{Kode: "k1"}}, total: 4}
	data, total, err := NewKomponenService(f).Daftar(context.Background(), 1, 20)
	if err != nil || total != 4 || len(data) != 1 {
		t.Fatalf("data=%v total=%d err=%v", data, total, err)
	}

	boom := errors.New("db mati")
	if _, _, err := NewKomponenService(&fakeKomponenRepo{err: boom}).Daftar(context.Background(), 1, 20); !errors.Is(err, boom) {
		t.Fatalf("err = %v, want galat diteruskan", err)
	}
}
