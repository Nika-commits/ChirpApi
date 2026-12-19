package main

import (
	"encoding/json"
	"net/http"
	"time"
)

type CreateUserRequest struct {
	Email string `json:"email,omitempty"`
}

type CreateUserResponse struct {
	UserId    string    `json:"user_id"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (cfg *apiConfig) CreateUser(w http.ResponseWriter, req *http.Request) {
	var body CreateUserRequest

	if err := json.NewDecoder(req.Body).Decode(&body); err != nil || body.Email == "" {
		res := ErrorResponse{
			Title:  "Validation Error",
			Detail: "Failed to validate the email",
		}
		EncodeAndRespond(w, res, http.StatusBadRequest)
		return
	}

	user, err := cfg.db.CreateUser(req.Context(), body.Email)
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
