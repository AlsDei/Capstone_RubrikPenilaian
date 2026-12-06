package service

import (
	"context"
	"errors"
	"testing"

	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/repository"
)

type fakeHasilRepo struct {
	filter         repository.FilterHasil
	data           []repository.HasilItem
	total          int
	detail         *repository.HasilDetail
	kodeDetail     string
	komponenDetail string
	err            error
}

func (f *fakeHasilRepo) Daftar(_ context.Context, fl repository.FilterHasil) ([]repository.HasilItem, int, error) {
	f.filter = fl
	return f.data, f.total, f.err
}

func (f *fakeHasilRepo) Detail(_ context.Context, kode, komponen string) (*repository.HasilDetail, error) {
	f.kodeDetail, f.komponenDetail = kode, komponen
	return f.detail, f.err
}

func TestHasilDaftarOffset(t *testing.T) {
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
		f := &fakeHasilRepo{}
		_, _, err := NewHasilService(f).Daftar(context.Background(), "CP-2026-1-01", "user-requirement", tc.halaman, tc.perHalaman)
		if err != nil {
			t.Fatal(err)
		}
		if f.filter.Limit != tc.limit || f.filter.Offset != tc.offset ||
			f.filter.KodeKelompok != "CP-2026-1-01" || f.filter.Komponen != "user-requirement" {
			t.Fatalf("halaman=%d per=%d: filter = %+v", tc.halaman, tc.perHalaman, f.filter)
		}
	}
}

func TestHasilDaftarMeneruskanHasilDanGalat(t *testing.T) {
	f := &fakeHasilRepo{data: []repository.HasilItem{{KodeKelompok: "K1"}}, total: 7}
	data, total, err := NewHasilService(f).Daftar(context.Background(), "", "", 1, 20)
	if err != nil || total != 7 || len(data) != 1 {
		t.Fatalf("data=%v total=%d err=%v", data, total, err)
	}

	boom := errors.New("db mati")
	if _, _, err := NewHasilService(&fakeHasilRepo{err: boom}).Daftar(context.Background(), "", "", 1, 20); !errors.Is(err, boom) {
		t.Fatalf("err = %v, want galat diteruskan", err)
	}
}

func TestHasilDetail(t *testing.T) {
	ctx := context.Background()

	f := &fakeHasilRepo{detail: &repository.HasilDetail{}}
	d, err := NewHasilService(f).Detail(ctx, "CP-2026-1-01", "user-requirement")
	if err != nil || d == nil || f.kodeDetail != "CP-2026-1-01" || f.komponenDetail != "user-requirement" {
		t.Fatalf("d=%v err=%v kode=%q komponen=%q", d, err, f.kodeDetail, f.komponenDetail)
	}

	_, err = NewHasilService(&fakeHasilRepo{err: repository.ErrTidakDitemukan}).Detail(ctx, "K", "k")
	if !errors.Is(err, ErrHasilTidakAda) {
		t.Fatalf("err = %v, want ErrHasilTidakAda", err)
	}

	boom := errors.New("db mati")
	if _, err := NewHasilService(&fakeHasilRepo{err: boom}).Detail(ctx, "K", "k"); !errors.Is(err, boom) {
		t.Fatalf("err = %v, want galat diteruskan", err)
	}
}
