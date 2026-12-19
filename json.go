package main

import (
	"encoding/json"
	"net/http"
)

func EncodeAndRespond(w http.ResponseWriter, payload any, code int) {
	encoded, err := json.Marshal(payload)
	if err != nil {
		http.Error(w, "Unexpected Error Occured", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(encoded)
}
