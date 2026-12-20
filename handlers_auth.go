package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
	"uuid"

	"github.com/Nika-commits/web-server/internal/auth"
)

type LoginRequest struct {
	Email     string `json:"email,omitempty"`
	Password  string `json:"password,omitempty"`
	ExpiresIn int    `json:"expires_in,omitempty"`
}

func (cfg *apiConfig) loginHandler(w http.ResponseWriter, req *http.Request) {
	var body LoginRequest

	if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
		EncodeAndRespond(w, ErrorResponse{
			Title:  "Invalid Fields",
			Detail: "Login fields are invalid",
		}, http.StatusBadRequest)
		return
	}

	u, err := cfg.db.SearchUserByEmail(req.Context(), body.Email)
	if err != nil {
		EncodeAndRespond(w, ErrorResponse{
			Title:  "User not found",
			Detail: fmt.Sprintf("User with email: %s does not exist", body.Email),
		}, http.StatusUnauthorized)
		return
	}
	match, err := auth.CheckPassword(body.Password, u.HashedPassword)
	if err != nil {
		EncodeAndRespond(w, ErrorResponse{
			Title:  "Server Error Occured",
			Detail: "Please try again later.",
		}, http.StatusInternalServerError)
		return
	}

	if !match {
		EncodeAndRespond(w, ErrorResponse{
			Title:  "Invalid email or password",
			Detail: "Please enter correct info.",
		}, http.StatusUnauthorized)
		return
	}

	var expTime time.Duration
	switch {
	case body.ExpiresIn == 0:
		expTime = 1 * time.Hour
	case body.ExpiresIn > 3600:
		expTime = 1 * time.Hour
	default:
		expTime = time.Duration(body.ExpiresIn) * time.Second
	}

	token, err := auth.MakeJWT(uuid.UUID(u.ID), cfg.Secret, expTime)
	if err != nil {
		EncodeAndRespond(w, ErrorResponse{
			Title:  "Login Failed",
			Detail: "Failed to create a JSON web token.",
		}, http.StatusInternalServerError)
		return
	}

	EncodeAndRespond(w, CreateUserResponse{
		UserId:    u.ID.String(),
		Email:     u.Email,
		CreatedAt: u.CreatedAt.Time.UTC().Truncate(time.Second),
		UpdatedAt: u.UpdatedAt.Time.UTC().Truncate(time.Second),
		Token:     token,
	}, http.StatusOK)
}
