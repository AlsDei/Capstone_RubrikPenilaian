package auth

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type klaim struct {
	Peran string `json:"peran"`
	// HarusGanti true: token hanya sah untuk POST /auth/ganti-password.
	HarusGanti bool `json:"hgp,omitempty"`
	jwt.RegisteredClaims
}

// CreateToken JWT HS256 berlaku 1 jam
func CreateToken(identitas, peran string, secret []byte, now time.Time) (string, error) {
	return CreateTokenGanti(identitas, peran, false, secret, now)
}

// CreateTokenGanti seperti CreateToken; harusGanti menandai pengguna yang belum mengganti password.
func CreateTokenGanti(identitas, peran string, harusGanti bool, secret []byte, now time.Time) (string, error) {
	c := klaim{
		Peran:      peran,
		HarusGanti: harusGanti,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   identitas,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(secret)
}

// verifikasi token dan return identitas + peran
func ParseToken(tokenStr string, secret []byte) (identitas, peran string, err error) {
	identitas, peran, _, err = ParseTokenGanti(tokenStr, secret)
	return identitas, peran, err
}

// ParseTokenGanti seperti ParseToken, ditambah penanda harus ganti password.
func ParseTokenGanti(tokenStr string, secret []byte) (identitas, peran string, harusGanti bool, err error) {
	t, err := jwt.ParseWithClaims(tokenStr, &klaim{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return secret, nil
	})
	if err != nil {
		return "", "", false, err
	}
	c, ok := t.Claims.(*klaim)
	if !ok || !t.Valid {
		return "", "", false, jwt.ErrTokenInvalidClaims
	}
	return c.Subject, c.Peran, c.HarusGanti, nil
}
