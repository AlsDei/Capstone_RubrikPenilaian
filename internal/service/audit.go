package service

import (
	"context"

	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/repository"
)

// Nilai kolom audit_log.aksi (sesuai CHECK di migrasi 005 dan enum openapi.yaml).
const (
	AksiSkorDisimpan      = "SKOR_DISIMPAN"
	AksiSkorDikirim       = "SKOR_DIKIRIM"
	AksiFinalisasi        = "FINALISASI"
	AksiBukaKembali       = "BUKA_KEMBALI"
	AksiRilis             = "RILIS"
	AksiPenugasanDitambah = "PENUGASAN_DITAMBAH"
	AksiPenugasanDihapus  = "PENUGASAN_DIHAPUS"
)

// ParamAudit: Halaman mulai 1; PerHalaman 1..100. Validasinya di handler.
type ParamAudit struct {
	KodeKelompok string
	Komponen     string
	Halaman      int
	PerHalaman   int
}

type HasilAudit struct {
	Data       []repository.BarisAudit
	Halaman    int
	PerHalaman int
	Total      int
}

type AuditService struct {
	repo repository.AuditRepo
}

func NewAuditService(repo repository.AuditRepo) *AuditService {
	return &AuditService{repo: repo}
}

// Daftar mengambil jejak audit untuk koordinator (GET /api/v1/audit).
func (s *AuditService) Daftar(ctx context.Context, p ParamAudit) (*HasilAudit, error) {
	data, total, err := s.repo.Daftar(ctx, repository.FilterAudit{
		KodeKelompok: p.KodeKelompok,
		Komponen:     p.Komponen,
		Limit:        p.PerHalaman,
		Offset:       (p.Halaman - 1) * p.PerHalaman,
	})
	if err != nil {
		return nil, err
	}
	return &HasilAudit{Data: data, Halaman: p.Halaman, PerHalaman: p.PerHalaman, Total: total}, nil
}
