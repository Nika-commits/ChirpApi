package main

import (
	"encoding/json"
	"net/http"
	"strings"
)

type ValidationResponse struct {
	Error       string `json:"error,omitempty"`
	Valid       bool   `json:"valid"`
	CleanedBody string `json:"cleaned_body,omitempty"`
}

var ProfaneWords = map[string]struct{}{
	"kerfuffle": {},
	"sharbert":  {},
	"fornax":    {},
}

type postChirpRequest struct {
	Body   string `json:"body,omitempty"`
	UserId string `json:"user_id,omitempty"`
}

func postChirpHandler(w http.ResponseWriter, req *http.Request) {
	body := postChirpRequest{}
	res := ValidationResponse{Valid: true}
	status := http.StatusOK

	deocdedMsg := json.NewDecoder(req.Body)
	err := deocdedMsg.Decode(&body)
	if err != nil {
		res.Valid = false
		res.Error = "Something went wrong"
		status = http.StatusBadRequest
	}

	strArray := strings.Split(body.Body, " ")
	for i, w := range strArray {
		if _, exists := ProfaneWords[strings.ToLower(w)]; exists {
			strArray[i] = "****"
		}
	}

	res.CleanedBody = strings.Join(strArray, " ")
	if strings.TrimSpace(res.CleanedBody) == "" {
		res.Error = "Invalid or empty chirp"
		res.Valid = false
		res.CleanedBody = ""
		status = http.StatusBadRequest
	}

	if len(res.CleanedBody) > 140 {
		res.Error = "Chirp is too long"
		res.Valid = false
		res.CleanedBody = ""
		status = http.StatusBadRequest
	}

	encodedRes, err := json.Marshal(res)
	if err != nil {
		res.Error = "Something went wrong"
		res.Valid = false
		res.CleanedBody = ""
		status = http.StatusInternalServerError
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(encodedRes)
}
