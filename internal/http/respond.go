package http

import (
	"encoding/json"
	"net/http"
)

func tulisJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

type responError struct {
	Error struct {
		Kode  string `json:"kode"`
		Pesan string `json:"pesan"`
	} `json:"error"`
}

func tulisError(w http.ResponseWriter, status int, kode, pesan string) {
	var r responError
	r.Error.Kode = kode
	r.Error.Pesan = pesan
	tulisJSON(w, status, r)
}
