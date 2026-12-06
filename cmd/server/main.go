// Titik masuk server: membaca konfigurasi, membuka koneksi database,
// merangkai router, lalu menjalankan HTTP server dengan shutdown yang rapi.
// Subperintah "seed" (server seed) mengimpor CSV akun, kelompok, dan anggota lalu keluar.
// Subperintah "seed-demo" mengisi penilaian contoh untuk demo (lihat seed_demo.go).
package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // driver "pgx" untuk database/sql

	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/config"
	apphttp "github.com/AlsDei/Capstone_RubrikPenilaian/internal/http"
	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/repository"
	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/service"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "seed" {
		os.Exit(runSeed())
	}
	if len(os.Args) > 1 && os.Args[1] == "seed-demo" {
		os.Exit(runSeedDemo())
	}
	if err := run(); err != nil {
		log.Fatalf("server berhenti: %v", err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	// sql.Open tidak langsung terhubung; /healthz yang melaporkan 503 bila database mati.
	db, err := sql.Open("pgx", cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()
	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)

	penggunaRepo := repository.NewPenggunaRepo(db)
	authSvc := service.NewAuthService(penggunaRepo, cfg.JWTSecret)
	auditRepo := repository.NewAuditRepo(db)
	auditSvc := service.NewAuditService(auditRepo)
	auditHandler := apphttp.NewAuditHandler(auditSvc)
	penilaianRepo := repository.NewPenilaianRepo(db)
	penilaianSvc := service.NewPenilaianService(penilaianRepo)
	penilaianHandler := apphttp.NewPenilaianHandler(penilaianSvc)
	penugasanRepo := repository.NewPenugasanRepo(db)
	penugasanSvc := service.NewPenugasanService(penugasanRepo)
	penugasanHandler := apphttp.NewPenugasanHandler(penugasanSvc)
	rekapRepo := repository.NewRekapRepo(db)
	rekapSvc := service.NewRekapService(rekapRepo)
	rekapHandler := apphttp.NewRekapHandler(rekapSvc)
	finalisasiRepo := repository.NewFinalisasiRepo(db)
	finalisasiSvc := service.NewFinalisasiService(finalisasiRepo)
	hasilHandler := apphttp.NewHasilHandler(finalisasiSvc)
	hasilRepo := repository.NewHasilRepo(db)
	hasilSvc := service.NewHasilService(hasilRepo)
	hasilBacaHandler := apphttp.NewHasilBacaHandler(hasilSvc)
	komponenRepo := repository.NewKomponenRepo(db)
	komponenSvc := service.NewKomponenService(komponenRepo)
	komponenHandler := apphttp.NewKomponenHandler(komponenSvc)
	rubrikRepo := repository.NewRubrikRepo(db)
	rubrikSvc := service.NewRubrikService(rubrikRepo)
	rubrikHandler := apphttp.NewRubrikHandler(rubrikSvc)
	nilaiKelompokRepo := repository.NewNilaiKelompokRepo(db)
	nilaiKelompokSvc := service.NewNilaiKelompokService(nilaiKelompokRepo)
	nilaiKelompokHandler := apphttp.NewNilaiKelompokHandler(nilaiKelompokSvc)

	srv := &http.Server{
		Addr: cfg.HTTPAddr,
		Handler: apphttp.CORS(cfg.CORSAllowedOrigins)(apphttp.NewRouter(
			db, authSvc, []byte(cfg.JWTSecret),
			auditHandler.Rute, penilaianHandler.Rute, penugasanHandler.Rute, rekapHandler.Rute, hasilHandler.Rute, hasilBacaHandler.Rute, komponenHandler.Rute,
			rubrikHandler.Rute, nilaiKelompokHandler.Rute,
		)),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		log.Printf("server mendengar di %s", cfg.HTTPAddr)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	case <-ctx.Done():
		log.Println("menerima sinyal berhenti, mematikan server...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	}
}
