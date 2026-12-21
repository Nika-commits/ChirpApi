package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/Nika-commits/web-server/internal/auth"
	"github.com/Nika-commits/web-server/internal/database"
	"github.com/google/uuid"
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
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type CreateUserResponse struct {
	UserId    string    `json:"id"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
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
		UserId:    user.ID.String(),
		Email:     user.Email,
		CreatedAt: time.Now().UTC().Truncate(time.Second),
		UpdatedAt: time.Now().UTC().Truncate(time.Second),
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
		UserId:    u.ID.String(),
		Email:     u.Email,
		CreatedAt: u.CreatedAt.Time.UTC().Truncate(time.Second),
		UpdatedAt: u.UpdatedAt.Time.UTC().Truncate(time.Second),
	}, http.StatusOK)
}

func (cfg *apiConfig) UpgradeUserToRedHandler(w http.ResponseWriter, req *http.Request) {

}
