package auth

import (
	"github.com/golang-jwt/jwt/v5"
	"time"
)

type klaim struct {
	Peran string `json:"peran"`
	jwt.RegisteredClaims
}

// CreateToken JWT HS256 berlaku 2 jam
func CreateToken(identitas, peran string, secret []byte, now time.Time) (string, error) {
	c := klaim{
		Peran: peran,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   identitas,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(2 * time.Hour)),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(secret)
}

// verifikasi token dan return identitas + peran
func ParseToken(tokenStr string, secret []byte) (identitas, peran string, err error) {
	t, err := jwt.ParseWithClaims(tokenStr, &klaim{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return secret, nil
	})
	if err != nil {
		return "", "", err
	}
	c, ok := t.Claims.(*klaim)
	if !ok || !t.Valid {
		return "", "", jwt.ErrTokenInvalidClaims
	}
	return c.Subject, c.Peran, nil
}
