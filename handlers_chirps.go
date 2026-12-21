package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/Nika-commits/web-server/internal/auth"
	"github.com/Nika-commits/web-server/internal/database"
	"github.com/google/uuid"
)

type ChirpResponse struct {
	Id        string    `json:"id,omitempty"`
	Body      string    `json:"body,omitempty"`
	UserId    string    `json:"user_id,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

var ProfaneWords = map[string]struct{}{
	"kerfuffle": {},
	"sharbert":  {},
	"fornax":    {},
}

type postChirpRequest struct {
	Body string `json:"body,omitempty"`
}

func (cfg *apiConfig) postChirpHandler(w http.ResponseWriter, req *http.Request) {
	body := postChirpRequest{}

	if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
		EncodeAndRespond(w, ErrorResponse{
			Title:  "Validation Error",
			Detail: "Invalid Format",
		}, http.StatusBadRequest)
		return
	}

	token, err := auth.GetBearerToken(req.Header)
	if err != nil {
		EncodeAndRespond(w, ErrorResponse{
			Title:  "Unauthorized",
			Detail: "Malformed Token",
		}, http.StatusUnauthorized)
		return
	}

	userId, err := auth.ValidateJWT(token, cfg.Secret)
	if err != nil {
		EncodeAndRespond(w, ErrorResponse{
			Title:  "Unauthorized",
			Detail: "Must have a valid token",
		}, http.StatusUnauthorized)
		return
	}

	strArray := strings.Split(body.Body, " ")
	for i, w := range strArray {
		if _, exists := ProfaneWords[strings.ToLower(w)]; exists {
			strArray[i] = "****"
		}
	}

	cleanedBody := strings.Join(strArray, " ")
	if strings.TrimSpace(cleanedBody) == "" {
		EncodeAndRespond(w, ErrorResponse{
			Title:  "Validation Error",
			Detail: "Invalid Format Recieved",
		}, http.StatusBadRequest)
		return
	}

	if len(cleanedBody) > 140 {
		EncodeAndRespond(w, ErrorResponse{
			Title:  "Validation Error",
			Detail: "Invalid Format Recieved",
		}, http.StatusBadRequest)
		return
	}

	chirp, err := cfg.db.CreateChirp(req.Context(), database.CreateChirpParams{
		Body:   cleanedBody,
		UserID: uuid.UUID(userId),
	})

	if err != nil {
		EncodeAndRespond(w, ErrorResponse{
			Title:  "Internal Server Error",
			Detail: err.Error(),
		}, http.StatusInternalServerError)
		return
	}
	res := ChirpResponse{
		Id:        chirp.ID.String(),
		Body:      chirp.Body,
		UserId:    chirp.UserID.String(),
		CreatedAt: chirp.CreatedAt.Time.UTC().Truncate(time.Second),
		UpdatedAt: chirp.UpdatedAt.Time.UTC().Truncate(time.Second),
	}
	EncodeAndRespond(w, res, http.StatusCreated)
}

func (cfg *apiConfig) getAllChipsHandler(w http.ResponseWriter, req *http.Request) {
	res := []ChirpResponse{}
	userId := req.URL.Query().Get("author_id")
	sortOrder := req.URL.Query().Get("sort")
	if strings.TrimSpace(userId) != "" {
		parsedUserId, err := uuid.Parse(userId)
		if err != nil {
			EncodeAndRespond(w, ErrorResponse{
				Title:  "Validation Error",
				Detail: "Invalid user Id",
			}, http.StatusBadRequest)
			return
		}
		chirps, err := cfg.db.GetChirpsByUser(req.Context(), parsedUserId)
		if errors.Is(err, sql.ErrNoRows) {
			EncodeAndRespond(w, res, http.StatusOK)
			return
		}

		if err != nil {
			EncodeAndRespond(w, ErrorResponse{
				Title:  "Error fetching chirps",
				Detail: "Please try again later",
			}, http.StatusInternalServerError)
			return
		}
		sortChirps(chirps, sortOrder)
		for _, c := range chirps {
			res = append(res, ChirpResponse{
				Id:        c.ID.String(),
				Body:      c.Body,
				UserId:    c.UserID.String(),
				CreatedAt: c.CreatedAt.Time.UTC().Truncate(time.Second),
				UpdatedAt: c.UpdatedAt.Time.UTC().Truncate(time.Second),
			})
		}
		EncodeAndRespond(w, res, http.StatusOK)
		return
	}

	chirps, err := cfg.db.GetAllChirps(req.Context())
	if err != nil {
		EncodeAndRespond(w, ErrorResponse{
			Title:  "Error Occured",
			Detail: err.Error(),
		}, http.StatusInternalServerError)
		return
	}

	sortChirps(chirps, sortOrder)
	for _, c := range chirps {
		res = append(res, ChirpResponse{
			Id:        c.ID.String(),
			Body:      c.Body,
			UserId:    c.UserID.String(),
			CreatedAt: c.CreatedAt.Time.UTC().Truncate(time.Second),
			UpdatedAt: c.UpdatedAt.Time.UTC().Truncate(time.Second),
		})
	}
	EncodeAndRespond(w, res, http.StatusOK)
}

func sortChirps(chirps []database.Chirp, sortOrder string) {
	switch sortOrder {
	case "asc":
		sort.Slice(chirps, func(i, j int) bool {
			return chirps[i].CreatedAt.Time.Before(chirps[j].CreatedAt.Time)
		})
	case "desc":
		sort.Slice(chirps, func(i, j int) bool {
			return chirps[i].CreatedAt.Time.After(chirps[j].CreatedAt.Time)
		})
	}
}

func (cfg *apiConfig) getChirpHandler(w http.ResponseWriter, req *http.Request) {
	chirpId, err := uuid.Parse(req.PathValue("chirpId"))
	if err != nil {
		EncodeAndRespond(w, ErrorResponse{
			Title:  "Invalid UUID",
			Detail: "Please provide a valid uuid",
		}, http.StatusBadRequest)
		return
	}

	chirp, err := cfg.db.GetChirp(req.Context(), chirpId)
	if err != nil {
		EncodeAndRespond(w, ErrorResponse{
			Title:  "Not Found",
			Detail: fmt.Sprintf("Chirp with id: %s does not exist", chirpId),
		}, http.StatusNotFound)
		return
	}

	EncodeAndRespond(w, ChirpResponse{
		Id:        chirp.ID.String(),
		Body:      chirp.Body,
		UserId:    chirp.UserID.String(),
		CreatedAt: chirp.UpdatedAt.Time.UTC().Truncate(time.Second),
		UpdatedAt: chirp.UpdatedAt.Time.UTC().Truncate(time.Second),
	}, http.StatusOK)
}

func (cfg *apiConfig) deleteChirpHandler(w http.ResponseWriter, req *http.Request) {
	chirpId, err := uuid.Parse(req.PathValue("chirpId"))
	if err != nil {
		EncodeAndRespond(w, ErrorResponse{
			Title:  "Validation Error",
			Detail: "Invalid chirp Id",
		}, http.StatusBadRequest)
		return
	}

	userID, valid := cfg.GetUserIdAfterValidation(w, req.Header)
	if !valid {
		return
	}

	chirp, err := cfg.db.GetChirp(req.Context(), chirpId)
	if err != nil {
		EncodeAndRespond(w, ErrorResponse{
			Title:  "Not Found",
			Detail: "Chirp with provided id not found",
		}, http.StatusNotFound)
		return
	}

	if chirp.UserID != uuid.UUID(userID) {
		EncodeAndRespond(w, ErrorResponse{
			Title:  "Unauthorized",
			Detail: "You are not authorized to delete this chirp",
		}, http.StatusForbidden)
		return
	}

	err = cfg.db.DeleteChirpById(req.Context(), chirpId)
	if err != nil {
		EncodeAndRespond(w, ErrorResponse{
			Title:  "Not Found",
			Detail: "Chirp Not Found",
		}, http.StatusNotFound)
		return
	}

	EncodeAndRespond(w, nil, http.StatusNoContent)
}
