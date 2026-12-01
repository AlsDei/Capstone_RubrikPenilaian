package domain

import (
	"errors"
	"strings"
	"testing"
)

func TestPeriksaKelengkapan(t *testing.T) {
	tests := []struct {
		nama               string
		penugasan, dikirim int
		want               error
	}{
		{"tanpa penugasan", 0, 0, ErrBelumLengkap},
		{"satu penilai mengirim", 1, 1, ErrBelumLengkap},
		{"dua penugasan satu terkirim", 2, 1, ErrBelumLengkap},
		{"tiga penugasan dua terkirim", 3, 2, ErrBelumLengkap},
		{"dua dari dua", 2, 2, nil},
		{"empat dari empat", 4, 4, nil},
	}
	for _, tc := range tests {
		t.Run(tc.nama, func(t *testing.T) {
			if err := PeriksaKelengkapan(tc.penugasan, tc.dikirim); !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestValidasiAlasan(t *testing.T) {
	tests := []struct {
		nama   string
		alasan string
		want   string
		err    error
	}{
		{"kosong", "", "", ErrAlasanTidakValid},
		{"hanya spasi", "              ", "", ErrAlasanTidakValid},
		{"9 karakter", "123456789", "", ErrAlasanTidakValid},
		{"9 karakter dengan spasi tepi", "   123456789   ", "", ErrAlasanTidakValid},
		{"10 karakter", "1234567890", "1234567890", nil},
		{"dipangkas", "  koreksi skor  ", "koreksi skor", nil},
		{"500 karakter", strings.Repeat("a", 500), strings.Repeat("a", 500), nil},
		{"501 karakter", strings.Repeat("a", 501), "", ErrAlasanTidakValid},
		{"dihitung karakter bukan byte", strings.Repeat("é", 10), strings.Repeat("é", 10), nil},
	}
	for _, tc := range tests {
		t.Run(tc.nama, func(t *testing.T) {
			got, err := ValidasiAlasan(tc.alasan)
			if !errors.Is(err, tc.err) || got != tc.want {
				t.Fatalf("got (%q, %v), want (%q, %v)", got, err, tc.want, tc.err)
			}
		})
	}
}

func TestPeriksaStatus(t *testing.T) {
	tests := []struct {
		nama                              string
		status                            Status
		finalisasi, bukaKembali, rilisErr error
	}{
		{"berjalan", StatusBerjalan, nil, ErrStatusTidakValid, ErrBelumFinal},
		{"final", StatusFinal, ErrStatusTidakValid, nil, nil},
		{"dirilis", StatusDirilis, ErrStatusTidakValid, ErrStatusTidakValid, ErrStatusTidakValid},
	}
	for _, tc := range tests {
		t.Run(tc.nama, func(t *testing.T) {
			if err := PeriksaFinalisasi(tc.status); !errors.Is(err, tc.finalisasi) {
				t.Errorf("finalisasi: %v, want %v", err, tc.finalisasi)
			}
			if err := PeriksaBukaKembali(tc.status); !errors.Is(err, tc.bukaKembali) {
				t.Errorf("buka kembali: %v, want %v", err, tc.bukaKembali)
			}
			if err := PeriksaRilis(tc.status); !errors.Is(err, tc.rilisErr) {
				t.Errorf("rilis: %v, want %v", err, tc.rilisErr)
			}
		})
	}
}
