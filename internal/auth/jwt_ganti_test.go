package auth

import (
	"testing"
	"time"
)

func TestTokenMembawaPenandaHarusGanti(t *testing.T) {
	s := []byte("x")
	for _, ganti := range []bool{true, false} {
		tok, _ := CreateTokenGanti("U1", "dosen", ganti, s, time.Now())
		id, peran, got, err := ParseTokenGanti(tok, s)
		if err != nil || id != "U1" || peran != "dosen" || got != ganti {
			t.Fatalf("ganti=%v: %v %v %v %v", ganti, id, peran, got, err)
		}
	}
}
