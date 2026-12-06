package http

import (
	"sync"
	"time"
)

const (
	maksGagalLogin = 5
	jendelaLogin   = 15 * time.Minute
)

// PembatasLogin membatasi percobaan login gagal per identitas (E8): maksimal 5 kegagalan
// dalam 15 menit, lalu diblokir sampai kegagalan tertua keluar dari jendela.
// shortcut: disimpan di memori satu proses; ganti ke Redis/DB bila server dijalankan multi-instans.
// Semua metode aman dipanggil pada nilai nil (tanpa pembatasan).
type PembatasLogin struct {
	mu    sync.Mutex
	gagal map[string][]time.Time
}

func NewPembatasLogin() *PembatasLogin {
	return &PembatasLogin{gagal: map[string][]time.Time{}}
}

// segarkan membuang kegagalan yang sudah lewat jendela dan mengembalikan sisanya (mu harus dipegang).
func (p *PembatasLogin) segarkan(id string, now time.Time) []time.Time {
	batas := now.Add(-jendelaLogin)
	ada := p.gagal[id]
	i := 0
	for i < len(ada) && !ada[i].After(batas) {
		i++
	}
	ada = ada[i:]
	if len(ada) == 0 {
		delete(p.gagal, id)
	} else {
		p.gagal[id] = ada
	}
	return ada
}

// Diblokir mengembalikan sisa waktu blokir, atau 0 bila boleh mencoba.
func (p *PembatasLogin) Diblokir(id string, now time.Time) time.Duration {
	if p == nil {
		return 0
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	ada := p.segarkan(id, now)
	if len(ada) < maksGagalLogin {
		return 0
	}
	return ada[0].Add(jendelaLogin).Sub(now)
}

// Gagal mencatat satu kegagalan login.
func (p *PembatasLogin) Gagal(id string, now time.Time) {
	if p == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.gagal) > 10000 { // cegah memori membengkak oleh identitas karangan
		for k := range p.gagal {
			p.segarkan(k, now)
		}
	}
	p.gagal[id] = append(p.segarkan(id, now), now)
}

// Reset menghapus catatan setelah login berhasil.
func (p *PembatasLogin) Reset(id string) {
	if p == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.gagal, id)
}
