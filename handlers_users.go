package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/Nika-commits/web-server/internal/auth"
	"github.com/Nika-commits/web-server/internal/database"
	"github.com/google/uuid"
)

const (
	UserUpgradeEvent string = "user.upgraded"
)

type CreateUpdateUserRequest struct {
	Email    string `json:"email,omitempty"`
	Password string `json:"password,omitempty"`
}

type LoginResponse struct {
	UserId       string    `json:"id"`
	Email        string    `json:"email"`
	Token        string    `json:"token"`
	RefreshToken string    `json:"refresh_token"`
	IsChirpyRed  bool      `json:"is_chirpy_red"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type CreateUserResponse struct {
	UserId      string    `json:"id"`
	Email       string    `json:"email"`
	IsChirpyRed bool      `json:"is_chirpy_red"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type UpgradeUserToRedRequest struct {
	Event string `json:"event,omitempty"`
	Data  struct {
		UserId uuid.UUID `json:"user_id,omitempty"`
	} `json:"data"`
}

func (cfg *apiConfig) CreateUser(w http.ResponseWriter, req *http.Request) {
	var body CreateUpdateUserRequest

	if err := json.NewDecoder(req.Body).Decode(&body); err != nil || body.Email == "" {
		res := ErrorResponse{
			Title:  "Validation Error",
			Detail: "Failed to validate the email",
		}
		EncodeAndRespond(w, res, http.StatusBadRequest)
		return
	}
	hashPass, err := auth.HashPassword(body.Password)
	if err != nil {
		res := ErrorResponse{
			Title:  "Validation Error",
			Detail: "Failed to validate the email",
		}
		EncodeAndRespond(w, res, http.StatusBadRequest)
		return
	}

	user, err := cfg.db.CreateUser(req.Context(), database.CreateUserParams{
		Email:          body.Email,
		HashedPassword: hashPass,
	})

	if err != nil {
		res := ErrorResponse{
			Title:  "User Creation Failed",
			Detail: "Failed to create user.",
		}
		EncodeAndRespond(w, res, http.StatusInternalServerError)
		return
	}

	res := CreateUserResponse{
		UserId:      user.ID.String(),
		Email:       user.Email,
		IsChirpyRed: user.IsChirpyRed,
		CreatedAt:   time.Now().UTC().Truncate(time.Second),
		UpdatedAt:   time.Now().UTC().Truncate(time.Second),
	}

	EncodeAndRespond(w, res, http.StatusCreated)
}

func (cfg *apiConfig) UpdateUserHandler(w http.ResponseWriter, req *http.Request) {
	token, err := auth.GetBearerToken(req.Header)
	if err != nil {
		EncodeAndRespond(w, ErrorResponse{
			Title:  "Unauthorized",
			Detail: "Please use a valid token.",
		}, http.StatusUnauthorized)
		return
	}

	userId, err := auth.ValidateJWT(token, cfg.Secret)
	if err != nil {
		EncodeAndRespond(w, ErrorResponse{
			Title:  "Unauthorizef",
			Detail: "You do not have access to this operation",
		}, http.StatusUnauthorized)
		return
	}

	var body CreateUpdateUserRequest
	if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
		EncodeAndRespond(w, ErrorResponse{
			Title:  "Validation Error",
			Detail: "Please provide valid fields",
		}, http.StatusBadRequest)
		return
	}

	hashedPass, err := auth.HashPassword(body.Password)
	u, err := cfg.db.UpdateUserEmailAndPassword(req.Context(), database.UpdateUserEmailAndPasswordParams{
		Email:          body.Email,
		HashedPassword: hashedPass,
		ID:             uuid.UUID(userId),
	})
	if err != nil {
		EncodeAndRespond(w, ErrorResponse{
			Title:  "Server Error",
			Detail: "Error updating user info.",
		}, http.StatusInternalServerError)
		return
	}

	EncodeAndRespond(w, CreateUserResponse{
		UserId:      u.ID.String(),
		Email:       u.Email,
		IsChirpyRed: u.IsChirpyRed,
		CreatedAt:   u.CreatedAt.Time.UTC().Truncate(time.Second),
		UpdatedAt:   u.UpdatedAt.Time.UTC().Truncate(time.Second),
	}, http.StatusOK)
}

func (cfg *apiConfig) UpgradeUserToRedHandler(w http.ResponseWriter, req *http.Request) {
	var body UpgradeUserToRedRequest
	if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
		EncodeAndRespond(w, ErrorResponse{
			Title:  "Invalid Request",
			Detail: "Invalid request body",
		}, http.StatusBadRequest)
		return
	}

	polkaKey, err := auth.GetAPIKey(req.Header)
	if err != nil {
		EncodeAndRespond(w, ErrorResponse{
			Title:  "Unauthorized",
			Detail: err.Error(),
		}, http.StatusUnauthorized)
		return
	}

	if polkaKey != cfg.PolkaKey {
		EncodeAndRespond(w, ErrorResponse{
			Title:  "Unauthorized",
			Detail: "unauthorized access",
		}, http.StatusUnauthorized)
		return
	}

	if body.Event != UserUpgradeEvent {
		EncodeAndRespond(w, nil, http.StatusNoContent)
		return
	}

	user, err := cfg.db.UpgradeUserToChirpyRed(req.Context(), body.Data.UserId)
	if errors.Is(err, sql.ErrNoRows) {
		EncodeAndRespond(w, ErrorResponse{
			Title:  "Not Found",
			Detail: "User not found.",
		}, http.StatusNotFound)
		return
	}

	if err != nil {
		EncodeAndRespond(w, ErrorResponse{
			Title:  "Server Error",
			Detail: "Failed to upgrade user to chirpy red. Please try again",
		}, http.StatusInternalServerError)
		return
	}

	EncodeAndRespond(w, CreateUserResponse{
		UserId:      user.ID.String(),
		Email:       user.Email,
		IsChirpyRed: user.IsChirpyRed,
		CreatedAt:   user.CreatedAt.Time.UTC().Truncate(time.Second),
		UpdatedAt:   user.UpdatedAt.Time.UTC().Truncate(time.Second),
	}, http.StatusNoContent)
}
