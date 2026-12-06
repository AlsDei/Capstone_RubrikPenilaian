package http

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/service"
	"net/http"
	"strconv"
	"time"
	"unicode/utf8"
)

type AuthHandler struct {
	svc      authService
	pembatas *PembatasLogin // nil = tanpa pembatasan (tes)
}

type authService interface {
	Login(context.Context, string, string, time.Time) (*service.LoginHasil, error)
	GantiPassword(context.Context, string, string, time.Time) (*service.LoginHasil, error)
}

func NewAuthHandler(svc authService) *AuthHandler {
	return &AuthHandler{svc: svc, pembatas: NewPembatasLogin()}
}

type loginRequest struct {
	Identitas string `json:"identitas"`
	Password  string `json:"password"`
}

type loginResponse struct {
	Token              string  `json:"token"`
	Identitas          string  `json:"identitas"`
	Nama               string  `json:"nama"`
	Peran              string  `json:"peran"`
	HarusGantiPassword bool    `json:"harus_ganti_password"`
	KodeKelompok       *string `json:"kode_kelompok"`
}

// Login POST /api/v1/auth/login.
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		tulisError(w, http.StatusBadRequest, "PERMINTAAN_RUSAK", "body tidak dapat dibaca")
		return
	}

	// Validasi input
	if req.Identitas == "" || req.Password == "" {
		tulisError(w, http.StatusUnprocessableEntity, "VALIDASI_GAGAL", "identitas dan password wajib diisi")
		return
	}
	if utf8.RuneCountInString(req.Identitas) > 64 {
		tulisError(w, http.StatusUnprocessableEntity, "VALIDASI_GAGAL", "identitas maksimal 64 karakter")
		return
	}
	if len(req.Password) > 72 {
		tulisError(w, http.StatusUnprocessableEntity, "VALIDASI_GAGAL", "password maksimal 72 byte")
		return
	}

	now := time.Now()
	if tunggu := h.pembatas.Diblokir(req.Identitas, now); tunggu > 0 {
		w.Header().Set("Retry-After", strconv.Itoa(int(tunggu.Seconds())+1))
		tulisError(w, http.StatusTooManyRequests, "TERLALU_BANYAK_PERMINTAAN", "terlalu banyak percobaan login gagal, coba lagi nanti")
		return
	}

	hasil, err := h.svc.Login(r.Context(), req.Identitas, req.Password, now)
	if errors.Is(err, service.ErrKredensialSalah) {
		h.pembatas.Gagal(req.Identitas, now)
		tulisError(w, http.StatusUnauthorized, "KREDENSIAL_SALAH", "identitas atau kata sandi salah")
		return
	}
	if err != nil {
		tulisError(w, http.StatusInternalServerError, "KESALAHAN_SERVER", "terjadi kesalahan pada server")
		return
	}
	h.pembatas.Reset(req.Identitas)

	tulisJSON(w, http.StatusOK, loginResponse{
		Token:              hasil.Token,
		Identitas:          hasil.Identitas,
		Nama:               hasil.Nama,
		Peran:              hasil.Peran,
		HarusGantiPassword: hasil.HarusGantiPassword,
		KodeKelompok:       hasil.KodeKelompok,
	})
}

type gantiPasswordRequest struct {
	PasswordBaru string `json:"password_baru"`
}

func (h *AuthHandler) GantiPassword(w http.ResponseWriter, r *http.Request) {
	identitas := IdentitasDariContext(r.Context())

	var req gantiPasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		tulisError(w, http.StatusBadRequest, "PERMINTAAN_RUSAK", "body tidak dapat dibaca")
		return
	}
	if req.PasswordBaru == "" {
		tulisError(w, http.StatusUnprocessableEntity, "VALIDASI_GAGAL", "password_baru wajib diisi")
		return
	}

	hasil, err := h.svc.GantiPassword(r.Context(), identitas, req.PasswordBaru, time.Now())
	if errors.Is(err, service.ErrTidakPerluGanti) {
		tulisError(w, http.StatusConflict, "TIDAK_PERLU_GANTI", "password sudah pernah diganti, tidak perlu ganti lagi")
		return
	}
	if errors.Is(err, service.ErrValidasiPassword) {
		tulisError(w, http.StatusUnprocessableEntity, "VALIDASI_GAGAL", "password minimal 8 karakter dan maksimal 72 byte")
		return
	}
	if err != nil {
		tulisError(w, http.StatusInternalServerError, "KESALAHAN_SERVER", "terjadi kesalahan pada server")
		return
	}

	tulisJSON(w, http.StatusOK, loginResponse{
		Token:              hasil.Token,
		Identitas:          hasil.Identitas,
		Nama:               hasil.Nama,
		Peran:              hasil.Peran,
		HarusGantiPassword: hasil.HarusGantiPassword,
		KodeKelompok:       hasil.KodeKelompok,
	})
}
