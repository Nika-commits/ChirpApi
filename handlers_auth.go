package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/Nika-commits/web-server/internal/auth"
)

type LoginRequest struct {
	Email    string `json:"email,omitempty"`
	Password string `json:"password,omitempty"`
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

	EncodeAndRespond(w, CreateUserResponse{
		UserId:    u.ID.String(),
		Email:     u.Email,
		CreatedAt: u.CreatedAt.Time.UTC().Truncate(time.Second),
		UpdatedAt: u.UpdatedAt.Time.UTC().Truncate(time.Second),
	}, http.StatusOK)
}
